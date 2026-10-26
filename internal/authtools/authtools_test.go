package authtools

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	"go.uber.org/mock/gomock"
	"golang.org/x/oauth2"
)

// ---- helpers shared by auth tests ----

// resetViperAuth resets viper state and restores it after the test.
func resetViperAuth(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(func() { viper.Reset() })
}

// useKeyringMockAuth initialises the in-memory keyring mock.
func useKeyringMockAuth(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(func() { keyring.MockInit() })
}

// makeAuthJWT builds a minimal (unsigned) JWT string from a payload map.
// The header claims alg=RS256; the signature is a fixed fake value.
// ExtractClaims does no signature verification so this is sufficient.
func makeAuthJWT(t *testing.T, payload map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	body := base64.RawURLEncoding.EncodeToString(raw)
	return fmt.Sprintf("%s.%s.fakesig", header, body)
}

// noOpClient returns a MockClient that accepts no expectations — suitable for
// auth tools that never touch the SDK client.
func noOpClient(t *testing.T) *mocks.MockClient {
	t.Helper()
	ctrl := gomock.NewController(t)
	return mocks.NewMockClient(ctrl)
}

// ---- isValidDomain ----

func TestIsValidDomain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  bool
	}{
		// Valid domains
		{"eoscloud.io", true},
		{"staging.example.com", true},
		{"sub.domain.co.uk", true},
		{"my-host.example.org", true},
		{"a1b2.example.io", true},
		// Invalid domains
		{"", false},
		{"nodot", false},
		{"trailing.dot.", false},
		{"-startwithdash.example.com", false},
		{strings.Repeat("a", 254), false}, // exceeds 253 chars
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("domain=%q", tt.input), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, isValidDomain(tt.input))
		})
	}
}

// ---- generateSessionID ----

func TestGenerateSessionID(t *testing.T) {
	t.Parallel()

	t.Run("NonEmpty", func(t *testing.T) {
		t.Parallel()
		id, err := generateSessionID()
		require.NoError(t, err)
		assert.NotEmpty(t, id)
	})

	t.Run("IsHex", func(t *testing.T) {
		t.Parallel()
		id, err := generateSessionID()
		require.NoError(t, err)
		// A 16-byte value hex-encoded is 32 chars, all hex digits.
		for _, c := range id {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				t.Errorf("non-hex character %q in session ID %q", c, id)
			}
		}
	})

	t.Run("Distinct", func(t *testing.T) {
		t.Parallel()
		id1, err1 := generateSessionID()
		id2, err2 := generateSessionID()
		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.NotEqual(t, id1, id2, "consecutive session IDs should differ")
	})
}

// ---- storeSession / popSession ----

func TestStoreAndPopSession(t *testing.T) {
	t.Run("RoundTrip", func(t *testing.T) {
		// Use a zero Expiry so no AfterFunc goroutine is scheduled.
		sess := &deviceSession{
			da:  &oauth2.DeviceAuthResponse{},
			cfg: mcpauth.Config{},
		}
		id, err := generateSessionID()
		require.NoError(t, err)

		storeSession(id, sess)

		got, ok := popSession(id)
		assert.True(t, ok, "popSession should find the stored session")
		assert.Same(t, sess, got, "popSession should return the same pointer")

		// Second pop should miss.
		_, ok2 := popSession(id)
		assert.False(t, ok2, "popSession should remove the session on first retrieval")
	})

	t.Run("MissingKey", func(t *testing.T) {
		_, ok := popSession("does-not-exist-xyz")
		assert.False(t, ok)
	})

	t.Run("ExpiryScheduled", func(t *testing.T) {
		// Use a very short TTL to verify the AfterFunc path executes without
		// panicking. We do not sleep in tests; we just verify the session is
		// stored immediately after storeSession returns.
		expiry := time.Now().Add(50 * time.Millisecond)
		sess := &deviceSession{
			da:  &oauth2.DeviceAuthResponse{Expiry: expiry},
			cfg: mcpauth.Config{},
		}
		id, err := generateSessionID()
		require.NoError(t, err)

		storeSession(id, sess)

		// The session must be present immediately.
		got, ok := popSession(id)
		assert.True(t, ok)
		assert.Same(t, sess, got)
	})
}

// ---- eos_whoami handler ----

func TestHandleWhoAmI(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		cfg := mcpauth.ResolveConfig()

		expiry := time.Now().Add(time.Hour).Truncate(time.Second)
		payload := map[string]any{
			"sub":                "alice",
			"preferred_username": "alice@example.com",
			"eos": map[string]any{
				"realm": "test-realm",
				"org":   "test-org",
			},
			"exp": float64(expiry.Unix()),
		}
		tok := &oauth2.Token{
			AccessToken:  makeAuthJWT(t, payload),
			RefreshToken: "refresh-xyz",
			TokenType:    "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, tok))

		s := newTestServer(t, noOpClient(t))
		res, err := callTool(t, s, "eos_whoami", nil)
		text := assertResultText(t, res, err)

		var out struct {
			AuthFlow   string `json:"auth_flow"`
			Subject    string `json:"subject"`
			Realm      string `json:"realm"`
			Org        string `json:"org"`
			HasRefresh bool   `json:"has_refresh_token"`
		}
		assertResultJSON(t, text, &out)
		assert.Equal(t, "device-flow", out.AuthFlow)
		assert.Equal(t, "alice", out.Subject)
		assert.Equal(t, "test-realm", out.Realm)
		assert.Equal(t, "test-org", out.Org)
		assert.True(t, out.HasRefresh)
	})

	t.Run("NoToken", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		s := newTestServer(t, noOpClient(t))
		res, err := callTool(t, s, "eos_whoami", nil)
		text := assertResultText(t, res, err)
		assert.Contains(t, text, "Not authenticated")
	})

	t.Run("MalformedToken", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		cfg := mcpauth.ResolveConfig()

		// Store a token with an invalid access token (not a JWT).
		tok := &oauth2.Token{
			AccessToken: "this.is.not.a.real.jwt",
			TokenType:   "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, tok))

		s := newTestServer(t, noOpClient(t))
		res, err := callTool(t, s, "eos_whoami", nil)
		assertResultError(t, res, err, "failed to parse token claims")
	})

	t.Run("CorruptTokenStore", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		cfg := mcpauth.ResolveConfig()

		// Write garbage directly through the store so LoadDeviceToken returns an error.
		store := mcpauth.DeviceTokenStore(cfg)
		require.NoError(t, store.Set("eosctl-device", "not-valid-json{{{"))

		s := newTestServer(t, noOpClient(t))
		res, err := callTool(t, s, "eos_whoami", nil)
		assertResultError(t, res, err, "failed to load cached token")
	})

	t.Run("ClientCredentials_NoToken", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)
		// Use a custom client ID + secret to trigger the client-credentials branch.
		viper.Set("clientid", "custom-client-id")
		viper.Set("clientsecret", "super-secret")

		s := newTestServer(t, noOpClient(t))
		res, err := callTool(t, s, "eos_whoami", nil)
		text := assertResultText(t, res, err)

		var out struct {
			AuthFlow string `json:"auth_flow"`
			ClientID string `json:"client_id"`
		}
		assertResultJSON(t, text, &out)
		assert.Equal(t, "client-credentials", out.AuthFlow)
		assert.Equal(t, "custom-client-id", out.ClientID)
	})

	t.Run("ClientCredentials_WithToken", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)
		viper.Set("clientid", "custom-client-id")
		viper.Set("clientsecret", "super-secret")

		cfg := mcpauth.ResolveConfig()

		// Seed a client-credentials token with realm/org claims.
		payload := map[string]any{
			"sub": "svc-account",
			"eos": map[string]any{
				"realm": "cc-realm",
				"org":   "cc-org",
			},
		}
		ccTok := &oauth2.Token{
			AccessToken: makeAuthJWT(t, payload),
			TokenType:   "Bearer",
		}
		ccData, err := json.Marshal(ccTok)
		require.NoError(t, err)
		store := mcpauth.ClientCredentialsTokenStore(cfg)
		require.NoError(t, store.Set("eosctl-client-credentials", string(ccData)))

		s := newTestServer(t, noOpClient(t))
		res, callErr := callTool(t, s, "eos_whoami", nil)
		text := assertResultText(t, res, callErr)

		var out struct {
			AuthFlow string `json:"auth_flow"`
			ClientID string `json:"client_id"`
			Realm    string `json:"realm"`
			Org      string `json:"org"`
		}
		assertResultJSON(t, text, &out)
		assert.Equal(t, "client-credentials", out.AuthFlow)
		assert.Equal(t, "custom-client-id", out.ClientID)
		assert.Equal(t, "cc-realm", out.Realm)
		assert.Equal(t, "cc-org", out.Org)
	})
}

// ---- eos_logout handler ----

func TestHandleLogout(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		cfg := mcpauth.ResolveConfig()

		// Seed a device-flow token.
		devTok := &oauth2.Token{
			AccessToken: makeAuthJWT(t, map[string]any{"sub": "user1"}),
			TokenType:   "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, devTok))

		// Seed a client-credentials token directly through the store.
		ccStore := mcpauth.ClientCredentialsTokenStore(cfg)
		ccData, err := json.Marshal(&oauth2.Token{AccessToken: "cc-token", TokenType: "Bearer"})
		require.NoError(t, err)
		require.NoError(t, ccStore.Set("eosctl-client-credentials", string(ccData)))

		s := newTestServer(t, noOpClient(t))
		res, callErr := callTool(t, s, "eos_logout", nil)
		text := assertResultText(t, res, callErr)
		assert.Contains(t, text, "Logout successful")

		// Verify tokens are gone.
		tok, loadErr := mcpauth.LoadDeviceToken(cfg)
		require.NoError(t, loadErr)
		assert.Nil(t, tok, "device-flow token should be deleted after logout")
	})

	t.Run("AlreadyLoggedOut", func(t *testing.T) {
		resetViperAuth(t)
		useKeyringMockAuth(t)

		tmpDir := t.TempDir()
		viper.Set("tokenstore", tmpDir)

		// No tokens stored — logout should still succeed (or succeed with warnings).
		s := newTestServer(t, noOpClient(t))
		res, callErr := callTool(t, s, "eos_logout", nil)
		// The handler never returns a hard error result for missing tokens;
		// it may produce either a clean success or a "with warnings" message.
		require.NotNil(t, res)
		assert.NoError(t, callErr)
		// Regardless of warnings, the result should not be a hard error.
		if res.IsError {
			t.Errorf("expected non-error result for already-logged-out logout, got error: %v", res.Content)
		}
	})
}

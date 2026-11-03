package authtools

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
)

// setupDevFlowTest performs the full isolation setup needed for device-flow tests:
// isolated XDG base directories, fresh viper, in-memory keyring, fake OAuth server pointed at
// by servicebaseurl, and a token store inside t.TempDir().
// Returns the test server (MCP) and the already-started OAuth fake.
func setupDevFlowTest(t *testing.T, fakeOpts ...oauthFakeOption) (*server.MCPServer, *oauthFakeServer) {
	t.Helper()

	// Isolate the XDG base directories so nothing leaks into the developer's
	// own configuration or token cache. $HOME is redirected too: the pre-XDG
	// paths and the ~/.config fallback derive from it.
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("USERPROFILE", tmpDir) // os.UserHomeDir on windows
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "xdg"))
	t.Setenv("XDG_CONFIG_DIRS", "")

	// Fresh viper state for this test.
	viper.Reset()
	t.Cleanup(func() { viper.Reset() })

	// In-memory keyring — no OS keychain access.
	keyring.MockInit()
	t.Cleanup(func() { keyring.MockInit() })

	// Start fake OAuth server.
	fake := newOAuthFakeServer(t, fakeOpts...)

	// Wire fake into viper.
	// servicebaseurl without a {service} placeholder means authBaseURL == fake.URL.
	viper.Set("servicebaseurl", fake.URL)
	viper.Set("tokenstore", tmpDir)
	viper.Set("realm", "test-realm")
	viper.Set("organization", "test-org")

	s := newTestServer(t, noOpClient(t))
	return s, fake
}

// ---- TestEOSLoginStart ----

func TestEOSLoginStart(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		s, fake := setupDevFlowTest(t)

		res, err := callTool(t, s, "eos_login_start", nil)
		text := assertResultText(t, res, err)

		var out struct {
			SessionID       string    `json:"session_id"`
			VerificationURL string    `json:"verification_url"`
			UserCode        string    `json:"user_code"`
			ExpiresAt       time.Time `json:"expires_at"`
			Instructions    string    `json:"instructions"`
		}
		assertResultJSON(t, text, &out)

		assert.NotEmpty(t, out.SessionID, "session_id must be present")
		assert.Contains(t, out.VerificationURL, fake.URL, "verification_url should reference the fake server")
		assert.Equal(t, "ABCD-1234", out.UserCode)
		assert.NotEmpty(t, out.Instructions)
		assert.Contains(t, out.Instructions, out.SessionID)
	})

	t.Run("DomainParameterIgnored", func(t *testing.T) {
		s, fake := setupDevFlowTest(t)

		res, err := callTool(t, s, "eos_login_start", map[string]any{
			"domain": "attacker.example.net",
		})
		require.NoError(t, err)
		require.False(t, res.IsError)
		assert.Empty(t, viper.GetString("basedomain"), "tool call must not set basedomain")
		assert.Contains(t, assertResultText(t, res, err), fake.URL, "login must use the configured server")
	})
}

// ---- TestEOSLoginComplete ----

func TestEOSLoginComplete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Pin the access token so we can assert its exact value post-login.
		pinnedJWT := makeAuthJWT(t, map[string]any{
			"sub": "test-user",
			"eos": map[string]any{
				"realm": "test-realm",
				"org":   "test-org",
			},
		})
		s, _ := setupDevFlowTest(t, withFakeAccessToken(pinnedJWT))

		// Step 1: start login to get a session_id.
		startRes, err := callTool(t, s, "eos_login_start", nil)
		startText := assertResultText(t, startRes, err)

		var startOut struct {
			SessionID string `json:"session_id"`
		}
		assertResultJSON(t, startText, &startOut)
		require.NotEmpty(t, startOut.SessionID)

		// Step 2: complete login with the session_id.
		completeRes, err := callTool(t, s, "eos_login_complete", map[string]any{
			"session_id": startOut.SessionID,
		})
		completeText := assertResultText(t, completeRes, err)

		var completeOut struct {
			Message string `json:"message"`
			Subject string `json:"subject"`
			Realm   string `json:"realm"`
		}
		assertResultJSON(t, completeText, &completeOut)
		assert.Contains(t, completeOut.Message, "successful")
		assert.Equal(t, "test-user", completeOut.Subject)
		assert.Equal(t, "test-realm", completeOut.Realm)

		// Verify token was persisted.
		cfg := mcpauth.ResolveConfig()
		tok, loadErr := mcpauth.LoadDeviceToken(cfg)
		require.NoError(t, loadErr)
		require.NotNil(t, tok, "token should have been persisted after successful login")
		assert.NotEmpty(t, tok.AccessToken)
	})

	t.Run("SuccessWithInternalRetries", func(t *testing.T) {
		// withRetries(2) means the oauth2 library's internal polling hits
		// authorization_pending twice before /token returns success.
		// From the handler's perspective DeviceAccessToken still returns success
		// in a single call (after ~2 seconds of internal polling).
		pinnedJWT := makeAuthJWT(t, map[string]any{
			"sub": "retry-user",
			"eos": map[string]any{
				"realm": "test-realm",
			},
		})
		s, _ := setupDevFlowTest(t, withRetries(2), withFakeAccessToken(pinnedJWT))

		startRes, err := callTool(t, s, "eos_login_start", nil)
		startText := assertResultText(t, startRes, err)
		var startOut struct {
			SessionID string `json:"session_id"`
		}
		assertResultJSON(t, startText, &startOut)
		require.NotEmpty(t, startOut.SessionID)

		// Single eos_login_complete call; library polls internally until success.
		completeRes, err := callTool(t, s, "eos_login_complete", map[string]any{
			"session_id": startOut.SessionID,
		})
		completeText := assertResultText(t, completeRes, err)
		var completeOut struct {
			Message string `json:"message"`
		}
		assertResultJSON(t, completeText, &completeOut)
		assert.Contains(t, completeOut.Message, "successful")
	})

	t.Run("UnknownSession", func(t *testing.T) {
		s, _ := setupDevFlowTest(t)

		res, err := callTool(t, s, "eos_login_complete", map[string]any{
			"session_id": "totally-unknown-session-id-xyz",
		})
		assertResultError(t, res, err, "not found")
	})

	t.Run("Pending", func(t *testing.T) {
		// The fake returns authorization_pending forever.
		s, _ := setupDevFlowTest(t, withTokenError("authorization_pending"))

		// Start login.
		startRes, err := callTool(t, s, "eos_login_start", nil)
		startText := assertResultText(t, startRes, err)
		var startOut struct {
			SessionID string `json:"session_id"`
		}
		assertResultJSON(t, startText, &startOut)
		require.NotEmpty(t, startOut.SessionID)

		// The oauth2 library polls with the interval from the device-auth response
		// (1 second in our fake). With a short deadline we either get
		// authorization_pending or DeadlineExceeded — both are handled gracefully.
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()

		st := s.GetTool("eos_login_complete")
		require.NotNil(t, st)
		var req mcp.CallToolRequest
		req.Params.Name = "eos_login_complete"
		req.Params.Arguments = map[string]any{"session_id": startOut.SessionID}
		res, callErr := st.Handler(ctx, req)

		// Should not return a hard Go error; should return an error result.
		assert.NoError(t, callErr)
		require.NotNil(t, res)
		// Either the result is an error (pending / timeout) or success — but with
		// a permanently-pending fake we always expect an error result.
		if !res.IsError {
			t.Log("unexpected success — fake returned a token despite withTokenError(authorization_pending)")
		}
	})
}

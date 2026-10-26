package mcpauth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
	"golang.org/x/oauth2"
)

// resetViper resets viper to a blank slate. Call at the start of every test
// that touches viper, and register a Cleanup so leaked state cannot affect
// other tests.
func resetViper(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(func() { viper.Reset() })
}

// useKeyringMock replaces the global OS keyring provider with a fresh
// in-memory mock so token tests never touch the system keychain.
// It re-initialises the mock in Cleanup to leave the process in a clean
// state for subsequent tests.
func useKeyringMock(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(func() { keyring.MockInit() })
}

// makeJWT builds a minimal JWT token string from a payload map.  The header
// and signature are fixed non-empty strings; the signature is never verified.
func makeJWT(payload map[string]any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	body := base64.RawURLEncoding.EncodeToString(raw)
	return fmt.Sprintf("%s.%s.fakesig", header, body), nil
}

// ---- deriveServiceBaseURL ----

func TestDeriveServiceBaseURL_ExplicitDifferent(t *testing.T) {
	resetViper(t)
	custom := "https://{service}.custom-cloud.io"
	viper.Set("servicebaseurl", custom)
	got := deriveServiceBaseURL()
	assert.Equal(t, custom, got)
}

func TestDeriveServiceBaseURL_ExplicitEqualsPattern(t *testing.T) {
	resetViper(t)
	// Set servicebaseurl equal to BaseURLPattern — should fall through to derived.
	viper.Set("servicebaseurl", api.BaseURLPattern)
	viper.Set("basedomain", "myrealm.dev")
	got := deriveServiceBaseURL()
	assert.Equal(t, "https://{service}.myrealm.dev", got)
}

func TestDeriveServiceBaseURL_EmptyBaseDomainFallsBack(t *testing.T) {
	resetViper(t)
	// Neither servicebaseurl nor basedomain set — should default to eoscloud.io.
	got := deriveServiceBaseURL()
	assert.Equal(t, "https://{service}.eoscloud.io", got)
}

// ---- ResolveConfig ----

func TestResolveConfig_AllFieldsPopulated(t *testing.T) {
	resetViper(t)
	viper.Set("clientid", "test-client-id")
	viper.Set("clientsecret", "test-secret")
	viper.Set("basedomain", "test.example.com")
	viper.Set("tokenstore", "/tmp/tokens")
	got := ResolveConfig()

	assert.Equal(t, "test-client-id", got.ClientID)
	assert.Equal(t, "test-secret", got.ClientSecret)
	assert.Equal(t, "/tmp/tokens", got.TokenStoreDir)
	assert.Equal(t, "test.example.com", got.BaseDomain)
	assert.Equal(t, "https://auth.test.example.com", got.AuthBaseURL)
}

// With tokenstore unset the store must still resolve to the directory shared
// with eosctl, never to the library's platform-native default.
func TestResolveConfig_TokenStoreEmptyFallsBackToSharedXDGDir(t *testing.T) {
	resetViper(t)
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	got := ResolveConfig()

	want := filepath.Join(configHome, "eosctl", "tokens")
	assert.Equal(t, want, got.TokenStoreDir)
}

func TestResolveConfig_AuthBaseURLDerived(t *testing.T) {
	resetViper(t)
	viper.Set("servicebaseurl", "https://{service}.override.io")
	got := ResolveConfig()
	assert.Equal(t, "https://auth.override.io", got.AuthBaseURL)
}

// ---- IsClientCredentials ----

func TestIsClientCredentials(t *testing.T) {
	t.Parallel()
	defaultID := auth.DefaultClientID
	customID := "custom-client-id"

	tests := []struct {
		name string
		cfg  Config
		want bool
	}{
		{
			name: "custom_id_with_secret_is_client_credentials",
			cfg:  Config{ClientID: customID, ClientSecret: "secret"},
			want: true,
		},
		{
			name: "default_id_with_secret_is_not_client_credentials",
			cfg:  Config{ClientID: defaultID, ClientSecret: "secret"},
			want: false,
		},
		{
			name: "custom_id_without_secret_is_not_client_credentials",
			cfg:  Config{ClientID: customID, ClientSecret: ""},
			want: false,
		},
		{
			name: "default_id_without_secret_is_not_client_credentials",
			cfg:  Config{ClientID: defaultID, ClientSecret: ""},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, IsClientCredentials(tc.cfg))
		})
	}
}

// ---- BuildOAuthConfig ----

func TestBuildOAuthConfig(t *testing.T) {
	t.Parallel()

	t.Run("empty_clientid_defaults_to_default_client_id", func(t *testing.T) {
		t.Parallel()
		cfg := Config{}
		got := BuildOAuthConfig(cfg)
		assert.Equal(t, auth.DefaultClientID, got.ClientID)
	})

	t.Run("provided_clientid_used", func(t *testing.T) {
		t.Parallel()
		cfg := Config{ClientID: "my-client"}
		got := BuildOAuthConfig(cfg)
		assert.Equal(t, "my-client", got.ClientID)
	})

	t.Run("empty_authbaseurl_defaults", func(t *testing.T) {
		t.Parallel()
		cfg := Config{}
		got := BuildOAuthConfig(cfg)
		base := auth.DefaultAuthBaseURL
		assert.True(t, strings.HasPrefix(got.Endpoint.AuthURL, base),
			"AuthURL = %q, expected prefix %q", got.Endpoint.AuthURL, base)
	})

	t.Run("endpoint_urls_built_from_authbaseurl", func(t *testing.T) {
		t.Parallel()
		base := "https://auth.example.com"
		cfg := Config{AuthBaseURL: base}
		got := BuildOAuthConfig(cfg)
		assert.Equal(t, base+"/oauth2/auth", got.Endpoint.AuthURL)
		assert.Equal(t, base+"/oauth2/device/auth", got.Endpoint.DeviceAuthURL)
		assert.Equal(t, base+"/oauth2/token", got.Endpoint.TokenURL)
	})

	t.Run("scopes_are_openid_and_offline", func(t *testing.T) {
		t.Parallel()
		cfg := Config{}
		got := BuildOAuthConfig(cfg)
		assert.Equal(t, []string{"openid", "offline"}, got.Scopes)
	})

	t.Run("authstyle_is_in_params", func(t *testing.T) {
		t.Parallel()
		cfg := Config{}
		got := BuildOAuthConfig(cfg)
		assert.Equal(t, oauth2.AuthStyleInParams, got.Endpoint.AuthStyle)
	})
}

// ---- ExtractClaims ----

func TestExtractClaims(t *testing.T) {
	t.Parallel()

	t.Run("valid_token_all_fields", func(t *testing.T) {
		t.Parallel()
		now := time.Now().Truncate(time.Second)
		iat := now.Add(-10 * time.Minute)
		payload := map[string]any{
			"aud":       []any{},
			"client_id": "0193a1d2-5e7f-7c41-9b2a-6f0e8d3c4b17",
			"eos": map[string]any{
				"org":   "0192e4f8-3a6b-7d52-8e19-c7b5a2f0d364",
				"realm": "0194c7a0-9d2e-7f13-a6c8-1e4b9d7f2a05",
				"roles": []any{
					"organization:admin",
					"billing:admin",
					"realm:admin",
					"compute:network-manager",
					"compute:vm-manager",
					"compute:volume-manager",
					"object-storage:manager",
				},
			},
			"exp": float64(now.Unix()),
			"iat": float64(iat.Unix()),
			"iss": "https://auth.eoscloud.home/",
			"jti": "7c2e9a41-d3b6-4f85-9e07-a8f1c5d26b93",
			"nbf": float64(iat.Unix()),
			"scp": []any{
				"organization.0192e4f8-3a6b-7d52-8e19-c7b5a2f0d364",
				"realm.0194c7a0-9d2e-7f13-a6c8-1e4b9d7f2a05",
			},
			"sub": "b5f1e7c3-2a94-4d68-8b3e-6c0d9f4a7e21",
		}
		token, err := makeJWT(payload)
		require.NoError(t, err)
		got, err := ExtractClaims(token)
		require.NoError(t, err)
		assert.Equal(t, "b5f1e7c3-2a94-4d68-8b3e-6c0d9f4a7e21", got.Subject)
		assert.Equal(t, "0194c7a0-9d2e-7f13-a6c8-1e4b9d7f2a05", got.Realm)
		assert.Equal(t, "0192e4f8-3a6b-7d52-8e19-c7b5a2f0d364", got.Org)
		assert.Equal(t, time.Unix(now.Unix(), 0), got.Expiry)
		assert.Equal(t, time.Unix(iat.Unix(), 0), got.IssuedAt)
	})

	t.Run("missing_optional_fields_are_zero", func(t *testing.T) {
		t.Parallel()
		payload := map[string]any{
			"sub": "only-sub",
		}
		token, err := makeJWT(payload)
		require.NoError(t, err)
		got, err := ExtractClaims(token)
		require.NoError(t, err)
		assert.Empty(t, got.Realm)
		assert.Empty(t, got.Org)
		assert.True(t, got.Expiry.IsZero(), "Expiry should be zero")
		assert.True(t, got.IssuedAt.IsZero(), "IssuedAt should be zero")
	})

	t.Run("two_part_token_error", func(t *testing.T) {
		t.Parallel()
		_, err := ExtractClaims("header.payload")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected 3 parts")
	})

	t.Run("one_part_token_error", func(t *testing.T) {
		t.Parallel()
		_, err := ExtractClaims("onlyonepart")
		assert.Error(t, err)
	})

	t.Run("empty_token_error", func(t *testing.T) {
		t.Parallel()
		_, err := ExtractClaims("")
		assert.Error(t, err)
	})

	t.Run("invalid_base64_in_payload_error", func(t *testing.T) {
		t.Parallel()
		// Use invalid base64url characters (e.g. "!") in the payload segment.
		_, err := ExtractClaims("header.not!valid!base64.sig")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to decode JWT payload")
	})

	t.Run("invalid_json_in_payload_error", func(t *testing.T) {
		t.Parallel()
		badJSON := base64.RawURLEncoding.EncodeToString([]byte(`{not valid json`))
		token := fmt.Sprintf("header.%s.sig", badJSON)
		_, err := ExtractClaims(token)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse JWT payload")
	})

	t.Run("wrong_type_field_stays_zero_no_error", func(t *testing.T) {
		t.Parallel()
		// sub, eos.realm and eos.org are ints instead of strings — fields should stay empty, no error.
		payload := map[string]any{
			"sub": 42,
			"eos": map[string]any{
				"realm": 99,
				"org":   7,
			},
		}
		token, err := makeJWT(payload)
		require.NoError(t, err)
		got, err := ExtractClaims(token)
		require.NoError(t, err)
		assert.Empty(t, got.Subject, "Subject should be empty for wrong type")
		assert.Empty(t, got.Realm, "Realm should be empty for wrong type")
		assert.Empty(t, got.Org, "Org should be empty for wrong type")
	})

	t.Run("eos_claim_wrong_type_no_error", func(t *testing.T) {
		t.Parallel()
		payload := map[string]any{
			"eos": "not-an-object",
		}
		token, err := makeJWT(payload)
		require.NoError(t, err)
		got, err := ExtractClaims(token)
		require.NoError(t, err)
		assert.Empty(t, got.Realm)
		assert.Empty(t, got.Org)
	})

	t.Run("numeric_exp_and_iat_parsed_correctly", func(t *testing.T) {
		t.Parallel()
		expUnix := int64(1700000000)
		iatUnix := int64(1699990000)
		payload := map[string]any{
			"exp": float64(expUnix),
			"iat": float64(iatUnix),
		}
		token, err := makeJWT(payload)
		require.NoError(t, err)
		got, err := ExtractClaims(token)
		require.NoError(t, err)
		assert.Equal(t, expUnix, got.Expiry.Unix())
		assert.Equal(t, iatUnix, got.IssuedAt.Unix())
	})
}

// ---- DeviceTokenStore / ClientCredentialsTokenStore ----

func TestDeviceTokenStore_NonNil(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}
	store := DeviceTokenStore(cfg)
	assert.NotNil(t, store)
}

func TestClientCredentialsTokenStore_NonNil(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}
	store := ClientCredentialsTokenStore(cfg)
	assert.NotNil(t, store)
}

// ---- LoadDeviceToken / SaveDeviceToken / DeleteDeviceToken ----
//
// All token tests use keyring.MockInit() via useKeyringMock() so they operate
// entirely in memory and never touch the system keychain. The mock is reset in
// t.Cleanup, leaving no side-effects for subsequent tests.

func TestDeviceToken_RoundTrip(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}

	// Fresh mock store: no token.
	tok, err := LoadDeviceToken(cfg)
	require.NoError(t, err, "LoadDeviceToken on empty store")
	assert.Nil(t, tok, "LoadDeviceToken on empty store: expected nil")

	// Save a token.
	want := &oauth2.Token{
		AccessToken:  "access-abc",
		RefreshToken: "refresh-xyz",
		TokenType:    "Bearer",
		Expiry:       time.Unix(2000000000, 0),
	}
	require.NoError(t, SaveDeviceToken(cfg, want), "SaveDeviceToken")

	// Load it back.
	got, err := LoadDeviceToken(cfg)
	require.NoError(t, err, "LoadDeviceToken after save")
	require.NotNil(t, got, "LoadDeviceToken after save: expected token")
	assert.Equal(t, want.AccessToken, got.AccessToken)
	assert.Equal(t, want.RefreshToken, got.RefreshToken)

	// Delete it.
	require.NoError(t, DeleteDeviceToken(cfg), "DeleteDeviceToken")

	// Should be gone.
	tok, err = LoadDeviceToken(cfg)
	require.NoError(t, err, "LoadDeviceToken after delete")
	assert.Nil(t, tok, "LoadDeviceToken after delete: expected nil")
}

func TestDeviceToken_GarbageReturnsError(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}

	// Write garbage directly through the store.
	store := DeviceTokenStore(cfg)
	require.NoError(t, store.Set(auth.DefaultDeviceFlowTokenKey, "not-valid-json{{{"))

	_, err := LoadDeviceToken(cfg)
	require.Error(t, err, "LoadDeviceToken with garbage: expected error")
	assert.Contains(t, err.Error(), "failed to parse cached token")
}

func TestClientCredentialsToken_RoundTrip(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}

	// Fresh mock store: no token.
	tok, err := LoadClientCredentialsToken(cfg)
	require.NoError(t, err, "LoadClientCredentialsToken on empty store")
	assert.Nil(t, tok, "LoadClientCredentialsToken on empty store: expected nil")

	// Store a token directly so we can verify deletion.
	store := ClientCredentialsTokenStore(cfg)
	sample := &oauth2.Token{AccessToken: "cc-token", TokenType: "Bearer"}
	data, err := json.Marshal(sample)
	require.NoError(t, err)
	require.NoError(t, store.Set(auth.DefaultClientCredentialsFlowTokenKey, string(data)))

	// Verify it is there.
	got, err := LoadClientCredentialsToken(cfg)
	require.NoError(t, err, "LoadClientCredentialsToken after store")
	require.NotNil(t, got)
	assert.Equal(t, sample.AccessToken, got.AccessToken)

	// Delete it and verify it is gone.
	require.NoError(t, DeleteClientCredentialsToken(cfg), "DeleteClientCredentialsToken")
	tok, err = LoadClientCredentialsToken(cfg)
	require.NoError(t, err, "LoadClientCredentialsToken after delete")
	assert.Nil(t, tok, "LoadClientCredentialsToken after delete: expected nil")
}

func TestClientCredentialsToken_GarbageReturnsError(t *testing.T) {
	useKeyringMock(t)
	cfg := Config{TokenStoreDir: t.TempDir()}

	store := ClientCredentialsTokenStore(cfg)
	require.NoError(t, store.Set(auth.DefaultClientCredentialsFlowTokenKey, "not-valid-json{{{"))

	_, err := LoadClientCredentialsToken(cfg)
	require.Error(t, err, "LoadClientCredentialsToken with garbage: expected error")
	assert.Contains(t, err.Error(), "failed to parse cached token")
}

// ---- makeJWT self-test ----

func TestMakeJWT_RoundTrip(t *testing.T) {
	t.Parallel()
	payload := map[string]any{"sub": "hello"}
	token, err := makeJWT(payload)
	require.NoError(t, err)
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3, "makeJWT produced %d parts, want 3", len(parts))
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err, "decode payload")
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out), "unmarshal payload")
	assert.Equal(t, "hello", out["sub"])
}

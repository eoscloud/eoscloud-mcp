package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
	"golang.org/x/oauth2"
)

// useKeyringMock replaces the global OS keyring with an in-memory mock.
func useKeyringMock(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(func() { keyring.MockInit() })
}

// captureStderr redirects os.Stderr to a pipe and returns a function that,
// when called, restores the original and returns all bytes written.
func captureStderr(t *testing.T) func() string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w
	t.Cleanup(func() { os.Stderr = old })

	return func() string {
		_ = w.Close()
		os.Stderr = old
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		return buf.String()
	}
}

// ---- TestIsTruthy ----

func TestIsTruthy(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"", false},
		{"0", false},
		{"false", false},
		{"FALSE", false},
		{"no", false},
		{"off", false},
		{"anything", false},
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"True", true},
		{"yes", true},
		{"YES", true},
		{"Yes", true},
		// whitespace should be trimmed
		{" 1 ", true},
		{" true ", true},
		{" 0 ", false},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			assert.Equal(t, tc.want, isTruthy(tc.input))
		})
	}
}

// ---- TestCheckAuthOnStartup ----

func TestCheckAuthOnStartup(t *testing.T) {
	t.Run("client_credentials_configured_returns_nil_immediately", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("EOS_MCP_LOGIN_AT_STARTUP", "")

		// Seed viper with non-default clientid + clientsecret → IsClientCredentials == true.
		viper.Set("clientid", "custom-client-id")
		viper.Set("clientsecret", "super-secret")
		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)

		read := captureStderr(t)
		err := CheckAuthOnStartup(context.Background())
		output := read()

		require.NoError(t, err)
		assert.Empty(t, output, "should print nothing when client-credentials are configured")
	})

	t.Run("usable_cached_device_token_returns_nil", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("EOS_MCP_LOGIN_AT_STARTUP", "")

		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)

		// Resolve config, then seed a non-expired token with a refresh token.
		cfg := mcpauth.ResolveConfig()
		token := &oauth2.Token{
			AccessToken:  "fake-access-token",
			RefreshToken: "fake-refresh-token",
			Expiry:       time.Now().Add(time.Hour),
			TokenType:    "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, token))

		read := captureStderr(t)
		err := CheckAuthOnStartup(context.Background())
		output := read()

		require.NoError(t, err)
		assert.Empty(t, output, "should print nothing when a valid cached token exists")
	})

	t.Run("expired_token_with_refresh_token_is_usable", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("EOS_MCP_LOGIN_AT_STARTUP", "")

		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)

		cfg := mcpauth.ResolveConfig()
		// Expired but has a refresh token — tokenUsable should be true.
		token := &oauth2.Token{
			AccessToken:  "expired-access-token",
			RefreshToken: "still-valid-refresh-token",
			Expiry:       time.Now().Add(-time.Hour),
			TokenType:    "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, token))

		read := captureStderr(t)
		err := CheckAuthOnStartup(context.Background())
		output := read()

		require.NoError(t, err)
		assert.Empty(t, output, "expired token with refresh token should be treated as usable")
	})

	t.Run("no_token_login_at_startup_unset_prints_hint", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("EOS_MCP_LOGIN_AT_STARTUP", "")

		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)
		// No token seeded; no client credentials.

		read := captureStderr(t)
		err := CheckAuthOnStartup(context.Background())
		output := read()

		require.NoError(t, err)
		assert.Contains(t, output, "eos_login_start",
			"should print a hint containing eos_login_start when unauthenticated and startup login is off")
	})
}

// ---- TestRunStartupDeviceFlow ----

// startupOAuthFake is a minimal inline OAuth2 device-flow fake used by the
// client package tests. It mirrors the shape expected by BuildOAuthConfig:
//
//	POST /oauth2/device/auth  → device_code / verification_uri
//	POST /oauth2/token        → access_token (success)
type startupOAuthFake struct {
	server      *httptest.Server
	accessToken string
}

func newStartupOAuthFake(t *testing.T, accessToken string) *startupOAuthFake {
	t.Helper()
	f := &startupOAuthFake{accessToken: accessToken}

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/device/auth", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"device_code":               "fake-dc",
			"user_code":                 "WXYZ-9999",
			"verification_uri":          f.server.URL + "/activate",
			"verification_uri_complete": f.server.URL + "/activate?code=WXYZ-9999",
			"expires_in":                600,
			"interval":                  1,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"access_token":  f.accessToken,
			"refresh_token": "rft",
			"token_type":    "Bearer",
			"expires_in":    3600,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func TestRunStartupDeviceFlow(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("EOS_MCP_LOGIN_AT_STARTUP", "1")

		// Minimal unsigned JWT so SaveDeviceToken can marshal without complaint.
		fakeJWT := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9." +
			base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"startup-user","eos":{"realm":"r","org":"o"},"exp":9999999999}`)) +
			".fakesig"

		fake := newStartupOAuthFake(t, fakeJWT)

		// Wire fake server into viper — no {service} placeholder, so authBaseURL == fake.server.URL.
		viper.Set("servicebaseurl", fake.server.URL)
		viper.Set("tokenstore", tmpDir)

		// Swap the browserOpen seam — record URL instead of launching a real browser.
		var capturedURL string
		old := browserOpen
		browserOpen = func(u string) { capturedURL = u }
		t.Cleanup(func() { browserOpen = old })

		read := captureStderr(t)
		err := CheckAuthOnStartup(context.Background())
		output := read()

		require.NoError(t, err)
		assert.Contains(t, output, "login successful", "stderr should confirm successful login")
		assert.NotEmpty(t, capturedURL, "browserOpen seam should have been called with the verification URL")
		assert.Contains(t, capturedURL, fake.server.URL, "captured URL should reference the fake server")

		// Token must have been persisted.
		cfg := mcpauth.ResolveConfig()
		tok, loadErr := mcpauth.LoadDeviceToken(cfg)
		require.NoError(t, loadErr)
		require.NotNil(t, tok)
		assert.Equal(t, fakeJWT, tok.AccessToken)
	})
}

func TestIsAllowedLoginURL(t *testing.T) {
	t.Parallel()

	cfg := mcpauth.Config{AuthBaseURL: "https://auth.eoscloud.io", BaseDomain: "eoscloud.io"}
	tests := []struct {
		url  string
		want bool
	}{
		{"https://auth.eoscloud.io/device?code=1", true},
		{"https://other.eoscloud.io/x", true},
		{"https://AUTH.EOSCLOUD.IO/x", true},
		{"http://auth.eoscloud.io/x", false},
		{"https://evil.example.com/x", false},
		{"https://eoscloud.io.evil.com/x", false},
		{"https://evileoscloud.io/x", false},
		{"https://auth.eoscloud.io@evil.com/x", false},
		{"file:///etc/passwd", false},
		{"calc.exe", false},
		{"", false},
		{"://bad", false},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, isAllowedLoginURL(tt.url, cfg))
		})
	}

	t.Run("AuthHostOnly", func(t *testing.T) {
		t.Parallel()
		c := mcpauth.Config{AuthBaseURL: "https://login.custom.test"}
		assert.True(t, isAllowedLoginURL("https://login.custom.test/x", c))
		assert.False(t, isAllowedLoginURL("https://other.custom.test/x", c))
	})
}

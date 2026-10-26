package authtools

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// oauthFakeServer is a minimal OAuth2 device-flow fake backed by httptest.Server.
// Endpoints:
//
//	POST /oauth2/device/auth  — returns device_code / user_code / verification_uri
//	POST /oauth2/token        — returns authorization_pending N times then a real token
type oauthFakeServer struct {
	*httptest.Server
	mu          sync.Mutex
	retries     int
	retriesDone int
	tokenErr    string // if set, /token always returns this error
	accessToken string
}

type oauthFakeOption func(*oauthFakeServer)

// withFakeAccessToken pins the access token returned by /token.
func withFakeAccessToken(jwtString string) oauthFakeOption {
	return func(f *oauthFakeServer) { f.accessToken = jwtString }
}

// withRetries sets the number of authorization_pending responses before success.
func withRetries(n int) oauthFakeOption {
	return func(f *oauthFakeServer) { f.retries = n }
}

// withTokenError makes /token permanently return the given OAuth2 error code.
func withTokenError(code string) oauthFakeOption {
	return func(f *oauthFakeServer) { f.tokenErr = code }
}

// newOAuthFakeServer creates a new in-process OAuth2 device-flow fake server.
// The caller receives an *oauthFakeServer whose embedded *httptest.Server is
// already started. t.Cleanup closes the server automatically.
//
// To wire it into the tools under test, set viper keys before calling
// mcpauth.ResolveConfig:
//
//	viper.Set("servicebaseurl", fake.URL)   // no {service} → passes through as authBaseURL
//	viper.Set("tokenstore", t.TempDir())
func newOAuthFakeServer(t *testing.T, opts ...oauthFakeOption) *oauthFakeServer {
	t.Helper()

	f := &oauthFakeServer{}
	for _, o := range opts {
		o(f)
	}

	if f.accessToken == "" {
		// Build a minimal unsigned JWT with sub/realm/org claims so
		// ExtractClaims works without complaint.
		expUnix := time.Now().Add(time.Hour).Unix()
		payload := map[string]any{
			"sub": "test-user",
			"eos": map[string]any{
				"realm": "test-realm",
				"org":   "test-org",
			},
			"exp": float64(expUnix),
		}
		raw, _ := json.Marshal(payload)
		header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
		body := base64.RawURLEncoding.EncodeToString(raw)
		f.accessToken = fmt.Sprintf("%s.%s.fakesig", header, body)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/device/auth", f.handleDeviceAuth)
	mux.HandleFunc("/oauth2/token", f.handleToken)

	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func (f *oauthFakeServer) handleDeviceAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp := map[string]any{
		"device_code":               "fake-device-code",
		"user_code":                 "ABCD-1234",
		"verification_uri":          f.URL + "/activate",
		"verification_uri_complete": f.URL + "/activate?user_code=ABCD-1234",
		"expires_in":                600,
		"interval":                  1,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *oauthFakeServer) handleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Permanent error mode.
	if f.tokenErr != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": f.tokenErr})
		return
	}

	f.mu.Lock()
	done := f.retriesDone
	f.retriesDone++
	f.mu.Unlock()

	if done < f.retries {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
		return
	}

	// Success.
	resp := map[string]any{
		"access_token":  f.accessToken,
		"refresh_token": "fake-refresh-token",
		"token_type":    "Bearer",
		"expires_in":    3600,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

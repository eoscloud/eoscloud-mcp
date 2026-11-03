// Package mcpauth provides shared authentication helpers for the eoscloud-mcp
// server. It exposes utilities for building OAuth2 configs, accessing token
// stores, loading cached device-flow tokens, and extracting JWT claims.
package mcpauth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
	"go.eoscloud.io/eoscloud-mcp/internal/paths"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
	"golang.org/x/oauth2"
)

// Keyring service names. These match the names used by client.NewEosClient so
// tokens stored by mcpauth are picked up by the SDK on subsequent API calls.
const (
	KeyRingServiceNameDeviceFlow            = "eosctl-device-flow"
	KeyRingServiceNameClientCredentialsFlow = "eosctl-client-credentials-flow"
)

// Config holds all auth-related viper values resolved once.
type Config struct {
	ClientID      string
	ClientSecret  string
	AuthBaseURL   string
	TokenStoreDir string
	BaseDomain    string
}

// deriveServiceBaseURL mirrors client.DeriveServiceBaseURL without importing
// the client package (which would create an import cycle).
func deriveServiceBaseURL() string {
	explicit := viper.GetString("servicebaseurl")
	if explicit != "" && explicit != api.BaseURLPattern {
		return explicit
	}
	baseDomain := viper.GetString("basedomain")
	if baseDomain == "" {
		baseDomain = "eoscloud.io"
	}
	return fmt.Sprintf("https://{service}.%s", baseDomain)
}

// ResolveConfig reads auth configuration from Viper (which must already be
// initialised by client.SetupConfig).
func ResolveConfig() Config {
	serviceBaseURL := deriveServiceBaseURL()
	authBaseURL := strings.ReplaceAll(serviceBaseURL, "{service}", "auth")
	if authBaseURL == "" {
		authBaseURL = auth.DefaultAuthBaseURL
	}

	// Normally set as a viper default by client.SetupConfig; resolved again
	// here so that callers which bypass it still land in the token directory
	// shared with eosctl rather than the library's platform-native one.
	tokenStoreDir := viper.GetString("tokenstore")
	if tokenStoreDir == "" {
		tokenStoreDir = paths.DefaultTokenStoreDir()
	}

	return Config{
		ClientID:      viper.GetString("clientid"),
		ClientSecret:  viper.GetString("clientsecret"),
		AuthBaseURL:   authBaseURL,
		TokenStoreDir: tokenStoreDir,
		BaseDomain:    viper.GetString("basedomain"),
	}
}

// IsClientCredentials returns true when the config indicates client-credentials
// flow (non-default client ID and a non-empty secret).
func IsClientCredentials(cfg Config) bool {
	return cfg.ClientSecret != "" && cfg.ClientID != auth.DefaultClientID
}

// DeviceTokenStore returns the TokenStore used for device-flow tokens.
func DeviceTokenStore(cfg Config) auth.TokenStore {
	return auth.NewTokenStore(KeyRingServiceNameDeviceFlow, cfg.TokenStoreDir)
}

// ClientCredentialsTokenStore returns the TokenStore used for client-credentials tokens.
func ClientCredentialsTokenStore(cfg Config) auth.TokenStore {
	return auth.NewTokenStore(KeyRingServiceNameClientCredentialsFlow, cfg.TokenStoreDir)
}

// BuildOAuthConfig constructs an *oauth2.Config for the device flow.
func BuildOAuthConfig(cfg Config) *oauth2.Config {
	clientID := cfg.ClientID
	if clientID == "" {
		clientID = auth.DefaultClientID
	}
	authBaseURL := cfg.AuthBaseURL
	if authBaseURL == "" {
		authBaseURL = auth.DefaultAuthBaseURL
	}

	return &oauth2.Config{
		ClientID: clientID,
		Scopes:   []string{"openid", "offline"},
		Endpoint: oauth2.Endpoint{
			AuthURL:       fmt.Sprintf("%s/oauth2/auth", authBaseURL),
			DeviceAuthURL: fmt.Sprintf("%s/oauth2/device/auth", authBaseURL),
			TokenURL:      fmt.Sprintf("%s/oauth2/token", authBaseURL),
			AuthStyle:     oauth2.AuthStyleInParams,
		},
	}
}

// LoadDeviceToken loads the cached device-flow token from the store.
// Returns nil, nil if no token is stored.
func LoadDeviceToken(cfg Config) (*oauth2.Token, error) {
	stored, err := DeviceTokenStore(cfg).Get(auth.DefaultDeviceFlowTokenKey)
	if err != nil || stored == "" {
		return nil, nil //nolint:nilnil
	}
	var token oauth2.Token
	if err := json.Unmarshal([]byte(stored), &token); err != nil {
		return nil, fmt.Errorf("failed to parse cached token: %w", err)
	}
	return &token, nil
}

// SaveDeviceToken persists a device-flow token to the store.
func SaveDeviceToken(cfg Config, token *oauth2.Token) error {
	data, err := json.Marshal(token) //nolint:gosec // the token is stored in the keyring or token store on purpose
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}
	return DeviceTokenStore(cfg).Set(auth.DefaultDeviceFlowTokenKey, string(data))
}

// DeleteDeviceToken removes the device-flow token from the store.
func DeleteDeviceToken(cfg Config) error {
	return DeviceTokenStore(cfg).Delete(auth.DefaultDeviceFlowTokenKey)
}

// DeleteClientCredentialsToken removes the client-credentials token from the store.
func DeleteClientCredentialsToken(cfg Config) error {
	return ClientCredentialsTokenStore(cfg).Delete(auth.DefaultClientCredentialsFlowTokenKey)
}

// LoadClientCredentialsToken loads the cached client-credentials token, if any.
func LoadClientCredentialsToken(cfg Config) (*oauth2.Token, error) {
	stored, err := ClientCredentialsTokenStore(cfg).Get(auth.DefaultClientCredentialsFlowTokenKey)
	if err != nil || stored == "" {
		return nil, nil //nolint:nilnil
	}
	var token oauth2.Token
	if err := json.Unmarshal([]byte(stored), &token); err != nil {
		return nil, fmt.Errorf("failed to parse cached token: %w", err)
	}
	return &token, nil
}

// Claims holds the parsed fields we extract from a JWT access token.
type Claims struct {
	Subject  string    `json:"sub"`
	Realm    string    `json:"realm"`
	Org      string    `json:"organization"`
	Expiry   time.Time `json:"exp_time"`
	IssuedAt time.Time `json:"iat_time"`
}

// ExtractClaims parses the JWT payload (without verifying the signature) and
// returns the fields relevant for display.
//
// The result is display-only (e.g. eos_whoami). The signature is NOT verified,
// so the claims must never be used for authorization decisions.
func ExtractClaims(accessToken string) (*Claims, error) {
	parts := strings.Split(accessToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT: expected 3 parts, got %d", len(parts))
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse JWT payload: %w", err)
	}

	claims := &Claims{}
	if v, ok := raw["sub"].(string); ok {
		claims.Subject = v
	}
	if eos, ok := raw["eos"].(map[string]any); ok {
		if v, ok := eos["realm"].(string); ok {
			claims.Realm = v
		}
		if v, ok := eos["org"].(string); ok {
			claims.Org = v
		}
	}
	if v, ok := raw["exp"].(float64); ok {
		claims.Expiry = time.Unix(int64(v), 0)
	}
	if v, ok := raw["iat"].(float64); ok {
		claims.IssuedAt = time.Unix(int64(v), 0)
	}
	return claims, nil
}

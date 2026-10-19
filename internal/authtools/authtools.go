// Package authtools registers the eoscloud-mcp authentication tools
// (device-flow login, logout, whoami). They manage the token store of the
// local host, so only the eoscloud-mcp binary registers them; they are not
// part of the exported tools package.
package authtools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/viper"
	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
	"go.eoscloud.io/eoscloud-mcp/internal/client"
	"golang.org/x/oauth2"
)

// domainRegex matches valid domain names (copied from CLI utils.go).
var domainRegex = regexp.MustCompile(
	`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`,
)

func isValidDomain(domain string) bool {
	if len(domain) > 253 {
		return false
	}
	return domainRegex.MatchString(domain)
}

// deviceSession holds the DeviceAuthResponse stashed between login_start and login_complete.
type deviceSession struct {
	da  *oauth2.DeviceAuthResponse
	cfg mcpauth.Config
}

var (
	sessionMu sync.Mutex
	sessions  = make(map[string]*deviceSession)
)

func generateSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func storeSession(id string, s *deviceSession) {
	sessionMu.Lock()
	sessions[id] = s
	sessionMu.Unlock()

	// Auto-expire session when the device code expires.
	if !s.da.Expiry.IsZero() {
		ttl := time.Until(s.da.Expiry)
		if ttl > 0 {
			time.AfterFunc(ttl, func() {
				sessionMu.Lock()
				delete(sessions, id)
				sessionMu.Unlock()
			})
		}
	}
}

func popSession(id string) (*deviceSession, bool) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	s, ok := sessions[id]
	if ok {
		delete(sessions, id)
	}
	return s, ok
}

// registerAuthTools registers the auth-related MCP tools on the server.
// The eoscloud client parameter is accepted for consistency but not used by
// these tools — they operate directly on the auth layer.
func Register(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("eos_login_start",
			mcp.WithDescription("Start the eos cloud device-flow login. Returns a verification URL and user code. "+
				"The user must open the URL and enter the code to authorise this session. "+
				"After the user has authorised, call eos_login_complete with the returned session_id."),
			mcp.WithString("domain",
				mcp.Description("Optional eos cloud domain (e.g. eoscloud.io or staging.example.com). "+
					"If provided, overrides the configured basedomain for this session."),
			),
		),
		handleLoginStart,
	)

	s.AddTool(
		mcp.NewTool("eos_login_complete",
			mcp.WithDescription("Complete the eos cloud device-flow login started by eos_login_start. "+
				"Polls the auth server until the user has authorised (or the device code expires) and then "+
				"persists the token. Returns the authenticated identity claims on success."),
			mcp.WithString("session_id",
				mcp.Required(),
				mcp.Description("The session_id returned by eos_login_start."),
			),
		),
		handleLoginComplete,
	)

	s.AddTool(
		mcp.NewTool("eos_logout",
			mcp.WithDescription("Clear the locally stored eos cloud authentication tokens (device-flow and client-credentials). "+
				"Does not invalidate the token at the server side."),
		),
		handleLogout,
	)

	s.AddTool(
		mcp.NewTool("eos_whoami",
			mcp.WithDescription("Return information about the currently authenticated eos cloud identity by reading "+
				"the cached device-flow token."),
		),
		handleWhoAmI,
	)
}

func handleLoginStart(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if domain := mcp.ParseString(req, "domain", ""); domain != "" {
		if !isValidDomain(domain) {
			return errResult(fmt.Errorf("invalid domain %q: must be a valid domain name (e.g. eoscloud.io)", domain))
		}
		viper.Set("basedomain", domain)
	}

	cfg := mcpauth.ResolveConfig()

	if mcpauth.IsClientCredentials(cfg) {
		return errResult(fmt.Errorf(
			"client-credentials flow is configured: device-flow login is not applicable",
		))
	}

	oauthCfg := mcpauth.BuildOAuthConfig(cfg)

	// Use a background context — DeviceAuth is a single HTTP request and should be fast.
	da, err := oauthCfg.DeviceAuth(context.Background())
	if err != nil {
		return errResult(fmt.Errorf("device authorization request failed: %w", err))
	}

	sessionID, err := generateSessionID()
	if err != nil {
		return errResult(err)
	}

	storeSession(sessionID, &deviceSession{da: da, cfg: cfg})

	// Choose the best URL to show.
	verifyURL := da.VerificationURI
	if da.VerificationURIComplete != "" {
		verifyURL = da.VerificationURIComplete
	}

	type result struct {
		SessionID       string    `json:"session_id"`
		VerificationURL string    `json:"verification_url"`
		UserCode        string    `json:"user_code"`
		ExpiresAt       time.Time `json:"expires_at,omitzero"`
		Instructions    string    `json:"instructions"`
	}

	r := result{
		SessionID:       sessionID,
		VerificationURL: verifyURL,
		UserCode:        da.UserCode,
		Instructions: fmt.Sprintf(
			"Open %s in your browser and enter the code %s to authorise. "+
				"Then call eos_login_complete with session_id=%q.",
			verifyURL, da.UserCode, sessionID,
		),
	}
	if !da.Expiry.IsZero() {
		r.ExpiresAt = da.Expiry
	}

	return jsonResult(r)
}

func handleLoginComplete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sessionID := mcp.ParseString(req, "session_id", "")
	if sessionID == "" {
		return errResult(fmt.Errorf("session_id is required"))
	}

	sess, ok := popSession(sessionID)
	if !ok {
		return errResult(fmt.Errorf(
			"session %q not found — it may have expired or been used already; call eos_login_start to begin a new login",
			sessionID,
		))
	}

	oauthCfg := mcpauth.BuildOAuthConfig(sess.cfg)

	token, err := oauthCfg.DeviceAccessToken(ctx, sess.da)
	if err != nil {
		// Distinguish context cancellation / deadline exceeded from auth errors.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			// Re-stash the session so the user can call complete again.
			storeSession(sessionID, sess)
			return errResult(fmt.Errorf(
				"timed out waiting for authorisation — the session is still valid, try calling eos_login_complete again after authorising at the URL",
			))
		}

		var retrieveErr *oauth2.RetrieveError
		if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "authorization_pending" {
			// Re-stash so the user can retry.
			storeSession(sessionID, sess)
			return errResult(fmt.Errorf(
				"authorisation is still pending — please complete the login at the verification URL, then try eos_login_complete again in a few seconds",
			))
		}

		return errResult(fmt.Errorf("failed to obtain access token: %w", err))
	}

	if err := mcpauth.SaveDeviceToken(sess.cfg, token); err != nil {
		return errResult(fmt.Errorf("token obtained but failed to persist: %w", err))
	}

	// Persist config (best-effort: login already succeeded).
	configWarning := ""
	if err := client.WriteConfigWithoutDefaults(); err != nil {
		configWarning = fmt.Sprintf(" (warning: failed to persist config: %s)", err)
	}

	claims, err := mcpauth.ExtractClaims(token.AccessToken)
	if err != nil {
		// Non-fatal: return success without claims.
		return mcp.NewToolResultText("Login successful (could not parse token claims: " + err.Error() + ")" + configWarning), nil
	}

	type result struct {
		Message  string    `json:"message"`
		Subject  string    `json:"subject,omitempty"`
		Realm    string    `json:"realm,omitempty"`
		Org      string    `json:"org,omitempty"`
		TokenExp time.Time `json:"token_expires_at,omitzero"`
	}

	r := result{
		Message:  "Login successful" + configWarning,
		Subject:  claims.Subject,
		Realm:    claims.Realm,
		Org:      claims.Org,
		TokenExp: claims.Expiry,
	}
	return jsonResult(r)
}

func handleLogout(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cfg := mcpauth.ResolveConfig()

	var errs []string

	if err := mcpauth.DeleteDeviceToken(cfg); err != nil {
		errs = append(errs, fmt.Sprintf("device-flow token: %v", err))
	}
	if err := mcpauth.DeleteClientCredentialsToken(cfg); err != nil {
		errs = append(errs, fmt.Sprintf("client-credentials token: %v", err))
	}

	if len(errs) > 0 {
		return mcp.NewToolResultText(fmt.Sprintf(
			"Logout completed with warnings: %s", fmt.Sprintf("%v", errs),
		)), nil
	}
	return mcp.NewToolResultText("Logout successful — all cached tokens have been cleared."), nil
}

func handleWhoAmI(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cfg := mcpauth.ResolveConfig()

	if mcpauth.IsClientCredentials(cfg) {
		type result struct {
			AuthFlow string `json:"auth_flow"`
			ClientID string `json:"client_id"`
			Realm    string `json:"realm,omitempty"`
			Org      string `json:"org,omitempty"`
		}
		r := result{
			AuthFlow: "client-credentials",
			ClientID: cfg.ClientID,
		}
		// Best-effort: derive realm/org from the cached token, if any.
		if token, err := mcpauth.LoadClientCredentialsToken(cfg); err == nil && token != nil {
			if claims, err := mcpauth.ExtractClaims(token.AccessToken); err == nil {
				r.Realm = claims.Realm
				r.Org = claims.Org
			}
		}
		return jsonResult(r)
	}

	token, err := mcpauth.LoadDeviceToken(cfg)
	if err != nil {
		return errResult(fmt.Errorf("failed to load cached token: %w", err))
	}
	if token == nil {
		return mcp.NewToolResultText("Not authenticated — no cached device-flow token found. Call eos_login_start to log in."), nil
	}

	claims, err := mcpauth.ExtractClaims(token.AccessToken)
	if err != nil {
		return errResult(fmt.Errorf("failed to parse token claims: %w", err))
	}

	type result struct {
		AuthFlow   string    `json:"auth_flow"`
		Subject    string    `json:"subject,omitempty"`
		Realm      string    `json:"realm,omitempty"`
		Org        string    `json:"org,omitempty"`
		TokenExp   time.Time `json:"token_expires_at,omitzero"`
		HasRefresh bool      `json:"has_refresh_token"`
	}

	return jsonResult(result{
		AuthFlow:   "device-flow",
		Subject:    claims.Subject,
		Realm:      claims.Realm,
		Org:        claims.Org,
		TokenExp:   claims.Expiry,
		HasRefresh: token.RefreshToken != "",
	})
}

package client

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"

	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
)

// CheckAuthOnStartup inspects the current auth state and handles the
// EOS_MCP_LOGIN_AT_STARTUP env var.
//
//   - Default (env unset): if no usable cached token exists, prints a single
//     informational line to stderr and returns nil.
//   - EOS_MCP_LOGIN_AT_STARTUP=1 (truthy): runs the full device flow
//     synchronously, writing progress to stderr. Returns an error on failure.
//
// Skipped entirely when client-credentials flow is configured, because those
// tokens are obtained on-demand by the SDK.
func CheckAuthOnStartup(ctx context.Context) error {
	cfg := mcpauth.ResolveConfig()

	// Client-credentials: tokens are obtained on-demand; nothing to do.
	if mcpauth.IsClientCredentials(cfg) {
		return nil
	}

	// Determine whether the user opted into startup login.
	loginAtStartup := isTruthy(os.Getenv("EOS_MCP_LOGIN_AT_STARTUP"))

	// Check the cached device token.
	token, err := mcpauth.LoadDeviceToken(cfg)
	if err != nil {
		// Unreadable cache — treat as missing.
		token = nil
	}

	tokenUsable := token != nil && (token.Valid() || token.RefreshToken != "")

	if tokenUsable {
		// Silent continue — token will refresh on first API call.
		return nil
	}

	// No usable token.
	if !loginAtStartup {
		fmt.Fprintln(os.Stderr,
			"eoscloud-mcp: not authenticated — call eos_login_start from Claude to begin device-flow login",
		)
		return nil
	}

	// EOS_MCP_LOGIN_AT_STARTUP=1: run the device flow synchronously.
	return runStartupDeviceFlow(ctx, cfg)
}

// isTruthy returns true for "1", "true", "yes" (case-insensitive).
func isTruthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func runStartupDeviceFlow(ctx context.Context, cfg mcpauth.Config) error {
	oauthCfg := mcpauth.BuildOAuthConfig(cfg)

	da, err := oauthCfg.DeviceAuth(ctx)
	if err != nil {
		return fmt.Errorf("device authorization request failed: %w", err)
	}

	// Print to stderr — never stdout (which is the MCP protocol stream).
	if da.VerificationURIComplete != "" {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: open the following URL to log in:\n  %s\n", da.VerificationURIComplete)
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: user code: %s\n", da.UserCode)
		browserOpen(da.VerificationURIComplete)
	} else {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: open the following URL to log in:\n  %s\n", da.VerificationURI)
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: enter code: %s\n", da.UserCode)
		browserOpen(da.VerificationURI)
	}

	fmt.Fprintln(os.Stderr, "eoscloud-mcp: waiting for authorisation...")

	token, err := oauthCfg.DeviceAccessToken(ctx, da)
	if err != nil {
		return fmt.Errorf("device flow failed: %w", err)
	}

	if err := mcpauth.SaveDeviceToken(cfg, token); err != nil {
		return fmt.Errorf("failed to persist token: %w", err)
	}

	fmt.Fprintln(os.Stderr, "eoscloud-mcp: login successful")
	return nil
}

// browserOpen is the function used to open the user's browser to the OAuth
// verification URL. Tests override this to avoid spawning a real browser.
var browserOpen = openBrowser

// isAllowedLoginURL reports whether rawURL is safe to hand to the system
// browser: https, and a host that is the configured auth host or a subdomain of
// the configured basedomain.
func isAllowedLoginURL(rawURL string, cfg mcpauth.Config) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())

	if authURL, err := url.Parse(cfg.AuthBaseURL); err == nil {
		if ah := strings.ToLower(authURL.Hostname()); ah != "" && host == ah {
			return true
		}
	}
	if base := strings.ToLower(strings.Trim(cfg.BaseDomain, ".")); base != "" {
		return strings.HasSuffix(host, "."+base)
	}
	return false
}

// openBrowser attempts to open the URL in the system browser. The URL comes
// from the auth server's response, so it is validated first; URLs that fail
// validation are not opened (they are still printed to stderr by the caller).
// Errors are intentionally ignored — this is best-effort.
func openBrowser(rawURL string) {
	if !isAllowedLoginURL(rawURL, mcpauth.ResolveConfig()) {
		fmt.Fprintln(os.Stderr, "eoscloud-mcp: not opening browser automatically: URL host is not the configured auth host")
		return
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", rawURL) //nolint:gosec // opens the validated login URL in the user's browser
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL) //nolint:gosec // opens the validated login URL in the user's browser
	case "linux":
		// Check for WSL.
		if out, err := exec.Command("uname", "-r").Output(); err == nil {
			if strings.Contains(strings.ToLower(string(out)), "microsoft") {
				cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", rawURL) //nolint:gosec // opens the validated login URL in the user's browser
				break
			}
		}
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return
		}
		if path, err := exec.LookPath("xdg-open"); err == nil {
			cmd = exec.Command(path, rawURL) //nolint:gosec // opens the validated login URL in the user's browser
		}
	}
	if cmd != nil {
		_ = cmd.Start()
	}
}

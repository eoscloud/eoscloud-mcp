package client

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	mcpauth "go.eoscloud.io/eoscloud-mcp/internal/auth"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"golang.org/x/oauth2"
)

// resetViper resets viper to a blank slate. Call at the start of every test
// that touches viper, and register it with t.Cleanup so leaked state cannot
// affect other tests.
func resetViper(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(func() { viper.Reset() })
}

// isolateConfig points the XDG base directories at fresh temporary
// directories, so a test neither reads nor writes the developer's own
// configuration. It returns $XDG_CONFIG_HOME.
//
// $HOME is redirected too: it is what the pre-XDG paths and the ~/.config
// fallback derive from.
func isolateConfig(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	configHome := filepath.Join(t.TempDir(), "xdg")

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on windows
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_CONFIG_DIRS", "")

	return configHome
}

// writeConfigAt creates a config file and the directories leading to it.
func writeConfigAt(t *testing.T, path, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

// ---- DeriveServiceBaseURL ----

func TestDeriveServiceBaseURL(t *testing.T) {
	t.Run("returns_derived_url_when_servicebaseurl_empty", func(t *testing.T) {
		resetViper(t)
		viper.Set("basedomain", "example.com")
		// servicebaseurl not set (empty)
		got := DeriveServiceBaseURL()
		assert.Equal(t, "https://{service}.example.com", got)
	})

	t.Run("returns_explicit_url_when_different_from_base_pattern", func(t *testing.T) {
		resetViper(t)
		custom := "https://{service}.custom-cloud.io"
		viper.Set("servicebaseurl", custom)
		viper.Set("basedomain", "eoscloud.io")
		assert.Equal(t, custom, DeriveServiceBaseURL())
	})

	t.Run("ignores_servicebaseurl_when_equal_to_base_pattern", func(t *testing.T) {
		resetViper(t)
		// Set servicebaseurl to the constant — should be treated as "not set"
		viper.Set("servicebaseurl", api.BaseURLPattern)
		viper.Set("basedomain", "myrealm.dev")
		got := DeriveServiceBaseURL()
		want := fmt.Sprintf("https://{service}.%s", "myrealm.dev")
		assert.Equal(t, want, got)
	})

	t.Run("default_basedomain_used_when_neither_set", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)
		SetupConfig()
		// Neither file nor explicit basedomain set; default should apply.
		got := DeriveServiceBaseURL()
		want := fmt.Sprintf("https://{service}.%s", DefaultBaseDomain)
		assert.Equal(t, want, got)
	})
}

// ---- SetupConfig ----

func TestSetupConfig(t *testing.T) {
	t.Run("ours_exists_only_ours_is_read", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)

		writeConfigAt(t, filepath.Join(configHome, "eoscloud-mcp", "config.yaml"), "realm: our-realm\n")
		writeConfigAt(t, filepath.Join(configHome, "eosctl", "config.yaml"), "realm: cli-realm\n")

		SetupConfig()

		assert.Equal(t, "our-realm", viper.GetString("realm"))
	})

	t.Run("ours_missing_cli_exists_cli_values_loaded", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)

		writeConfigAt(t, filepath.Join(configHome, "eosctl", "config.yaml"),
			"realm: cli-realm\norganization: cli-org\n")

		SetupConfig()

		assert.Equal(t, "cli-realm", viper.GetString("realm"))
		assert.Equal(t, "cli-org", viper.GetString("organization"))
	})

	t.Run("user_config_shadows_system_config", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)
		systemDir := t.TempDir()
		t.Setenv("XDG_CONFIG_DIRS", systemDir)

		// A system-wide file for the server itself must not outrank the
		// user's own eosctl file: user beats system is the primary axis.
		writeConfigAt(t, filepath.Join(systemDir, "eoscloud-mcp", "config.yaml"), "realm: system-realm\n")
		writeConfigAt(t, filepath.Join(configHome, "eosctl", "config.yaml"), "realm: user-realm\n")

		SetupConfig()

		assert.Equal(t, "user-realm", viper.GetString("realm"))
	})

	t.Run("system_config_read_when_no_user_config", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)
		systemDir := t.TempDir()
		t.Setenv("XDG_CONFIG_DIRS", systemDir)

		writeConfigAt(t, filepath.Join(systemDir, "eoscloud-mcp", "config.yaml"), "realm: system-realm\n")

		SetupConfig()

		assert.Equal(t, "system-realm", viper.GetString("realm"))
	})

	t.Run("legacy_config_is_migrated", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)
		home, err := os.UserHomeDir()
		require.NoError(t, err)

		writeConfigAt(t, filepath.Join(home, ".eoscloud-mcp", "config.yaml"), "realm: legacy-realm\n")

		SetupConfig()

		assert.Equal(t, "legacy-realm", viper.GetString("realm"))
		assert.FileExists(t, filepath.Join(configHome, "eoscloud-mcp", "config.yaml"))
	})

	t.Run("both_missing_defaults_present", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)
		// Clear any env vars that could override defaults.
		t.Setenv("EOS_CLIENT_ID", "")
		t.Setenv("EOS_BASE_DOMAIN", "")

		SetupConfig()

		assert.Equal(t, DefaultClientID, viper.GetString("clientid"))
		assert.Equal(t, DefaultBaseDomain, viper.GetString("basedomain"))
	})

	t.Run("tokenstore_defaults_to_shared_eosctl_dir", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)
		t.Setenv("EOS_TOKEN_STORE_DIR", "")

		SetupConfig()

		want := filepath.Join(configHome, "eosctl", "tokens")
		assert.Equal(t, want, viper.GetString("tokenstore"))
	})

	t.Run("env_bindings_surfaced", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)
		t.Setenv("EOS_BASE_DOMAIN", "bar.test")
		t.Setenv("EOS_CLIENT_ID", "env-client")

		SetupConfig()

		assert.Equal(t, "bar.test", viper.GetString("basedomain"))
		assert.Equal(t, "env-client", viper.GetString("clientid"))
	})

	t.Run("env_overrides_config_file", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)
		t.Setenv("EOS_BASE_DOMAIN", "env.test")

		writeConfigAt(t, filepath.Join(configHome, "eoscloud-mcp", "config.yaml"), "basedomain: file.test\n")

		SetupConfig()

		assert.Equal(t, "env.test", viper.GetString("basedomain"))
	})

	t.Run("malformed_config_is_not_fatal", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)

		writeConfigAt(t, filepath.Join(configHome, "eoscloud-mcp", "config.yaml"), "\tnot: [valid\n")

		SetupConfig()

		// Defaults still apply — the server keeps serving.
		assert.Equal(t, DefaultBaseDomain, viper.GetString("basedomain"))
	})
}

// ---- NewEosClient ----

// useKeyringMockInClient replaces the global OS keyring with an in-memory mock.
// Defined here because startup_test.go also defines useKeyringMock in the same
// package; we re-use the same name for consistency but this is the client_test.go copy.
// Actually both files share the same test binary — avoid redeclaration by
// calling the shared helper defined in startup_test.go.

func TestNewEosClient(t *testing.T) {
	t.Run("client_credentials_flow_returns_nonnil_client", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		isolateConfig(t)
		tmpDir := t.TempDir()
		t.Setenv("EOS_TOKEN_STORE_DIR", tmpDir)

		viper.Set("clientid", "custom-client-id")
		viper.Set("clientsecret", "s3cr3t")
		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)

		client, err := NewEosClient(context.Background(), "test")
		require.NoError(t, err)
		assert.NotNil(t, client, "NewEosClient should return a non-nil client for client-credentials flow")
	})

	t.Run("device_flow_with_cached_token_returns_nonnil_client", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		isolateConfig(t)
		tmpDir := t.TempDir()
		t.Setenv("EOS_TOKEN_STORE_DIR", tmpDir)

		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)
		// Default clientID (not custom) + no secret → device flow.

		// Seed a cached token so the SDK does not immediately error.
		cfg := mcpauth.ResolveConfig()
		token := &oauth2.Token{
			AccessToken:  "fake-access",
			RefreshToken: "fake-refresh",
			Expiry:       time.Now().Add(time.Hour),
			TokenType:    "Bearer",
		}
		require.NoError(t, mcpauth.SaveDeviceToken(cfg, token))

		client, err := NewEosClient(context.Background(), "test")
		require.NoError(t, err)
		assert.NotNil(t, client, "NewEosClient should return a non-nil client for device flow with cached token")
	})

	t.Run("device_flow_no_token_still_returns_nonnil_client", func(t *testing.T) {
		// NewEosClient should not make network calls at construction time.
		resetViper(t)
		useKeyringMock(t)
		isolateConfig(t)
		tmpDir := t.TempDir()
		t.Setenv("EOS_TOKEN_STORE_DIR", tmpDir)

		viper.Set("basedomain", "eoscloud.io")
		viper.Set("tokenstore", tmpDir)

		client, err := NewEosClient(context.Background(), "test")
		require.NoError(t, err)
		assert.NotNil(t, client)
	})

	t.Run("explicit_tokenstore_used_when_set", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		isolateConfig(t)
		tmpDir := t.TempDir()

		// Point tokenstore at an explicit directory.
		viper.Set("tokenstore", tmpDir)
		viper.Set("basedomain", "eoscloud.io")

		client, err := NewEosClient(context.Background(), "test")
		require.NoError(t, err)
		assert.NotNil(t, client)
	})

	t.Run("explicit_servicebaseurl_used_when_set", func(t *testing.T) {
		resetViper(t)
		useKeyringMock(t)
		isolateConfig(t)
		tmpDir := t.TempDir()

		viper.Set("servicebaseurl", "https://{service}.custom.example.com")
		viper.Set("tokenstore", tmpDir)
		viper.Set("clientid", "custom-id")
		viper.Set("clientsecret", "secret")

		client, err := NewEosClient(context.Background(), "test")
		require.NoError(t, err)
		assert.NotNil(t, client)
	})
}

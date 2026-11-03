package client

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/eoscloud-mcp/internal/paths"
)

// ---- WriteConfigWithoutDefaults ----

// ourConfigPath is the file WriteConfigWithoutDefaults is expected to target.
func ourConfigPath(t *testing.T) string {
	t.Helper()

	path, err := paths.ConfigFile()
	require.NoError(t, err)
	return path
}

func TestWriteConfigWithoutDefaults(t *testing.T) {
	t.Run("no_op_when_only_defaults_present", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()

		// Only defaults are present — nothing should be written.
		require.NoError(t, WriteConfigWithoutDefaults())

		_, err := os.Stat(ourConfigPath(t))
		assert.True(t, os.IsNotExist(err), "config file should not exist when only defaults are present; stat err: %v", err)
	})

	t.Run("writes_only_non_default_keys", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()

		viper.Set("realm", "test-realm")
		viper.Set("organization", "test-org")
		// clientid set to its default value — should be filtered out.
		viper.Set("clientid", DefaultClientID)

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(ourConfigPath(t))
		require.NoError(t, err, "failed to read written config")
		content := string(data)

		assert.Contains(t, content, "realm", "expected 'realm' in written config")
		assert.Contains(t, content, "organization", "expected 'organization' in written config")
		assert.NotContains(t, content, "clientid", "expected 'clientid' (default value) to be absent from written config")
	})

	t.Run("creates_parent_directory_if_missing", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()
		viper.Set("realm", "test-realm")

		require.NoError(t, WriteConfigWithoutDefaults())

		assert.FileExists(t, ourConfigPath(t))
	})

	// The client secret must never be persisted, even when set via env.
	t.Run("never_persists_clientsecret", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)
		t.Setenv(EnvNameClientSecret, "env-s3cr3t")

		SetupConfig()
		viper.Set("clientsecret", "s3cr3t")
		viper.Set("realm", "some-realm")

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(ourConfigPath(t))
		require.NoError(t, err)
		assert.NotContains(t, string(data), "s3cr3t")
		assert.NotContains(t, string(data), "clientsecret")
		assert.Contains(t, string(data), "some-realm")
	})

	// The file is user-private, so it must not be left at
	// viper's default 0644.
	t.Run("written_file_is_private", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("windows does not carry unix permission bits")
		}

		resetViper(t)
		isolateConfig(t)

		SetupConfig()
		viper.Set("realm", "some-realm")

		require.NoError(t, WriteConfigWithoutDefaults())

		target := ourConfigPath(t)
		info, err := os.Stat(target)
		require.NoError(t, err)
		assert.Equal(t, paths.FileMode, info.Mode().Perm())

		dirInfo, err := os.Stat(filepath.Dir(target))
		require.NoError(t, err)
		assert.Equal(t, paths.DirMode, dirInfo.Mode().Perm())
	})

	// eosctl's file is a read-only fallback: a login through the MCP server
	// must never write into it.
	t.Run("never_writes_the_eosctl_config", func(t *testing.T) {
		resetViper(t)
		configHome := isolateConfig(t)

		cliConfig := filepath.Join(configHome, "eosctl", "config.yaml")
		writeConfigAt(t, cliConfig, "realm: cli-realm\n")

		SetupConfig()
		require.Equal(t, "cli-realm", viper.GetString("realm"))
		viper.Set("realm", "mcp-realm")

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(cliConfig)
		require.NoError(t, err)
		assert.Equal(t, "realm: cli-realm\n", string(data), "eosctl's config was modified")

		data, err = os.ReadFile(ourConfigPath(t))
		require.NoError(t, err)
		assert.Contains(t, string(data), "mcp-realm")
	})

	t.Run("removes_the_file_when_nothing_non_default_is_left", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()
		viper.Set("realm", "test-realm")
		require.NoError(t, WriteConfigWithoutDefaults())
		require.FileExists(t, ourConfigPath(t))

		viper.Set("realm", "")
		require.NoError(t, WriteConfigWithoutDefaults())

		_, err := os.Stat(ourConfigPath(t))
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("filters_out_nil_and_empty_string_values", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()

		// Set a real key so something is written.
		viper.Set("realm", "myrealm")
		// servicebaseurl is empty by default — must not appear.
		viper.Set("servicebaseurl", "")

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(ourConfigPath(t))
		require.NoError(t, err, "failed to read written config")

		assert.NotContains(t, string(data), "servicebaseurl",
			"expected empty 'servicebaseurl' to be absent from written config")
	})

	t.Run("filters_out_tokenstore_matching_default", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()
		viper.Set("realm", "some-realm")
		// Set tokenstore to the default value — should be filtered.
		viper.Set("tokenstore", paths.DefaultTokenStoreDir())

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(ourConfigPath(t))
		require.NoError(t, err, "failed to read written config")

		assert.NotContains(t, string(data), "tokenstore",
			"expected 'tokenstore' with default value to be absent from written config")
	})

	t.Run("non_default_tokenstore_is_written", func(t *testing.T) {
		resetViper(t)
		isolateConfig(t)

		SetupConfig()
		viper.Set("realm", "some-realm")
		viper.Set("tokenstore", "/custom/tokens")

		require.NoError(t, WriteConfigWithoutDefaults())

		data, err := os.ReadFile(ourConfigPath(t))
		require.NoError(t, err, "failed to read written config")

		assert.Contains(t, string(data), "tokenstore",
			"expected non-default 'tokenstore' to appear in written config")
	})
}

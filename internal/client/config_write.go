package client

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"go.eoscloud.io/eoscloud-mcp/internal/paths"
)

// secretKeys are never persisted to config.yaml, even when set via env or flags.
var secretKeys = map[string]bool{
	ViperKeyClientSecret: true,
}

// WriteConfigWithoutDefaults writes the current viper configuration to the
// server's own config file, omitting any keys whose values match their
// defaults. When nothing non-default is left the file is removed instead, so
// that a config reduced back to defaults does not linger.
//
// The parent directory is created on demand, so a server that never persists
// anything writes no files at all.
func WriteConfigWithoutDefaults() error {
	defaults := map[string]any{
		ViperKeyClientID:       DefaultClientID,
		ViperKeyBaseDomain:     DefaultBaseDomain,
		ViperKeyTokenStoreDir:  paths.DefaultTokenStoreDir(),
		ViperKeyServiceBaseURL: "",
	}

	// Deliberately not viper.ConfigFileUsed(): that is empty when no file was
	// found, and may point at eosctl's file or into a read-only
	// $XDG_CONFIG_DIRS entry, neither of which must ever be written to.
	target, err := paths.ConfigFile()
	if err != nil {
		return err
	}

	filtered := viper.New()
	for k, v := range viper.AllSettings() {
		if secretKeys[k] || v == nil || v == "" || defaults[k] == v {
			continue
		}
		filtered.Set(k, v)
	}
	filtered.SetConfigFile(target)

	if len(filtered.AllKeys()) == 0 {
		// Nothing worth persisting. The file may never have existed, since it
		// is only created on demand.
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(target), paths.DirMode); err != nil {
		return err
	}
	if err := filtered.WriteConfig(); err != nil {
		return err
	}

	// viper writes 0644; tighten it since the file is user-private.
	return os.Chmod(target, paths.FileMode)
}

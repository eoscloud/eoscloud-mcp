// Package paths resolves eoscloud-mcp's on-disk locations from the XDG base
// directories and migrates them from the layout used before XDG conformance.
//
// Two application directories are involved. The server writes its own
// configuration under eoscloud-mcp/, so it can be configured independently of
// eosctl and never modifies eosctl's file. It reads eosctl/ as a fallback and
// shares its token cache, because both use the same eosctl-* keyring service
// names — a login through either tool is picked up by the other.
package paths

import (
	"os"
	"path/filepath"

	"go.eoscloud.io/eoscloud-mcp/internal/xdg"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

const (
	// ConfigName and ConfigType are the viper config name and extension, so
	// the resolved file is <dir>/config.yaml.
	ConfigName = "config"
	ConfigType = "yaml"

	// appDirName holds the server's own configuration — the only directory it
	// writes to.
	appDirName = "eoscloud-mcp"

	// cliAppDirName is eosctl's directory, matching go-eoscloud's own
	// defaultConfigDirName. It is read as a fallback and holds the shared
	// token cache.
	cliAppDirName = "eosctl"

	// tokenStoreDirName is the directory below the config directory holding
	// per-service token files.
	tokenStoreDirName = "tokens"

	// legacyAppDirName is the dot-directory used before XDG conformance.
	legacyAppDirName = ".eoscloud-mcp"

	// legacyCLIAppDirName is the pre-XDG dot-directory that held the token
	// cache this server defaulted to.
	legacyCLIAppDirName = ".eosctl"
)

// ConfigDir returns the directory holding the server's writable configuration.
func ConfigDir() (string, error) {
	home, err := xdg.ConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, appDirName), nil
}

// ConfigFile returns the path of the server's writable configuration file.
// This is the only file eoscloud-mcp writes configuration to.
func ConfigFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigName+"."+ConfigType), nil
}

// SearchDirs returns the configuration directories in precedence order. The
// primary axis is XDG's: the user's writable directories before the read-only
// system ones from $XDG_CONFIG_DIRS, so a system-wide default never shadows
// something the user set. Within each level the server's own directory comes
// before eosctl's, which is only a fallback.
func SearchDirs() ([]string, error) {
	home, err := xdg.ConfigHome()
	if err != nil {
		return nil, err
	}

	dirs := []string{
		filepath.Join(home, appDirName),
		filepath.Join(home, cliAppDirName),
	}
	for _, systemDir := range xdg.ConfigDirs() {
		dirs = append(dirs,
			filepath.Join(systemDir, appDirName),
			filepath.Join(systemDir, cliAppDirName),
		)
	}
	return dirs, nil
}

// TokenStoreDir returns the directory used for file-based token storage when
// the OS keyring is unavailable. It resolves under eosctl's directory rather
// than the server's own, so that eosctl and eoscloud-mcp share one cache — as
// they already share the eosctl-* keyring service names.
//
// This intentionally overrides auth.DefaultTokenStoreDir, which resolves via
// os.UserConfigDir and would place tokens under ~/Library/Application Support
// on darwin while the configuration lives in ~/.config. Keeping both under the
// same directory means one documented location per platform.
func TokenStoreDir() (string, error) {
	home, err := xdg.ConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, cliAppDirName, tokenStoreDirName), nil
}

// DefaultTokenStoreDir resolves the token store location, deferring to the
// library default only when the XDG base directories are unavailable — $HOME
// and $XDG_CONFIG_HOME both unset, as in some containers and CI runners. The
// library has no fallback location either: it returns an empty path, and the
// file token store then fails with auth.ErrNoTokenDir unless tokenstore is set.
func DefaultTokenStoreDir() string {
	dir, err := TokenStoreDir()
	if err != nil {
		return auth.DefaultTokenStoreDir()
	}
	return dir
}

// legacyConfigFile returns the pre-XDG configuration path,
// ~/.eoscloud-mcp/config.yaml.
func legacyConfigFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, legacyAppDirName, ConfigName+"."+ConfigType), nil
}

// legacyTokenStoreDirs returns the token directories used by earlier releases,
// newest first.
//
// The first two are go-eoscloud's own defaults, which moved once already: it
// was <UserConfigDir>/.eosctl/tokens before v0.0.0-20260827082908-cc09b3663eca
// and <UserConfigDir>/eosctl/tokens after. The third is ~/.eosctl/tokens,
// which this server hardcoded on every platform. On linux without
// XDG_CONFIG_HOME the newest is also the current target, so callers must skip
// candidates equal to it.
func legacyTokenStoreDirs() []string {
	var dirs []string

	if dir, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs,
			filepath.Join(dir, cliAppDirName, tokenStoreDirName),
			filepath.Join(dir, legacyCLIAppDirName, tokenStoreDirName),
		)
	}

	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, legacyCLIAppDirName, tokenStoreDirName))
	}

	return dirs
}

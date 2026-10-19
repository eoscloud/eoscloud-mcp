// Package xdg resolves base directories following the XDG Base Directory
// Specification.
//
// This deliberately does not use os.UserConfigDir, which returns platform
// native locations on darwin and windows and ignores XDG_CONFIG_HOME there.
// eoscloud-mcp honors the XDG variables on every platform, so that a single
// documented layout applies everywhere — and so that it resolves to the same
// directories as eosctl, whose configuration and token cache it shares.
package xdg

import (
	"os"
	"path/filepath"
)

const (
	envConfigHome = "XDG_CONFIG_HOME"
	envConfigDirs = "XDG_CONFIG_DIRS"
)

// ConfigHome returns $XDG_CONFIG_HOME, falling back to ~/.config when it is
// unset, empty, or relative.
func ConfigHome() (string, error) {
	return configHome(os.Getenv, os.UserHomeDir)
}

// ConfigDirs returns the preference-ordered $XDG_CONFIG_DIRS entries, falling
// back to the spec default of /etc/xdg when none are usable.
func ConfigDirs() []string {
	return configDirs(os.Getenv)
}

// configHome and configDirs take their environment and home lookups as
// parameters so tests can exercise them without mutating the process.
func configHome(getenv func(string) string, home func() (string, error)) (string, error) {
	// The spec requires a relative base directory to be ignored rather than
	// resolved against the working directory. filepath.IsAbs also rejects the
	// empty string, which covers the unset case.
	if dir := getenv(envConfigHome); filepath.IsAbs(dir) {
		return dir, nil
	}

	dir, err := home()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".config"), nil
}

func configDirs(getenv func(string) string) []string {
	// filepath.SplitList rather than a literal ":" separator: on windows that
	// is ";", where ":" would split "C:\..." apart at the drive letter.
	var dirs []string
	for _, dir := range filepath.SplitList(getenv(envConfigDirs)) {
		if filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}

	if len(dirs) == 0 {
		return []string{filepath.FromSlash("/etc/xdg")}
	}
	return dirs
}

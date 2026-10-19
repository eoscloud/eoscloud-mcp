package paths

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// setupHome points the legacy locations (derived from $HOME) and the XDG target
// (from $XDG_CONFIG_HOME) at two separate fresh directories, so a migration
// between them is observable.
func setupHome(t *testing.T) (home, configHome string) {
	t.Helper()

	home = t.TempDir()
	configHome = filepath.Join(t.TempDir(), "xdg")

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on windows
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_CONFIG_DIRS", "")

	return home, configHome
}

func writeFileAt(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

func readFileAt(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	return string(data)
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected %s to be absent, stat error = %v", path, err)
	}
}

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()

	if runtime.GOOS == "windows" {
		return // windows does not carry unix permission bits
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%s): %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("mode of %s = %#o, want %#o", path, got, want)
	}
}

func TestMigrateLegacyPaths_MovesLegacyConfig(t *testing.T) {
	home, _ := setupHome(t)

	legacy := filepath.Join(home, ".eoscloud-mcp", "config.yaml")
	writeFileAt(t, legacy, "basedomain: eoscloud.dev\n")

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	target, err := ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile() error = %v", err)
	}

	if got := readFileAt(t, target); got != "basedomain: eoscloud.dev\n" {
		t.Fatalf("migrated content = %q", got)
	}
	assertAbsent(t, legacy)

	// The emptied legacy directory is cleaned up rather than left behind.
	assertAbsent(t, filepath.Join(home, ".eoscloud-mcp"))

	assertMode(t, target, FileMode)
	assertMode(t, filepath.Dir(target), DirMode)

	if !strings.Contains(buf.String(), "moved configuration file") {
		t.Fatalf("expected a migration notice, got: %s", buf.String())
	}
}

func TestMigrateLegacyPaths_KeepsExistingConfig(t *testing.T) {
	home, _ := setupHome(t)

	legacy := filepath.Join(home, ".eoscloud-mcp", "config.yaml")
	writeFileAt(t, legacy, "basedomain: legacy.example\n")

	target, err := ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile() error = %v", err)
	}
	writeFileAt(t, target, "basedomain: current.example\n")

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	if got := readFileAt(t, target); got != "basedomain: current.example\n" {
		t.Fatalf("existing config was overwritten: %q", got)
	}
	if got := readFileAt(t, legacy); got != "basedomain: legacy.example\n" {
		t.Fatalf("legacy config was modified: %q", got)
	}
	if !strings.Contains(buf.String(), "is ignored because") {
		t.Fatalf("expected an ignored-legacy warning, got: %s", buf.String())
	}
}

// The pre-XDG code created its config directory on every invocation. Migration
// must not reintroduce that: a run with nothing to migrate touches no disk.
func TestMigrateLegacyPaths_CreatesNothingWhenNoLegacyState(t *testing.T) {
	_, configHome := setupHome(t)

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	assertAbsent(t, configHome)
	if buf.Len() != 0 {
		t.Fatalf("expected no output, got: %s", buf.String())
	}
}

func TestMigrateLegacyPaths_MovesLegacyTokenStore(t *testing.T) {
	setupHome(t)

	target, err := TokenStoreDir()
	if err != nil {
		t.Fatalf("TokenStoreDir() error = %v", err)
	}

	candidates := tokenStoreCandidates(target, legacyTokenStoreDirs())
	if len(candidates) == 0 {
		t.Skip("no legacy token candidate distinct from the target on this platform")
	}
	legacy := candidates[len(candidates)-1]
	writeFileAt(t, filepath.Join(legacy, "eosctl-device"), `{"access_token":"x"}`)

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	if got := readFileAt(t, filepath.Join(target, "eosctl-device")); got != `{"access_token":"x"}` {
		t.Fatalf("migrated token = %q", got)
	}
	assertAbsent(t, legacy)
	assertMode(t, target, DirMode)

	// The legacy layout may have left the token world-readable.
	assertMode(t, filepath.Join(target, "eosctl-device"), FileMode)

	if !strings.Contains(buf.String(), "moved token store") {
		t.Fatalf("expected a migration notice, got: %s", buf.String())
	}
}

// A candidate that resolves to the target must be left alone: renaming it onto
// itself would destroy the tokens.
func TestMigrateLegacyPaths_LeavesTokenStoreAtTargetAlone(t *testing.T) {
	setupHome(t)

	target, err := TokenStoreDir()
	if err != nil {
		t.Fatalf("TokenStoreDir() error = %v", err)
	}
	writeFileAt(t, filepath.Join(target, "eosctl-device"), `{"access_token":"keep"}`)

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	if got := readFileAt(t, filepath.Join(target, "eosctl-device")); got != `{"access_token":"keep"}` {
		t.Fatalf("token at target was modified: %q", got)
	}
}

// Both items migrate in a single pass; neither depends on the other.
func TestMigrateLegacyPaths_MovesConfigAndTokensTogether(t *testing.T) {
	home, _ := setupHome(t)

	legacyConfig := filepath.Join(home, ".eoscloud-mcp", "config.yaml")
	writeFileAt(t, legacyConfig, "basedomain: eoscloud.dev\n")

	tokenTarget, err := TokenStoreDir()
	if err != nil {
		t.Fatalf("TokenStoreDir() error = %v", err)
	}
	candidates := tokenStoreCandidates(tokenTarget, legacyTokenStoreDirs())
	if len(candidates) == 0 {
		t.Skip("no legacy token candidate distinct from the target on this platform")
	}
	legacyTokens := candidates[len(candidates)-1]
	writeFileAt(t, filepath.Join(legacyTokens, "eosctl-device"), `{"access_token":"x"}`)

	var buf bytes.Buffer
	MigrateLegacyPaths(&buf)

	configTarget, err := ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile() error = %v", err)
	}
	if got := readFileAt(t, configTarget); got != "basedomain: eoscloud.dev\n" {
		t.Fatalf("config not migrated: %q", got)
	}
	if got := readFileAt(t, filepath.Join(tokenTarget, "eosctl-device")); got != `{"access_token":"x"}` {
		t.Fatalf("token store not migrated: %q", got)
	}

	assertAbsent(t, legacyConfig)
	assertAbsent(t, legacyTokens)
}

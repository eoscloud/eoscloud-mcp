package paths

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestPaths_ComposeUnderXDGConfigHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)

	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir() error = %v", err)
	}
	if want := filepath.Join(root, "eoscloud-mcp"); dir != want {
		t.Fatalf("ConfigDir() = %q, want %q", dir, want)
	}

	file, err := ConfigFile()
	if err != nil {
		t.Fatalf("ConfigFile() error = %v", err)
	}
	if want := filepath.Join(root, "eoscloud-mcp", "config.yaml"); file != want {
		t.Fatalf("ConfigFile() = %q, want %q", file, want)
	}

	// Tokens live under eosctl's directory, not the server's own: the cache is
	// shared, as the eosctl-* keyring service names already are.
	tokens, err := TokenStoreDir()
	if err != nil {
		t.Fatalf("TokenStoreDir() error = %v", err)
	}
	if want := filepath.Join(root, "eosctl", "tokens"); tokens != want {
		t.Fatalf("TokenStoreDir() = %q, want %q", tokens, want)
	}
}

// User directories must come first so that they shadow the read-only system
// directories, and within each level the server's own directory must shadow
// eosctl's, which is only a fallback.
func TestSearchDirs_UserDirsTakePrecedence(t *testing.T) {
	root := t.TempDir()
	system := filepath.FromSlash("/etc/xdg-test")
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_CONFIG_DIRS", system)

	got, err := SearchDirs()
	if err != nil {
		t.Fatalf("SearchDirs() error = %v", err)
	}

	want := []string{
		filepath.Join(root, "eoscloud-mcp"),
		filepath.Join(root, "eosctl"),
		filepath.Join(system, "eoscloud-mcp"),
		filepath.Join(system, "eosctl"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchDirs() = %v, want %v", got, want)
	}
}

func TestDefaultTokenStoreDir_MatchesTokenStoreDir(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)

	want, err := TokenStoreDir()
	if err != nil {
		t.Fatalf("TokenStoreDir() error = %v", err)
	}
	if got := DefaultTokenStoreDir(); got != want {
		t.Fatalf("DefaultTokenStoreDir() = %q, want %q", got, want)
	}
}

func TestTokenStoreCandidates(t *testing.T) {
	target := filepath.FromSlash("/cfg/eosctl/tokens")
	other := filepath.FromSlash("/other/eosctl/tokens")

	tests := []struct {
		name   string
		legacy []string
		want   []string
	}{
		{
			name:   "candidate equal to the target is dropped",
			legacy: []string{target, other},
			want:   []string{other},
		},
		{
			name:   "equality ignores redundant separators",
			legacy: []string{filepath.FromSlash("/cfg//eosctl/./tokens")},
			want:   nil,
		},
		{
			name:   "distinct candidates keep their order",
			legacy: []string{other, filepath.FromSlash("/third/tokens")},
			want:   []string{other, filepath.FromSlash("/third/tokens")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tokenStoreCandidates(target, tt.legacy)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("tokenStoreCandidates() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The server's own hardcoded pre-XDG default, ~/.eosctl/tokens, must be among
// the candidates: it is not one of go-eoscloud's defaults, so nothing else
// migrates it.
func TestLegacyTokenStoreDirs_IncludesHomeDotEosctl(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on windows

	want := filepath.Join(home, ".eosctl", "tokens")
	for _, dir := range legacyTokenStoreDirs() {
		if dir == want {
			return
		}
	}
	t.Fatalf("legacyTokenStoreDirs() = %v, want it to contain %q", legacyTokenStoreDirs(), want)
}

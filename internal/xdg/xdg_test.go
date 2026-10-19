package xdg

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

// env builds a getenv stub from a map, so tests never mutate the process.
func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func homeOK(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

func homeErr(err error) func() (string, error) {
	return func() (string, error) { return "", err }
}

func TestConfigHome(t *testing.T) {
	home := filepath.FromSlash("/home/tester")
	absolute := filepath.FromSlash("/custom/config")

	tests := []struct {
		name string
		set  string
		want string
	}{
		{
			name: "unset falls back to ~/.config",
			set:  "",
			want: filepath.Join(home, ".config"),
		},
		{
			name: "absolute path is used verbatim",
			set:  absolute,
			want: absolute,
		},
		{
			// The spec requires relative base directories to be ignored
			// rather than resolved against the working directory.
			name: "relative path is ignored",
			set:  filepath.FromSlash("relative/config"),
			want: filepath.Join(home, ".config"),
		},
		{
			name: "empty value is treated as unset",
			set:  "",
			want: filepath.Join(home, ".config"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := configHome(env(map[string]string{envConfigHome: tt.set}), homeOK(home))
			if err != nil {
				t.Fatalf("configHome() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("configHome() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConfigHome_HomeUnavailableWithoutXDG(t *testing.T) {
	sentinel := errors.New("no home")

	if _, err := configHome(env(nil), homeErr(sentinel)); !errors.Is(err, sentinel) {
		t.Fatalf("configHome() error = %v, want %v", err, sentinel)
	}
}

// XDG_CONFIG_HOME is authoritative on its own and does not depend on $HOME, so
// an unresolvable home must not mask it.
func TestConfigHome_XDGWinsWhenHomeUnavailable(t *testing.T) {
	absolute := filepath.FromSlash("/custom/config")

	got, err := configHome(
		env(map[string]string{envConfigHome: absolute}),
		homeErr(errors.New("no home")),
	)
	if err != nil {
		t.Fatalf("configHome() error = %v", err)
	}
	if got != absolute {
		t.Fatalf("configHome() = %q, want %q", got, absolute)
	}
}

func TestConfigDirs(t *testing.T) {
	first := filepath.FromSlash("/etc/xdg-first")
	second := filepath.FromSlash("/etc/xdg-second")
	sep := string(filepath.ListSeparator)

	tests := []struct {
		name string
		set  string
		want []string
	}{
		{
			name: "unset falls back to the spec default",
			set:  "",
			want: []string{filepath.FromSlash("/etc/xdg")},
		},
		{
			name: "entries keep their order",
			set:  first + sep + second,
			want: []string{first, second},
		},
		{
			name: "relative and empty entries are dropped",
			set:  sep + "relative" + sep + first + sep,
			want: []string{first},
		},
		{
			name: "no usable entry falls back to the spec default",
			set:  "relative" + sep + "also/relative",
			want: []string{filepath.FromSlash("/etc/xdg")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := configDirs(env(map[string]string{envConfigDirs: tt.set}))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("configDirs() = %v, want %v", got, tt.want)
			}
		})
	}
}

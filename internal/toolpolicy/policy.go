package toolpolicy

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Environment variable names.
const (
	EnvReadOnly      = "EOS_MCP_READ_ONLY"
	EnvEnabledTools  = "EOS_MCP_ENABLED_TOOLS"
	EnvDisabledTools = "EOS_MCP_DISABLED_TOOLS"
)

// localAuthTools stay available in read-only mode: they only manage the
// local login state and never change eos cloud resources.
var localAuthTools = map[string]bool{
	"eos_login_start":    true,
	"eos_login_complete": true,
	"eos_whoami":         true,
	"eos_logout":         true,
}

// Config selects which tools stay exposed.
type Config struct {
	// ReadOnly removes every tool that is not read-only, except the local
	// authentication tools.
	ReadOnly bool
	// Enabled, when non-empty, keeps only the tools matching one of its
	// names or path.Match globs.
	Enabled []string
	// Disabled removes the tools matching one of its names or globs. It is
	// applied after Enabled.
	Disabled []string
}

// ConfigFromEnv reads the configuration from the EOS_MCP_* environment.
func ConfigFromEnv() Config {
	return Config{
		ReadOnly: parseBool(os.Getenv(EnvReadOnly)),
		Enabled:  splitList(os.Getenv(EnvEnabledTools)),
		Disabled: splitList(os.Getenv(EnvDisabledTools)),
	}
}

func parseBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes":
		return true
	}
	return false
}

func splitList(v string) []string {
	var out []string
	for p := range strings.SplitSeq(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ClassOf returns the class of the named tool.
func ClassOf(name string) (Class, bool) {
	c, ok := classes[name]
	return c, ok
}

// Annotation returns the MCP annotation for a class.
func Annotation(name string, c Class) mcp.ToolAnnotation {
	return mcp.ToolAnnotation{
		ReadOnlyHint:    mcp.ToBoolPtr(c == ReadOnly),
		DestructiveHint: mcp.ToBoolPtr(c == Destructive),
		IdempotentHint:  mcp.ToBoolPtr(c == ReadOnly || idempotent[name]),
	}
}

func matches(patterns []string, name string) (bool, error) {
	for _, p := range patterns {
		ok, err := path.Match(p, name)
		if err != nil {
			return false, fmt.Errorf("invalid tool pattern %q: %w", p, err)
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// excluded reports whether cfg removes the named tool.
func excluded(name string, c Class, cfg Config) (bool, error) {
	if cfg.ReadOnly && c != ReadOnly && !localAuthTools[name] {
		return true, nil
	}
	if len(cfg.Enabled) > 0 {
		ok, err := matches(cfg.Enabled, name)
		if err != nil || !ok {
			return !ok, err
		}
	}
	return matches(cfg.Disabled, name)
}

// Apply annotates every tool registered on s, then removes the tools cfg
// excludes. It fails, without changing s, when a registered tool has no
// classification or a pattern is malformed.
func Apply(s *server.MCPServer, cfg Config) error {
	tools := s.ListTools()
	var unknown []string
	for name := range tools {
		if _, ok := classes[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return fmt.Errorf("toolpolicy: unclassified tools: %s", strings.Join(unknown, ", "))
	}

	var remove []string
	for name, st := range tools {
		c := classes[name]
		drop, err := excluded(name, c, cfg)
		if err != nil {
			return err
		}
		if drop {
			remove = append(remove, name)
			continue
		}
		st.Tool.Annotations = Annotation(name, c)
	}

	// SetTools replaces the set, so write back the annotated copies.
	kept := make([]server.ServerTool, 0, len(tools)-len(remove))
	dropped := make(map[string]bool, len(remove))
	for _, n := range remove {
		dropped[n] = true
	}
	for name, st := range tools {
		if !dropped[name] {
			kept = append(kept, *st)
		}
	}
	s.SetTools(kept...)
	if len(remove) > 0 {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: %d tools removed by %s/%s/%s (%d remaining)\n",
			len(remove), EnvReadOnly, EnvEnabledTools, EnvDisabledTools, len(kept))
	}
	return nil
}

// Names returns the names of all classified tools, sorted.
func Names() []string {
	out := make([]string, 0, len(classes))
	for n := range classes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

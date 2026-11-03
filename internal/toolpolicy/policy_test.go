package toolpolicy_test

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/eoscloud-mcp/internal/authtools"
	"go.eoscloud.io/eoscloud-mcp/internal/toolpolicy"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools"
)

func newServer() *server.MCPServer {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	tools.RegisterAll(s, nil)
	authtools.Register(s)
	return s
}

func TestEveryToolClassified(t *testing.T) {
	s := newServer()
	require.NoError(t, toolpolicy.Apply(s, toolpolicy.Config{}))
	for name := range s.ListTools() {
		_, ok := toolpolicy.ClassOf(name)
		assert.True(t, ok, name)
	}
}

func TestUnclassifiedToolFails(t *testing.T) {
	s := newServer()
	s.AddTool(mcp.NewTool("eos_new_unclassified"), nil)
	err := toolpolicy.Apply(s, toolpolicy.Config{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "eos_new_unclassified")
}

func TestNoStaleClassification(t *testing.T) {
	s := newServer()
	for _, name := range toolpolicy.Names() {
		assert.Contains(t, s.ListTools(), name, "classified but not registered")
	}
}

func TestAnnotations(t *testing.T) {
	s := newServer()
	require.NoError(t, toolpolicy.Apply(s, toolpolicy.Config{}))
	list := s.ListTools()

	a := list["eos_compute_vm_list"].Tool.Annotations
	assert.True(t, *a.ReadOnlyHint)
	assert.False(t, *a.DestructiveHint)
	assert.True(t, *a.IdempotentHint)

	a = list["eos_compute_vm_delete"].Tool.Annotations
	assert.False(t, *a.ReadOnlyHint)
	assert.True(t, *a.DestructiveHint)
	assert.True(t, *a.IdempotentHint)

	a = list["eos_compute_vm_create"].Tool.Annotations
	assert.False(t, *a.ReadOnlyHint)
	assert.False(t, *a.DestructiveHint)
	assert.False(t, *a.IdempotentHint)
}

func TestReadOnlyMode(t *testing.T) {
	s := newServer()
	require.NoError(t, toolpolicy.Apply(s, toolpolicy.Config{ReadOnly: true}))
	list := s.ListTools()
	assert.Contains(t, list, "eos_compute_vm_list")
	for _, n := range []string{"eos_login_start", "eos_login_complete", "eos_whoami", "eos_logout"} {
		assert.Contains(t, list, n)
	}
	for name := range list {
		c, _ := toolpolicy.ClassOf(name)
		if c != toolpolicy.ReadOnly {
			assert.Contains(t, []string{"eos_login_start", "eos_login_complete", "eos_logout"}, name)
		}
	}
	assert.NotContains(t, list, "eos_compute_vm_delete")
	assert.NotContains(t, list, "eos_compute_vm_create")
	assert.NotContains(t, list, "eos_compute_vm_exec")
}

func TestEnabledAndDisabledGlobs(t *testing.T) {
	s := newServer()
	require.NoError(t, toolpolicy.Apply(s, toolpolicy.Config{
		Enabled:  []string{"eos_compute_vm_*", "eos_whoami"},
		Disabled: []string{"eos_compute_vm_delete", "eos_compute_vm_snapshot_*"},
	}))
	list := s.ListTools()
	assert.Contains(t, list, "eos_whoami")
	assert.Contains(t, list, "eos_compute_vm_list")
	assert.NotContains(t, list, "eos_compute_vm_delete")
	assert.NotContains(t, list, "eos_compute_vm_snapshot_list")
	assert.NotContains(t, list, "eos_compute_network_list")
}

func TestBadPattern(t *testing.T) {
	s := newServer()
	assert.Error(t, toolpolicy.Apply(s, toolpolicy.Config{Enabled: []string{"["}}))
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv(toolpolicy.EnvReadOnly, "Yes")
	t.Setenv(toolpolicy.EnvEnabledTools, " a, b* ,")
	t.Setenv(toolpolicy.EnvDisabledTools, "c")
	cfg := toolpolicy.ConfigFromEnv()
	assert.True(t, cfg.ReadOnly)
	assert.Equal(t, []string{"a", "b*"}, cfg.Enabled)
	assert.Equal(t, []string{"c"}, cfg.Disabled)
}

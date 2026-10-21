package main

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
)

func TestRegisterToolsIncludesAuthTools(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	registerTools(s, nil)

	for _, name := range []string{
		"eos_login_start", "eos_login_complete", "eos_logout", "eos_whoami", "eos_compute_vm_list",
		"eos_compute_load_balancer_list", "eos_compute_peering_group_list",
	} {
		assert.Contains(t, s.ListTools(), name)
	}
}

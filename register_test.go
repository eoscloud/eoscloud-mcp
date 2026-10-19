package main

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	eosclient "go.eoscloud.io/eoscloud-mcp/internal/client"
)

func TestRegisterToolsIncludesAuthTools(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	registerTools(s, nil)

	for _, name := range []string{"eos_login_start", "eos_login_complete", "eos_logout", "eos_whoami", "eos_compute_vm_list"} {
		assert.Contains(t, s.ListTools(), name)
	}
}

func TestRegisterToolsHonoursFeatureFlags(t *testing.T) {
	eosclient.SetupFeatureFlags()
	viper.Set(eosclient.ViperKeyFeatureLoadBalancers, true)
	t.Cleanup(func() { viper.Set(eosclient.ViperKeyFeatureLoadBalancers, false) })

	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	registerTools(s, nil)

	assert.Contains(t, s.ListTools(), "eos_compute_load_balancer_list")
	assert.NotContains(t, s.ListTools(), "eos_compute_network_peering_list")
}

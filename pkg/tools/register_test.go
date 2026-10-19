package tools

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// expectedTools is the authoritative set of tool names that must be present
// after RegisterAll is called. Each entry is a representative from one of the
// register* functions. The test also checks that the total count does not fall
// below the number of tools present at the time this was written (82), acting
// as a canary for accidentally dropped registrations.
var expectedTools = []string{
	// block
	"eos_compute_block_list",
	// product
	"eos_compute_product_list",
	// vm image
	"eos_compute_vm_image_list",
	// network
	"eos_compute_network_list",
	// acl
	"eos_compute_acl_list",
	// acl rule
	"eos_compute_acl_rule_list",
	// public ip
	"eos_compute_public_ip_list",
	// port forward
	"eos_compute_port_forward_list",
	// vm
	"eos_compute_vm_list",
	// vm push (standalone tool)
	"eos_compute_vm_push",
	// volume
	"eos_compute_volume_list",
	// vm snapshot
	"eos_compute_vm_snapshot_list",
	// vm template
	"eos_compute_vm_template_list",
	// actions
	"eos_compute_actions_list",
	// compute stats
	"eos_compute_stats",
	"eos_compute_resource_stats",
	// object storage user
	"eos_object_storage_user_list",
	// object storage bucket
	"eos_object_storage_bucket_list",
	// object storage district
	"eos_object_storage_district_list",
}

// minToolCount is the total number of tools registered as of this writing.
// The test asserts >= this value so that adding new tools never fails, but
// silently removing tools does.
const minToolCount = 82

func TestRegisterAll(t *testing.T) {
	t.Run("Smoke", func(t *testing.T) {
		s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))

		// nil client is safe: register functions capture it in closures and never
		// dereference it at registration time.
		RegisterAll(s, nil)

		toolMap := s.ListTools()

		// Check that every expected tool is present.
		for _, name := range expectedTools {
			assert.Contains(t, toolMap, name, "expected tool %q to be registered", name)
		}

		// Check minimum total count.
		assert.GreaterOrEqual(t, len(toolMap), minToolCount,
			"total registered tools = %d, want >= %d (possible dropped registration)", len(toolMap), minToolCount)
	})
}

func TestRegisterAllExcludesAuthTools(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	RegisterAll(s, nil)

	for _, name := range []string{"eos_login_start", "eos_login_complete", "eos_logout", "eos_whoami"} {
		assert.NotContains(t, s.ListTools(), name, "auth tool %q must not be part of the exported package", name)
	}
}

func TestRegisterAllFeatureOptions(t *testing.T) {
	gated := []string{"eos_compute_load_balancer_list", "eos_compute_network_peering_list"}

	t.Run("GatedToolsAbsentWithoutOptions", func(t *testing.T) {
		s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
		RegisterAll(s, nil)
		for _, name := range gated {
			assert.NotContains(t, s.ListTools(), name)
		}
	})

	t.Run("OptionsEnableGatedTools", func(t *testing.T) {
		s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
		RegisterAll(s, nil, WithLoadBalancers(), WithNetworkPeerings())
		for _, name := range gated {
			assert.Contains(t, s.ListTools(), name)
		}
	})

	t.Run("GlobalOpenFeatureProviderIsIgnored", func(t *testing.T) {
		provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
			"load-balancers":   {Key: "load-balancers", State: memprovider.Enabled, DefaultVariant: "on", Variants: map[string]any{"on": true}},
			"network-peerings": {Key: "network-peerings", State: memprovider.Enabled, DefaultVariant: "on", Variants: map[string]any{"on": true}},
		})
		require.NoError(t, openfeature.SetProviderAndWait(provider))
		t.Cleanup(func() { _ = openfeature.SetProviderAndWait(openfeature.NoopProvider{}) })

		s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
		RegisterAll(s, nil)
		for _, name := range gated {
			assert.NotContains(t, s.ListTools(), name, "RegisterAll must not consult the global OpenFeature provider")
		}
	})
}

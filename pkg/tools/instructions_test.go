package tools

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestComputeListToolsDocumentFilterKeys keeps every compute list tool's
// filter parameter specific to its resource, so a model does not guess keys.
func TestComputeListToolsDocumentFilterKeys(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	RegisterAll(s, nil)
	tools := s.ListTools()

	for _, name := range []string{
		"eos_compute_vm_list", "eos_compute_vm_image_list", "eos_compute_block_list", "eos_compute_district_list",
		"eos_compute_vm_product_list", "eos_compute_volume_product_list", "eos_compute_public_ip_product_list",
		"eos_compute_load_balancer_product_list", "eos_compute_network_list", "eos_compute_acl_list",
		"eos_compute_acl_rule_list", "eos_compute_public_ip_list", "eos_compute_port_forward_list",
		"eos_compute_volume_list", "eos_compute_vm_snapshot_list", "eos_compute_vm_template_list",
		"eos_compute_vm_group_list", "eos_compute_peering_group_list", "eos_compute_load_balancer_list",
	} {
		tool, ok := tools[name]
		require.True(t, ok, name)
		filter, ok := tool.Tool.InputSchema.Properties["filter"].(map[string]any)
		require.True(t, ok, name)
		desc, _ := filter["description"].(string)
		assert.Contains(t, desc, "Keys for this resource:", name)
	}
}

// TestFilterDocsOmitInLookups guards the comma trap: filter pairs are split on
// commas, so a __in lookup cannot carry several values.
func TestFilterDocsOmitInLookups(t *testing.T) {
	for name, doc := range map[string]string{
		"vm": filtersVM, "volume": filtersVolume, "network": filtersNetwork, "acl_rule": filtersACLRule,
		"load_balancer": filtersLoadBalancer, "template": filtersTemplate, "block": filtersBlock,
	} {
		assert.NotContains(t, strings.ReplaceAll(doc, "block_ids__id__in", ""), "__in", name)
	}
}

func TestInstructionsCoverCrossCuttingRules(t *testing.T) {
	for _, want := range []string{"READY", "409", "422", "stopped", "UUID", "eos_compute_actions_list"} {
		assert.Contains(t, Instructions, want)
	}
}

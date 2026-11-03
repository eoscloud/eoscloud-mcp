// Package tools provides MCP tool registrations for the eos cloud API.
package tools

import (
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/auditlog"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/billing"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/organization"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/search"
)

// RegisterAll registers the eos cloud MCP tools on s. Every handler calls the
// eos cloud API through client, with the identity client was built with.
// RegisterAll reads no global configuration except the opt-in
// EOS_MCP_ALLOW_LOCAL_FILES environment variable, read once at registration by
// eos_compute_vm_push to enable its local_path input. opts are accepted for backwards
// compatibility and have no effect.
func RegisterAll(s *server.MCPServer, client sdk.Client, opts ...Option) {
	registerBlockTools(s, client)
	registerDistrictTools(s, client)
	registerProductTools(s, client)
	registerVMImageTools(s, client)
	registerNetworkTools(s, client)
	registerACLTools(s, client)
	registerACLRuleTools(s, client)
	registerPublicIPTools(s, client)
	registerPortForwardTools(s, client)
	registerVMTools(s, client)
	registerVMPushTool(s, client)
	registerVolumeTools(s, client)
	registerVMSnapshotTools(s, client)
	registerVMTemplateTools(s, client)
	registerActionsTools(s, client)
	registerComputeStatsTools(s, client)
	registerComputeResourceStatsTools(s, client)
	registerObjectStorageUserTools(s, client)
	registerObjectStorageBucketTools(s, client)
	registerObjectStorageDistrictTools(s, client)
	registerObjectStorageBucketProductTools(s, client)
	registerVMGroupTools(s, client)
	registerLoadBalancerTools(s, client)
	registerPeeringGroupTools(s, client)

	organization.RegisterOrganizationTools(s, client)
	organization.RegisterRealmTools(s, client)
	organization.RegisterMemberTools(s, client)
	organization.RegisterRoleTools(s, client)
	organization.RegisterInvitationTools(s, client)
	organization.RegisterClientCredentialTools(s, client)
	search.RegisterSearchTools(s, client)
	auditlog.RegisterAuditlogTools(s, client)
	billing.RegisterBillingAccountTools(s, client)
	billing.RegisterInvoiceTools(s, client)
	billing.RegisterInvoiceItemTools(s, client)
	billing.RegisterInvoicePositionTools(s, client)
	billing.RegisterCurrencyTools(s, client)
}

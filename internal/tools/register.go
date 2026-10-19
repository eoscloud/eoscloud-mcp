// Package tools provides MCP tool registrations for the eos cloud API.
package tools

import (
	"github.com/mark3labs/mcp-go/server"
	eosclient "go.eoscloud.io/eoscloud-mcp/internal/client"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/auditlog"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/billing"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/organization"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/search"
)

// RegisterAll registers all eos cloud MCP tools on the provided server.
func RegisterAll(s *server.MCPServer, client sdk.Client) {
	registerAuthTools(s, client)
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
	registerObjectStorageProductTools(s, client)
	registerVMGroupTools(s, client)
	if eosclient.FeatureEnabled(eosclient.FlagLoadBalancers) {
		registerLoadBalancerTools(s, client)
	}
	if eosclient.FeatureEnabled(eosclient.FlagNetworkPeerings) {
		registerNetworkPeeringTools(s, client)
	}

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

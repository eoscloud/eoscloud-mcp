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
// Load balancer and network peering tools are registered only when the
// matching option is passed. RegisterAll reads no global configuration.
func RegisterAll(s *server.MCPServer, client sdk.Client, opts ...Option) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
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
	if o.loadBalancers {
		registerLoadBalancerTools(s, client)
	}
	if o.networkPeerings {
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

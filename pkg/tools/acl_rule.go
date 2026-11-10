package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerACLRuleTools(s *server.MCPServer, client sdk.Client) {
	registerACLRuleList(s, client)
	registerACLRuleGet(s, client)
	registerACLRuleCreate(s, client)
	registerACLRulePatch(s, client)
	registerACLRuleDelete(s, client)
}

// registerACLRuleList registers the ACLRuleList tool.
func registerACLRuleList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_acl_rule_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all ACL rules in the current organization and realm."),
			}, withListOptionsFor(filtersACLRule)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.ACLRule().List(ctx, listValues)
			if err != nil {
				return errResult(err)
			}
			projected, err := projectFields(req, page)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(projected)
		},
	)
}

// registerACLRuleGet registers the ACLRuleGet tool.
func registerACLRuleGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_acl_rule_get",
			mcp.WithDescription("Get details of a specific ACL rule."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL rule.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			rule, err := client.ACLRule().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(rule)
		},
	)
}

// registerACLRuleCreate registers the ACLRuleCreate tool.
func registerACLRuleCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_acl_rule_create",
			mcp.WithDescription("Create a new ingress ACL rule. Protocol values: 'tcp', 'udp', 'icmp4', 'icmp6', 'any' (default). Action values: 'allow', 'drop'. "+
				"Ports only work with tcp and udp; icmp_type and icmp_code only with icmp4 and icmp6. Do not mix IPv4 and IPv6 literals. An identical rule in the same ACL is rejected. "+
				"The parent ACL must be READY (409 otherwise) and only one rule change runs at a time per ACL: wait for the ACL to be READY again before the next rule."),
			mcp.WithString("acl_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the parent ACL.")),
			mcp.WithString("name", mcp.Description("Optional name. "+descNameRule)),
			mcp.WithString("action", mcp.Required(), mcp.Description("Action: 'allow' or 'drop'.")),
			mcp.WithString("protocol", mcp.Description("Protocol: 'tcp', 'udp', 'icmp4', 'icmp6', or 'any'.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithArray("sources", mcp.Description(descACLEndpoints), mcp.WithStringItems()),
			mcp.WithArray("destinations", mcp.Description(descACLEndpoints), mcp.WithStringItems()),
			mcp.WithArray("source_ports", mcp.Description(descACLPorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description(descACLPorts), mcp.WithStringItems()),
			mcp.WithString("icmp_type", mcp.Description("ICMP type (for icmp4/icmp6 protocol).")),
			mcp.WithString("icmp_code", mcp.Description("ICMP code (for icmp4/icmp6 protocol).")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ruleReq := model.ACLRuleRequest{
				ACL:              mcp.ParseString(req, "acl_id", ""),
				Name:             mcp.ParseString(req, "name", ""),
				Action:           model.ActionEnum(mcp.ParseString(req, "action", "")),
				Protocol:         model.ACLRuleProtocolEnum(mcp.ParseString(req, "protocol", "")),
				Description:      mcp.ParseString(req, "description", ""),
				Sources:          parseACLSelectorsPtr(req, "sources"),
				Destinations:     parseACLSelectorsPtr(req, "destinations"),
				SourcePorts:      parseStringSlicePtr(req, "source_ports"),
				DestinationPorts: parseStringSlicePtr(req, "destination_ports"),
				ICMPType:         mcp.ParseString(req, "icmp_type", ""),
				ICMPCode:         mcp.ParseString(req, "icmp_code", ""),
			}
			if err := ruleReq.Validate(); err != nil {
				return errResult(err)
			}
			rule, err := client.ACLRule().Create(ctx, &ruleReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(rule)
		},
	)
}

// registerACLRulePatch registers the ACLRulePatch tool.
func registerACLRulePatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_acl_rule_patch",
			mcp.WithDescription("Update an ACL rule's fields (only provided fields are changed; the merged result is validated as a whole). The parent ACL must be READY (409 otherwise)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL rule.")),
			mcp.WithString("name", mcp.Description("Name. "+descNameRule)),
			mcp.WithString("action", mcp.Description("Action: 'allow' or 'drop'.")),
			mcp.WithString("protocol", mcp.Description("Protocol: 'tcp', 'udp', 'icmp4', 'icmp6', or 'any'.")),
			mcp.WithString("description", mcp.Description("Description.")),
			mcp.WithArray("sources", mcp.Description(descACLEndpoints), mcp.WithStringItems()),
			mcp.WithArray("destinations", mcp.Description(descACLEndpoints), mcp.WithStringItems()),
			mcp.WithArray("source_ports", mcp.Description(descACLPorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description(descACLPorts), mcp.WithStringItems()),
			mcp.WithString("icmp_type", mcp.Description("ICMP type (for icmp4/icmp6 protocol).")),
			mcp.WithString("icmp_code", mcp.Description("ICMP code (for icmp4/icmp6 protocol).")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			ruleReq := model.PatchedACLRuleRequest{
				Name:             mcp.ParseString(req, "name", ""),
				Action:           model.ActionEnum(mcp.ParseString(req, "action", "")),
				Protocol:         model.ACLRuleProtocolEnum(mcp.ParseString(req, "protocol", "")),
				Description:      mcp.ParseString(req, "description", ""),
				Sources:          parseACLSelectorsPtr(req, "sources"),
				Destinations:     parseACLSelectorsPtr(req, "destinations"),
				SourcePorts:      parseStringSlicePtr(req, "source_ports"),
				DestinationPorts: parseStringSlicePtr(req, "destination_ports"),
				ICMPType:         mcp.ParseString(req, "icmp_type", ""),
				ICMPCode:         mcp.ParseString(req, "icmp_code", ""),
			}
			if err := ruleReq.Validate(); err != nil {
				return errResult(err)
			}
			rule, err := client.ACLRule().UpdatePartial(ctx, id, &ruleReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(rule)
		},
	)
}

// registerACLRuleDelete registers the ACLRuleDelete tool.
func registerACLRuleDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_acl_rule_delete",
			mcp.WithDescription("Delete an ACL rule. The parent ACL must be READY (409 otherwise)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL rule to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.ACLRule().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("ACL rule deleted successfully."), nil
		},
	)
}

const (
	descACLPorts     = "Port list: each a single port or a 'start-end' range within 1-65535, e.g. [\"80\", \"8000-8010\"]. Only for protocol tcp or udp."
	descACLEndpoints = "List of IP address, CIDR or 'start-end' IP range, '@<vm-id>' for a VM, or '+<group-id>' for a VM group. VMs and groups must exist in the realm."
)

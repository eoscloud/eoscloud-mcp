package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

const supportedActionResources = "vm, network, volume, acl, acl_rule, public_ip, port_forward, vm_snapshot, vm_template"

func registerActionsTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_actions_list",
			mcp.WithDescription("List the server-side actions available right now for a specific compute resource instance, and why an unavailable one is not. Use it before a change when unsure whether the resource is in the right state. "+
				"Supported resource types: "+supportedActionResources+"."),
			mcp.WithString("resource", mcp.Required(), mcp.Description(
				"Resource type. One of: "+supportedActionResources+".",
			)),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the resource instance.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			resource := mcp.ParseString(req, "resource", "")
			id := mcp.ParseString(req, "id", "")

			var fetcher sdk.ActionsFetcher
			switch resource {
			case "vm":
				fetcher = client.VM()
			case "network":
				fetcher = client.Network()
			case "volume":
				fetcher = client.Volume()
			case "acl":
				fetcher = client.ACL()
			case "acl_rule":
				fetcher = client.ACLRule()
			case "public_ip":
				fetcher = client.PublicIP()
			case "port_forward":
				fetcher = client.PortForward()
			case "vm_snapshot":
				fetcher = client.VMSnapshot()
			case "vm_template":
				fetcher = client.VMTemplate()
			default:
				return mcp.NewToolResultErrorf("unsupported resource type %q; supported types are: %s", resource, supportedActionResources), nil
			}

			result, err := fetcher.Actions(ctx, id)
			if err != nil {
				return errResult(err)
			}
			if result == nil {
				return mcp.NewToolResultText(fmt.Sprintf("No actions available for %s %s.", resource, id)), nil
			}
			return jsonResult(result)
		},
	)
}

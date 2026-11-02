package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

const supportedStatsResources = "vm, network, volume, acl, acl_rule, public_ip, port_forward, vm_snapshot, vm_template"

func registerComputeResourceStatsTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_resource_stats",
			mcp.WithDescription("Get usage statistics for a specific compute resource instance. "+
				"Supported resource types: "+supportedStatsResources+"."),
			mcp.WithString("resource", mcp.Required(), mcp.Description(
				"Resource type. One of: "+supportedStatsResources+".",
			)),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the resource instance.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			resource := mcp.ParseString(req, "resource", "")
			id := mcp.ParseString(req, "id", "")

			var fetcher sdk.StatsFetcher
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
				return mcp.NewToolResultErrorf("unsupported resource type %q; supported types are: %s", resource, supportedStatsResources), nil
			}

			result, err := fetcher.Stats(ctx, &id)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(result)
		},
	)
}

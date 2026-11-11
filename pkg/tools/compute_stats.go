package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

func registerComputeStatsTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_stats",
			mcp.WithDescription("Get compute realm statistics: counts per status for VMs (also started/stopped), networks, ACLs, ACL rules, public IPs, volumes, snapshots, templates and port forwards. Cheaper than listing when you only need a number. VM groups, peering groups and load balancers are not included."),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			stats, err := client.ComputeRealmStats(ctx)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(stats)
		},
	)
}

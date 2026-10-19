package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk"
)

func registerComputeStatsTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_stats",
			mcp.WithDescription("Get compute realm statistics (VM, volume, network counts, etc.)."),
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

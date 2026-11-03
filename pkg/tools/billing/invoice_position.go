package billing

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
)

// RegisterInvoicePositionTools registers the invoice-position MCP tools.
func RegisterInvoicePositionTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invoice_position_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List aggregated invoice positions (per product). Supported filter keys: " +
					"invoice_id, product_id, period__gte, period__lte."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.InvoicePosition().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

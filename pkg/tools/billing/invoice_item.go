package billing

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
)

// RegisterInvoiceItemTools registers the invoice-item MCP tools.
func RegisterInvoiceItemTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invoice_item_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List invoice items. Supported filter keys: invoice_id, realm_id, resource_id, product_id."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.InvoiceItem().List(ctx, listValues)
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

package billing

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
)

// RegisterInvoiceTools registers the invoice MCP tools.
func RegisterInvoiceTools(s *server.MCPServer, client sdk.Client) {
	registerInvoiceList(s, client)
	registerInvoiceGet(s, client)
}

func registerInvoiceList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invoice_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List invoices."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Invoice().List(ctx, listValues)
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

func registerInvoiceGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invoice_get",
			mcp.WithDescription("Get details of a specific invoice."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the invoice.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			invoice, err := client.Invoice().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(invoice)
		},
	)
}

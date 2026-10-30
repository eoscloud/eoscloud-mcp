package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

func registerObjectStorageProductTools(s *server.MCPServer, client sdk.Client) {
	// List products
	s.AddTool(
		mcp.NewTool("eos_object_storage_product_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all available object storage products (storage tiers / pricing models)."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page, err := client.OSProduct().List(ctx, parseListValues(req))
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

	// Get product by id
	s.AddTool(
		mcp.NewTool("eos_object_storage_product_get",
			mcp.WithDescription("Get details of a specific object storage product (storage tier / pricing model) by id."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage product.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			product, err := client.OSProduct().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(product)
		},
	)
}

package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

func registerObjectStorageBucketProductTools(s *server.MCPServer, client sdk.Client) {
	// List bucket products
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_product_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all available object storage bucket products (storage tiers / pricing models). Each reports min_quota_bytes, max_quota_bytes and default_quota_bytes (in bytes), the quota range a bucket on that product may have."),
			}, withListOptionsFor(filtersBucketProduct)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.OSBucketProduct().List(ctx, listValues)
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

	// Get bucket product by id
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_product_get",
			mcp.WithDescription("Get details of a specific object storage bucket product (storage tier / pricing model) by id, including its quota limits: min_quota_bytes, max_quota_bytes and default_quota_bytes (in bytes)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage bucket product.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			product, err := client.OSBucketProduct().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(product)
		},
	)
}

package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// productClient is the List/Get shape shared by all typed compute product clients.
type productClient[T any] interface {
	List(ctx context.Context, filter url.Values) (*api.Page[T], error)
	Get(ctx context.Context, id string, filter url.Values) (*T, error)
}

func registerProductTools(s *server.MCPServer, client sdk.Client) {
	registerProductKindTools(s, "vm", "VM", " (instance types / VM sizes)",
		func() productClient[model.VMProduct] { return client.VMProduct() })
	registerProductKindTools(s, "volume", "volume", " (storage types / IOPS limits)",
		func() productClient[model.VolumeProduct] { return client.VolumeProduct() })
	registerProductKindTools(s, "public_ip", "public IP", " (IP families)",
		func() productClient[model.PublicIPProduct] { return client.PublicIPProduct() })
	registerProductKindTools(s, "load_balancer", "load balancer", "",
		func() productClient[model.LoadBalancerProduct] { return client.LoadBalancerProduct() })
}

// registerProductKindTools registers the list and get tools for one compute product kind.
func registerProductKindTools[T any](s *server.MCPServer, kind, label, hint string, get func() productClient[T]) {
	// List products
	s.AddTool(
		mcp.NewTool("eos_compute_"+kind+"_product_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all available compute " + label + " products" + hint + "."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page, err := get().List(ctx, parseListValues(req))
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
		mcp.NewTool("eos_compute_"+kind+"_product_get",
			mcp.WithDescription("Get details of a specific compute "+label+" product by id."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the "+label+" product.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			product, err := get().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(product)
		},
	)
}

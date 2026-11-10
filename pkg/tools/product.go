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

// productClient is the list/get surface shared by all compute *-products clients.
type productClient[T any] interface {
	List(ctx context.Context, filter url.Values) (*api.Page[T], error)
	Get(ctx context.Context, id string, filter url.Values) (*T, error)
}

func registerProductTools(s *server.MCPServer, client sdk.Client) {
	registerComputeProductTools(s, "vm", "VM product (instance type / VM size; each has a category: tiny, standard, cpu-optimized or memory-optimized)", filtersVMProduct,
		func() productClient[model.VMProduct] { return client.VMProduct() })
	registerComputeProductTools(s, "volume", "volume product (storage type / IOPS tier)", filtersProduct,
		func() productClient[model.VolumeProduct] { return client.VolumeProduct() })
	registerComputeProductTools(s, "public_ip", "public IP product", filtersProduct,
		func() productClient[model.PublicIPProduct] { return client.PublicIPProduct() })
	registerComputeProductTools(s, "load_balancer", "load balancer product", filtersProduct,
		func() productClient[model.LoadBalancerProduct] { return client.LoadBalancerProduct() })
}

// registerComputeProductTools registers eos_compute_<kind>_product_list and
// eos_compute_<kind>_product_get. products is resolved lazily so registration
// never dereferences client.
func registerComputeProductTools[T any](s *server.MCPServer, kind, noun, filters string, products func() productClient[T]) {
	s.AddTool(
		mcp.NewTool("eos_compute_"+kind+"_product_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all available compute products of kind: " + noun + "."),
			}, withListOptionsFor(filters)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := products().List(ctx, listValues)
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

	s.AddTool(
		mcp.NewTool("eos_compute_"+kind+"_product_get",
			mcp.WithDescription("Get details of a specific compute "+noun+" by id."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the "+noun+".")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			product, err := products().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(product)
		},
	)
}

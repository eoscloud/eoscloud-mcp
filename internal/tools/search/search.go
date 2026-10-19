// Package search provides MCP tool registrations for the eos cloud global
// search service.
package search

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/search"
)

// RegisterSearchTools registers the search MCP tools.
func RegisterSearchTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_search",
			mcp.WithDescription("Search across eos cloud resources (compute, object storage, organization, ...)."),
			mcp.WithString("q", mcp.Required(), mcp.Description("Free-text search query.")),
			mcp.WithString("filter", mcp.Description(
				"Attribute filter combining AND/OR, e.g. "+
					"\"(service=compute AND realm_id=my-realm-id) OR kind=realm\". "+
					"Filterable attributes are: realm_id, service, kind, uuid.",
			)),
			mcp.WithArray("result_fields", mcp.Description("Fields to include in the returned documents."), mcp.WithStringItems()),
			mcp.WithNumber("page", mcp.Description("1-based page number (default: server default).")),
			mcp.WithNumber("page_size", mcp.Description("Number of hits per page (default: server default).")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page, err := toolutil.ParseUint(req, "page")
			if err != nil {
				return toolutil.ErrResult(err)
			}
			size, err := toolutil.ParseUint(req, "page_size")
			if err != nil {
				return toolutil.ErrResult(err)
			}
			query := search.Query{
				Q:      mcp.ParseString(req, "q", ""),
				Filter: mcp.ParseString(req, "filter", ""),
				Fields: toolutil.ParseStringSlice(req, "result_fields"),
				Page:   page,
				Size:   size,
			}
			result, err := client.Search().Search(ctx, &query)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(result)
		},
	)
}

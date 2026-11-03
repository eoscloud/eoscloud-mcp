package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

func registerObjectStorageDistrictTools(s *server.MCPServer, client sdk.Client) {
	// List districts
	s.AddTool(
		mcp.NewTool("eos_object_storage_district_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all available object storage districts (availability zones)."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.OSDistrict().List(ctx, listValues)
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
}

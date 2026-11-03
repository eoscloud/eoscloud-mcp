// Package organization provides MCP tool registrations for the eos cloud
// organization service (organizations and realms).
package organization

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
)

// RegisterOrganizationTools registers the organization resource MCP tools.
func RegisterOrganizationTools(s *server.MCPServer, client sdk.Client) {
	registerOrganizationList(s, client)
	registerOrganizationGet(s, client)
	registerOrganizationCreate(s, client)
	registerOrganizationPatch(s, client)
	registerOrganizationDelete(s, client)
	registerOrganizationUndelete(s, client)
	registerOrganizationRestore(s, client)
	registerOrganizationStats(s, client)
}

func registerOrganizationList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all organizations."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Organization().List(ctx, listValues)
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

func registerOrganizationGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_get",
			mcp.WithDescription("Get details of a specific organization."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			org, err := client.Organization().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(org)
		},
	)
}

func registerOrganizationCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_create",
			mcp.WithDescription("Create a new organization."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the organization.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			orgReq := model.OrganizationRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			org, err := client.Organization().Create(ctx, &orgReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(org)
		},
	)
}

func registerOrganizationPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_patch",
			mcp.WithDescription("Partially update an organization (only provided fields are changed)."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization.")),
			mcp.WithString("name", mcp.Description("New name.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedOrganizationRequest{}
			if name := mcp.ParseString(req, "name", ""); name != "" {
				patchReq.Name = &name
			}
			org, err := client.Organization().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(org)
		},
	)
}

func registerOrganizationDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_delete",
			mcp.WithDescription("Delete an organization."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Organization().Delete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Organization deleted successfully."), nil
		},
	)
}

func registerOrganizationUndelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_undelete",
			mcp.WithDescription("Undelete a previously deleted organization."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization to undelete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Organization().Undelete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Organization undeleted successfully."), nil
		},
	)
}

func registerOrganizationRestore(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_restore",
			mcp.WithDescription("Restore an organization pending deletion."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization to restore.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Organization().Restore(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Organization restored successfully."), nil
		},
	)
}

func registerOrganizationStats(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_organization_stats",
			mcp.WithDescription("Get statistics for an organization (e.g. members_count, realms_count)."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the organization.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			stats, err := client.Organization().Stats(ctx, id)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(stats)
		},
	)
}

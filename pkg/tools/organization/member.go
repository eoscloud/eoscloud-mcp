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

// RegisterMemberTools registers the member MCP tools.
func RegisterMemberTools(s *server.MCPServer, client sdk.Client) {
	registerMemberList(s, client)
	registerMemberGet(s, client)
	registerMemberCreate(s, client)
	registerMemberPatch(s, client)
	registerMemberDelete(s, client)
}

func registerMemberList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_member_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List organization/realm members. Useful to look up a member's identity_id " +
					"(e.g. via filter=\"email=user@example.com\") before creating or patching a membership."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Member().List(ctx, listValues)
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

func registerMemberGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_member_get",
			mcp.WithDescription("Get details of a specific member."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the member.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			member, err := client.Member().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(member)
		},
	)
}

func registerMemberCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_member_create",
			mcp.WithDescription("Add an existing identity as a member of a realm with the given roles. "+
				"Use eos_member_list (filter=\"email=...\") or eos_auditlog_identity_list to find the identity_id first."),
			mcp.WithString("realm_id", mcp.Required(), mcp.Description("ID of the realm to add the member to.")),
			mcp.WithString("identity_id", mcp.Required(), mcp.Description("ID of the identity to add.")),
			mcp.WithArray("roles", mcp.Required(), mcp.Description("Roles to assign (e.g. [\"admin\"])."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			memberReq := model.MemberRequest{
				RealmID:    mcp.ParseString(req, "realm_id", ""),
				IdentityID: mcp.ParseString(req, "identity_id", ""),
				Roles:      toolutil.ParseStringSlice(req, "roles"),
			}
			member, err := client.Member().Create(ctx, &memberReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(member)
		},
	)
}

func registerMemberPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_member_patch",
			mcp.WithDescription("Replace a member's assigned roles."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the member.")),
			mcp.WithArray("roles", mcp.Required(), mcp.Description("New set of roles (empty array clears all roles)."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			roles := toolutil.ParseStringSlice(req, "roles")
			if roles == nil {
				roles = []string{}
			}
			patchReq := model.PatchedMemberRequest{Roles: &roles}
			member, err := client.Member().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(member)
		},
	)
}

func registerMemberDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_member_delete",
			mcp.WithDescription("Remove a member."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the member to remove.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Member().Delete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Member removed successfully."), nil
		},
	)
}

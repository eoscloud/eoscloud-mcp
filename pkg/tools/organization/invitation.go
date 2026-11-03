package organization

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
)

// RegisterInvitationTools registers the invitation MCP tools.
func RegisterInvitationTools(s *server.MCPServer, client sdk.Client) {
	registerInvitationList(s, client)
	registerInvitationCreate(s, client)
	registerInvitationDelete(s, client)
}

func registerInvitationList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invitation_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List pending/sent organization invitations."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Invitation().List(ctx, listValues)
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

func registerInvitationCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invitation_create",
			mcp.WithDescription("Invite a user to an organization by email, optionally with initial roles."),
			mcp.WithString("email", mcp.Required(), mcp.Description("Email address to invite.")),
			mcp.WithString("organization_id", mcp.Required(), mcp.Description("ID of the organization to invite the user to.")),
			mcp.WithArray("roles", mcp.Description("Initial roles to grant on acceptance."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			invReq := model.InvitationRequest{
				Email:          mcp.ParseString(req, "email", ""),
				OrganizationID: mcp.ParseString(req, "organization_id", ""),
				Roles:          toolutil.ParseStringSlice(req, "roles"),
			}
			inv, err := client.Invitation().Create(ctx, &invReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(inv)
		},
	)
}

func registerInvitationDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_invitation_delete",
			mcp.WithDescription("Revoke/delete a pending invitation."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the invitation to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Invitation().Delete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Invitation deleted successfully."), nil
		},
	)
}

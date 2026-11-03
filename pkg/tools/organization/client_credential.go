package organization

import (
	"context"
	"net/url"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
)

// RegisterClientCredentialTools registers the client-credential MCP tools.
func RegisterClientCredentialTools(s *server.MCPServer, client sdk.Client) {
	registerClientCredentialList(s, client)
	registerClientCredentialGet(s, client)
	registerClientCredentialCreate(s, client)
	registerClientCredentialPatch(s, client)
	registerClientCredentialDelete(s, client)
}

func registerClientCredentialList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_client_credential_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List OAuth2 client-credential grants for an organization or realm."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.ClientCredential().List(ctx, listValues)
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

func registerClientCredentialGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_client_credential_get",
			mcp.WithDescription("Get details of a specific client-credential grant."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the client-credential grant.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			cred, err := client.ClientCredential().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(cred)
		},
	)
}

func registerClientCredentialCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_client_credential_create",
			mcp.WithDescription("Create a new OAuth2 client-credential grant for an organization or realm. "+
				"The response includes the secret exactly once — save it, it cannot be retrieved again."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the client-credential grant.")),
			mcp.WithString("assignment_id", mcp.Required(), mcp.Description("ID of the organization or realm to assign the credential to.")),
			mcp.WithString("assignment_type", mcp.Required(), mcp.Description("Either \"organization\" or \"realm\".")),
			mcp.WithArray("roles", mcp.Description("Roles to grant."), mcp.WithStringItems()),
			mcp.WithString("expires_at", mcp.Required(), mcp.Description("Expiry timestamp, RFC3339 (e.g. \"2027-01-01T00:00:00Z\").")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			expiresAt, err := time.Parse(time.RFC3339, mcp.ParseString(req, "expires_at", ""))
			if err != nil {
				return toolutil.ErrResult(err)
			}
			credReq := model.ClientCredentialRequest{
				Name:           mcp.ParseString(req, "name", ""),
				AssignmentID:   mcp.ParseString(req, "assignment_id", ""),
				AssignmentType: mcp.ParseString(req, "assignment_type", ""),
				Roles:          toolutil.ParseStringSlice(req, "roles"),
				ExpiresAt:      expiresAt,
			}
			cred, err := client.ClientCredential().Create(ctx, &credReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(cred)
		},
	)
}

func registerClientCredentialPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_client_credential_patch",
			mcp.WithDescription("Partially update a client-credential grant (only provided fields are changed)."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the client-credential grant.")),
			mcp.WithString("name", mcp.Description("New name.")),
			mcp.WithArray("roles", mcp.Description("New set of roles. Omit to leave roles unchanged; "+
				"pass an empty array to clear all roles."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			var patchReq model.PatchedClientCredentialRequest
			if _, ok := req.GetArguments()["roles"]; ok {
				roles := toolutil.ParseStringSlice(req, "roles")
				if roles == nil {
					roles = []string{}
				}
				patchReq.Roles = &roles
			}
			if name := mcp.ParseString(req, "name", ""); name != "" {
				patchReq.Name = &name
			}
			cred, err := client.ClientCredential().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(cred)
		},
	)
}

func registerClientCredentialDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_client_credential_delete",
			mcp.WithDescription("Delete a client-credential grant."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the client-credential grant to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.ClientCredential().Delete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Client credential deleted successfully."), nil
		},
	)
}

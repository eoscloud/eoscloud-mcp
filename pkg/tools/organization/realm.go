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

// RegisterRealmTools registers the realm resource MCP tools.
func RegisterRealmTools(s *server.MCPServer, client sdk.Client) {
	registerRealmList(s, client)
	registerRealmGet(s, client)
	registerRealmCreate(s, client)
	registerRealmPatch(s, client)
	registerRealmDelete(s, client)
	registerRealmSuspend(s, client)
	registerRealmRestore(s, client)
	registerRealmCancelRestore(s, client)
	registerRealmStats(s, client)
}

func registerRealmList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all realms."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Realm().List(ctx, listValues)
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

func registerRealmGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_get",
			mcp.WithDescription("Get details of a specific realm."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			realm, err := client.Realm().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(realm)
		},
	)
}

func registerRealmCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_create",
			mcp.WithDescription("Create a new realm."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the realm.")),
			mcp.WithString("organization_id", mcp.Required(), mcp.Description("ID of the owning organization.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			realmReq := model.RealmRequest{
				Name:           mcp.ParseString(req, "name", ""),
				OrganizationID: mcp.ParseString(req, "organization_id", ""),
			}
			realm, err := client.Realm().Create(ctx, &realmReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(realm)
		},
	)
}

func registerRealmPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_patch",
			mcp.WithDescription("Partially update a realm (only provided fields are changed)."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm.")),
			mcp.WithString("name", mcp.Description("New name.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedRealmRequest{}
			if name := mcp.ParseString(req, "name", ""); name != "" {
				patchReq.Name = &name
			}
			realm, err := client.Realm().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(realm)
		},
	)
}

func registerRealmDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_delete",
			mcp.WithDescription("Delete a realm."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Realm().Delete(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Realm deleted successfully."), nil
		},
	)
}

func registerRealmSuspend(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_suspend",
			mcp.WithDescription("Suspend a realm."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm to suspend.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Realm().Suspend(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Realm suspended successfully."), nil
		},
	)
}

func registerRealmRestore(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_restore",
			mcp.WithDescription("Restore a realm pending deletion or suspension."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm to restore.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Realm().Restore(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Realm restored successfully."), nil
		},
	)
}

func registerRealmCancelRestore(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_cancel_restore",
			mcp.WithDescription("Cancel a pending realm restore."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Realm().CancelRestore(ctx, id); err != nil {
				return toolutil.ErrResult(err)
			}
			return mcp.NewToolResultText("Realm restore cancelled successfully."), nil
		},
	)
}

func registerRealmStats(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_realm_stats",
			mcp.WithDescription("Get statistics for a realm (e.g. members_count, client_credentials_count)."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the realm.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			stats, err := client.Realm().Stats(ctx, id)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(stats)
		},
	)
}

package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
)

func registerObjectStorageUserTools(s *server.MCPServer, client sdk.Client) {
	registerObjectStorageUserReadTools(s, client)
	registerObjectStorageUserWriteTools(s, client)
	registerObjectStorageUserActionTools(s, client)
}

func registerObjectStorageUserReadTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_user_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all object storage users in the current organization and realm."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.OSUser().List(ctx, listValues)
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
		mcp.NewTool("eos_object_storage_user_get",
			mcp.WithDescription("Get details of a specific object storage user."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage user.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			user, err := client.OSUser().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(user)
		},
	)
}

func registerObjectStorageUserWriteTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_user_create",
			mcp.WithDescription("Create a new object storage user."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the object storage user.")),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage district (availability zone). Use eos_object_storage_district_list to discover available districts.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			userReq := osmodel.UserRequest{
				Name:       mcp.ParseString(req, "name", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
			}
			if desc := mcp.ParseString(req, "description", ""); desc != "" {
				userReq.Description = &desc
			}
			user, err := client.OSUser().Create(ctx, &userReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(user)
		},
	)

	s.AddTool(
		mcp.NewTool("eos_object_storage_user_patch",
			mcp.WithDescription("Partially update an object storage user's description."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage user.")),
			mcp.WithString("description", mcp.Required(), mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			desc := mcp.ParseString(req, "description", "")
			patchReq := osmodel.PatchedUserRequest{
				Description: &desc,
			}
			user, err := client.OSUser().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(user)
		},
	)

	s.AddTool(
		mcp.NewTool("eos_object_storage_user_delete",
			mcp.WithDescription("Delete an object storage user."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage user to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.OSUser().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Object storage user deleted successfully."), nil
		},
	)
}

func registerObjectStorageUserActionTools(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_user_reset",
			mcp.WithDescription("Reset (rotate) an object storage user's access and secret keys. The previous credentials are invalidated immediately; any S3 client still using them will start failing. The response contains the newly issued keys."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage user whose credentials should be reset.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			user, err := client.OSUser().Reset(ctx, &id)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(user)
		},
	)
}

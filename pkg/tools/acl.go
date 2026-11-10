package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerACLTools(s *server.MCPServer, client sdk.Client) {
	// List ACLs
	s.AddTool(
		mcp.NewTool("eos_compute_acl_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all access control lists (ACLs) in the current organization and realm."),
			}, withListOptionsFor(filtersACL)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.ACL().List(ctx, listValues)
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

	// Get ACL
	s.AddTool(
		mcp.NewTool("eos_compute_acl_get",
			mcp.WithDescription("Get details of a specific ACL."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			acl, err := client.ACL().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(acl)
		},
	)

	// Create ACL
	s.AddTool(
		mcp.NewTool("eos_compute_acl_create",
			mcp.WithDescription("Create a new ACL, a named container of firewall rules, in a block. The name is unique in the realm and cannot be changed later. A new ACL has no ingress rules and does nothing until you add rules (eos_compute_acl_rule_create) and attach it to a network (acl_ids in eos_compute_network_update)."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the ACL. "+descNameRule)),
			mcp.WithString("block_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Block (availability zone) ID.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			aclReq := model.ACLRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Block:       mcp.ParseString(req, "block_id", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			acl, err := client.ACL().Create(ctx, &aclReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(acl)
		},
	)

	// Patch ACL (partial update)
	s.AddTool(
		mcp.NewTool("eos_compute_acl_patch",
			mcp.WithDescription("Update an ACL's description. The name and block cannot be changed."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL.")),
			mcp.WithString("description", mcp.Required(), mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			// ACL only supports updating the description via patch
			updateReq := model.ACLRequest{
				Description: mcp.ParseString(req, "description", ""),
			}
			acl, err := client.ACL().UpdatePartial(ctx, id, &updateReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(acl)
		},
	)

	// Delete ACL
	s.AddTool(
		mcp.NewTool("eos_compute_acl_delete",
			mcp.WithDescription("Delete an ACL together with all its rules. It fails with 422 while a network uses it: detach it with eos_compute_network_update first."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the ACL to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.ACL().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("ACL deleted successfully."), nil
		},
	)
}

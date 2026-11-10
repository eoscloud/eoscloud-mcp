package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const descVMGroupID = "ID of the VM group."

// registerVMGroupTools registers the VM group tools; gated in RegisterAll.
func registerVMGroupTools(s *server.MCPServer, client sdk.Client) {
	registerVMGroupList(s, client)
	registerVMGroupGet(s, client)
	registerVMGroupCreate(s, client)
	registerVMGroupUpdate(s, client)
	registerVMGroupPatch(s, client)
	registerVMGroupDelete(s, client)
	registerVMGroupAddMember(s, client)
	registerVMGroupRemoveMember(s, client)
}

func registerVMGroupList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all VM groups in the current organization and realm."),
			}, withListOptionsFor(filtersVMGroup)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.VMGroups().List(ctx, listValues)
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

func registerVMGroupGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_get",
			mcp.WithDescription("Get details of a specific VM group."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMGroupID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			group, err := client.VMGroups().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_create",
			mcp.WithDescription("Create a new VM group in a district. A group is the target of load balancers and can be used as an ACL rule source or destination ('+<group-id>'). Fill it with eos_compute_vm_group_add_member: members cannot be changed through update. Max 100 members; a VM may be in several groups."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the VM group. "+descNameRule)),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the district (availability zone) the VM group belongs to.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			groupReq := model.VMGroupRequest{
				Name:       mcp.ParseString(req, "name", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				groupReq.Description = &description
			}
			group, err := client.VMGroups().Create(ctx, &groupReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_update",
			mcp.WithDescription("Update a VM group's name and description. Members and district cannot be changed here."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMGroupID)),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVMGroupRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				patchReq.Description = &description
			}
			group, err := client.VMGroups().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_patch",
			mcp.WithDescription("Partially update a VM group (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMGroupID)),
			mcp.WithString("name", mcp.Description("New name. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVMGroupRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				patchReq.Description = &description
			}
			group, err := client.VMGroups().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupAddMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_add_member",
			mcp.WithDescription("Add a VM to a VM group. Group and VM must be READY and in the same realm; a VM already in the group gives 422. While a load balancer targets the group, a VM that would put two members of one block on different networks is rejected (422)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMGroupID)),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the VM to add to the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.VMGroupMemberRequest{
				VM: mcp.ParseString(req, "vm_id", ""),
			}
			group, err := client.VMGroups().AddMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupRemoveMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_remove_member",
			mcp.WithDescription("Remove a VM from a VM group."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMGroupID)),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the VM to remove from the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.VMGroupMemberRequest{
				VM: mcp.ParseString(req, "vm_id", ""),
			}
			group, err := client.VMGroups().RemoveMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerVMGroupDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_group_delete",
			mcp.WithDescription("Delete a VM group. It fails with 422 while an ACL rule references it or a load balancer targets it."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the VM group to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.VMGroups().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("VM group deleted successfully."), nil
		},
	)
}

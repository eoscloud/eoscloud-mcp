package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const descPeeringGroupID = "ID of the peering group."

func registerPeeringGroupTools(s *server.MCPServer, client sdk.Client) {
	registerPeeringGroupList(s, client)
	registerPeeringGroupGet(s, client)
	registerPeeringGroupCreate(s, client)
	registerPeeringGroupUpdate(s, client)
	registerPeeringGroupPatch(s, client)
	registerPeeringGroupDelete(s, client)
	registerPeeringGroupAddMember(s, client)
	registerPeeringGroupRemoveMember(s, client)
}

func registerPeeringGroupList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all peering groups in the current organization and realm."),
			}, withListOptionsFor(filtersPeeringGroup)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.PeeringGroup().List(ctx, listValues)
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

func registerPeeringGroupGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_get",
			mcp.WithDescription("Get details of a specific peering group."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPeeringGroupID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			group, err := client.PeeringGroup().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_create",
			mcp.WithDescription("Create a new peering group in a district: its member networks (also in different blocks) can reach each other. A network is in at most one group and must be READY, on the same uplink as the other members of its block, and not used by a load balancer, a port forward or a VM with an attached public IP. Max 100 members."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the peering group. "+descNameRule)),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the district (availability zone) the peering group belongs to.")),
			mcp.WithArray("network_ids", mcp.Description("Optional IDs of the networks that are initially members of the group."), mcp.WithStringItems(mcp.Pattern(uuidPattern))),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			groupReq := model.PeeringGroupRequest{
				Name:       mcp.ParseString(req, "name", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
				NetworkIds: parseStringSlice(req, "network_ids"),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				groupReq.Description = &description
			}
			group, err := client.PeeringGroup().Create(ctx, &groupReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_update",
			mcp.WithDescription("Update a peering group's name and description. district_id and network_ids are read-only on update and are ignored: change membership with eos_compute_peering_group_add_member / eos_compute_peering_group_remove_member."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPeeringGroupID)),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the district (availability zone) the peering group belongs to.")),
			mcp.WithArray("network_ids", mcp.Description("IDs of the networks that are members of the group."), mcp.WithStringItems(mcp.Pattern(uuidPattern))),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			putReq := model.PeeringGroupRequest{
				Name:       mcp.ParseString(req, "name", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
				NetworkIds: parseStringSlice(req, "network_ids"),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				putReq.Description = &description
			}
			group, err := client.PeeringGroup().Update(ctx, id, &putReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_patch",
			mcp.WithDescription("Partially update a peering group (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPeeringGroupID)),
			mcp.WithString("name", mcp.Description("New name. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedPeeringGroupRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				patchReq.Description = &description
			}
			group, err := client.PeeringGroup().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupAddMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_add_member",
			mcp.WithDescription("Add a network to a peering group. Group and network must be READY, and the network must meet the membership rules (see create). Asynchronous: the group is UPDATING until peering is done."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPeeringGroupID)),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network to add to the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.PeeringGroupMemberRequest{
				Network: mcp.ParseString(req, "network_id", ""),
			}
			group, err := client.PeeringGroup().AddMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupRemoveMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_remove_member",
			mcp.WithDescription("Remove a network from a peering group. The network must be a member (422 otherwise) and not used by a load balancer, a port forward or a VM with an attached public IP."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPeeringGroupID)),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network to remove from the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.PeeringGroupMemberRequest{
				Network: mcp.ParseString(req, "network_id", ""),
			}
			group, err := client.PeeringGroup().RemoveMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerPeeringGroupDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_peering_group_delete",
			mcp.WithDescription("Delete a peering group. It must have no member networks (422 otherwise): remove them first."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the peering group to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.PeeringGroup().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Peering group deleted successfully."), nil
		},
	)
}

package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const descNetworkPeeringID = "ID of the network peering."

func registerNetworkPeeringTools(s *server.MCPServer, client sdk.Client) {
	registerNetworkPeeringList(s, client)
	registerNetworkPeeringGet(s, client)
	registerNetworkPeeringCreate(s, client)
	registerNetworkPeeringUpdate(s, client)
	registerNetworkPeeringPatch(s, client)
	registerNetworkPeeringDelete(s, client)
	registerNetworkPeeringAddMember(s, client)
	registerNetworkPeeringRemoveMember(s, client)
}

func registerNetworkPeeringList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all network peerings in the current organization and realm."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page, err := client.NetworkPeering().List(ctx, parseListValues(req))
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

func registerNetworkPeeringGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_get",
			mcp.WithDescription("Get details of a specific network peering."),
			mcp.WithString("id", mcp.Required(), mcp.Description(descNetworkPeeringID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			group, err := client.NetworkPeering().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_create",
			mcp.WithDescription("Create a new network peering."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the network peering.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithString("district_id", mcp.Required(), mcp.Description("ID of the district (availability zone) the network peering belongs to.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			groupReq := model.NetworkPeeringRequest{
				Name:       mcp.ParseString(req, "name", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				groupReq.Description = &description
			}
			group, err := client.NetworkPeering().Create(ctx, &groupReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_update",
			mcp.WithDescription("Update a network peering's mutable fields."),
			mcp.WithString("id", mcp.Required(), mcp.Description(descNetworkPeeringID)),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name.")),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedNetworkPeeringRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				patchReq.Description = &description
			}
			group, err := client.NetworkPeering().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_patch",
			mcp.WithDescription("Partially update a network peering (only provided fields are changed)."),
			mcp.WithString("id", mcp.Required(), mcp.Description(descNetworkPeeringID)),
			mcp.WithString("name", mcp.Description("New name.")),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedNetworkPeeringRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			if description := mcp.ParseString(req, "description", ""); description != "" {
				patchReq.Description = &description
			}
			group, err := client.NetworkPeering().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringAddMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_add_member",
			mcp.WithDescription("Add a network to a network peering."),
			mcp.WithString("id", mcp.Required(), mcp.Description(descNetworkPeeringID)),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("ID of the network to add to the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.NetworkPeeringMemberRequest{
				Network: mcp.ParseString(req, "network_id", ""),
			}
			group, err := client.NetworkPeering().AddMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringRemoveMember(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_remove_member",
			mcp.WithDescription("Remove a network from a network peering."),
			mcp.WithString("id", mcp.Required(), mcp.Description(descNetworkPeeringID)),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("ID of the network to remove from the group.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			memberReq := model.NetworkPeeringMemberRequest{
				Network: mcp.ParseString(req, "network_id", ""),
			}
			group, err := client.NetworkPeering().RemoveMember(ctx, &id, &memberReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(group)
		},
	)
}

func registerNetworkPeeringDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_peering_delete",
			mcp.WithDescription("Delete a network peering."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the network peering to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.NetworkPeering().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Network peering deleted successfully."), nil
		},
	)
}

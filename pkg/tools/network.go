package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerNetworkTools(s *server.MCPServer, client sdk.Client) {
	registerNetworkList(s, client)
	registerNetworkGet(s, client)
	registerNetworkCreate(s, client)
	registerNetworkUpdate(s, client)
	registerNetworkPatch(s, client)
	registerNetworkDelete(s, client)
}

func registerNetworkList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all networks in the current organization and realm."),
			}, withListOptionsFor(filtersNetwork)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.Network().List(ctx, listValues)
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

func registerNetworkGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_get",
			mcp.WithDescription("Get details of a specific network."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			net, err := client.Network().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(net)
		},
	)
}

func registerNetworkCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_create",
			mcp.WithDescription("Create a new network in a block. Asynchronous: poll eos_compute_network_get until status is READY; dns_zone and the prefixes appear then. A default ACL is created and attached automatically (ingress is dropped, egress allowed): to open ingress, create an ACL with rules and attach it through acl_ids (eos_compute_network_update). The name and prefixes cannot be changed later."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the network. "+descNameRule)),
			mcp.WithString("block_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Block (availability zone) ID.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithString("v4_prefix", mcp.Description("IPv4 CIDR prefix (e.g. 10.0.0.0/24). Must be a private range, unique in the block. Omit it to get a free random /24.")),
			mcp.WithString("v6_prefix", mcp.Description("IPv6 CIDR prefix. Must be a private (fd00::/8) /64, unique in the block. Omit it to get a free random one.")),
			mcp.WithArray("acl_ids", mcp.Description("ACL IDs to associate with the network."), mcp.WithStringItems(mcp.Pattern(uuidPattern))),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			netReq := model.NetworkRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Block:       mcp.ParseString(req, "block_id", ""),
				Description: mcp.ParseString(req, "description", ""),
				ACLIds:      parseStringSlice(req, "acl_ids"),
			}
			if v4 := mcp.ParseString(req, "v4_prefix", ""); v4 != "" {
				netReq.V4Prefix = &v4
			}
			if v6 := mcp.ParseString(req, "v6_prefix", ""); v6 != "" {
				netReq.V6Prefix = &v6
			}
			net, err := client.Network().Create(ctx, &netReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(net)
		},
	)
}

func registerNetworkUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_update",
			mcp.WithDescription("Update a network's description and ACLs, the only mutable fields. Passing acl_ids replaces the whole list."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network.")),
			mcp.WithString("description", mcp.Description("New description.")),
			mcp.WithArray("acl_ids", mcp.Description(descNetworkACLIDs), mcp.WithStringItems(mcp.Pattern(uuidPattern))),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedNetworkRequest{
				Description: mcp.ParseString(req, "description", ""),
				ACLIds:      parseStringSlice(req, "acl_ids"),
			}
			net, err := client.Network().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(net)
		},
	)
}

func registerNetworkPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_patch",
			mcp.WithDescription("Partially update a network (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network.")),
			mcp.WithString("description", mcp.Description("New description.")),
			mcp.WithArray("acl_ids", mcp.Description(descNetworkACLIDs), mcp.WithStringItems(mcp.Pattern(uuidPattern))),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedNetworkRequest{
				Description: mcp.ParseString(req, "description", ""),
				ACLIds:      parseStringSlice(req, "acl_ids"),
			}
			net, err := client.Network().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(net)
		},
	)
}

func registerNetworkDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_network_delete",
			mcp.WithDescription("Delete a network. It fails while VMs, port forwards or non-default public IPs still use it: remove those first. Its default ACL goes with it."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the network to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Network().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Network deleted successfully."), nil
		},
	)
}

const descNetworkACLIDs = "ACL IDs of the network. Replaces the whole list, which must still contain the network's default ACL."

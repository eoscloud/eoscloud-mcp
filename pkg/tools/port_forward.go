package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerPortForwardTools(s *server.MCPServer, client sdk.Client) {
	registerPortForwardList(s, client)
	registerPortForwardGet(s, client)
	registerPortForwardCreate(s, client)
	registerPortForwardUpdate(s, client)
	registerPortForwardPatch(s, client)
	registerPortForwardDelete(s, client)
}

// registerPortForwardList registers the PortForwardList tool.
func registerPortForwardList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all port forwarding rules in the current organization and realm."),
			}, withListOptionsFor(filtersPortForward)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.PortForward().List(ctx, listValues)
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

// registerPortForwardGet registers the PortForwardGet tool.
func registerPortForwardGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_get",
			mcp.WithDescription("Get details of a specific port forwarding rule."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the port forwarding rule.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			fwd, err := client.PortForward().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(fwd)
		},
	)
}

// registerPortForwardCreate registers the PortForwardCreate tool.
func registerPortForwardCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_create",
			mcp.WithDescription("Create a port forwarding rule: traffic arriving at a public IP of the network (the listener) goes to a target inside the network. "+
				"With source_ports, protocol must be tcp or udp. Without source_ports it is the listener's single default forward (all traffic goes to the target) and protocol must be 'any'. "+
				"Ports must not overlap another forward of the same listener and protocol; destination_ports defaults to source_ports and must have the same number of entries, each a single port or a range of the same size. At most 100 ports per listener."),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Network ID.")),
			mcp.WithString("name", mcp.Description("Optional name. "+descNameRule)),
			mcp.WithString("listener_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descListener)),
			mcp.WithString("target", mcp.Required(), mcp.Description("Target IP address inside the network (same IP family as the listener), or '@<vm-id>' for a VM of the network. A VM is resolved to its address when saved and is not followed if its address changes later.")),
			mcp.WithString("protocol", mcp.Required(), mcp.Description(descForwardProtocol)),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithArray("source_ports", mcp.Description(descSourcePorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description("Destination port list."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			fwdReq := model.PortForwardRequest{
				Network:          mcp.ParseString(req, "network_id", ""),
				Name:             mcp.ParseString(req, "name", ""),
				ListenIP:         mcp.ParseString(req, "listener_id", ""),
				Target:           parsePortForwardTarget(mcp.ParseString(req, "target", "")),
				Protocol:         model.PortForwardProtocolEnum(mcp.ParseString(req, "protocol", "")),
				Description:      mcp.ParseString(req, "description", ""),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
			}
			if err := fwdReq.Validate(); err != nil {
				return errResult(err)
			}
			fwd, err := client.PortForward().Create(ctx, &fwdReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(fwd)
		},
	)
}

// registerPortForwardUpdate registers the PortForwardUpdate tool.
func registerPortForwardUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_update",
			mcp.WithDescription("Update a port forwarding rule's mutable fields."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the port forwarding rule.")),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Network ID.")),
			mcp.WithString("name", mcp.Description("New name. "+descNameRule)),
			mcp.WithString("listener_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descListener)),
			mcp.WithString("protocol", mcp.Required(), mcp.Description(descForwardProtocol)),
			mcp.WithString("target", mcp.Description("New target IP address, or '@<vm-id>' to target a VM")),
			mcp.WithString("description", mcp.Description("New description.")),
			mcp.WithArray("source_ports", mcp.Description(descSourcePorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description("Destination port list."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			putReq := model.PortForwardRequest{
				Network:          mcp.ParseString(req, "network_id", ""),
				Name:             mcp.ParseString(req, "name", ""),
				Protocol:         model.PortForwardProtocolEnum(mcp.ParseString(req, "protocol", "")),
				ListenIP:         mcp.ParseString(req, "listener_id", ""),
				Target:           parsePortForwardTarget(mcp.ParseString(req, "target", "")),
				Description:      mcp.ParseString(req, "description", ""),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
			}
			if err := putReq.Validate(); err != nil {
				return errResult(err)
			}
			fwd, err := client.PortForward().Update(ctx, id, &putReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(fwd)
		},
	)
}

// registerPortForwardPatch registers the PortForwardPatch tool.
func registerPortForwardPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_patch",
			mcp.WithDescription("Partially update a port forwarding rule (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the port forwarding rule.")),
			mcp.WithString("name", mcp.Description("New name. "+descNameRule)),
			mcp.WithString("protocol", mcp.Description(descForwardProtocol)),
			mcp.WithString("listener_id", mcp.Pattern(uuidPattern), mcp.Description(descListener)),
			mcp.WithString("target", mcp.Description("New target IP address, or '@<vm-id>' to target a VM")),
			mcp.WithString("description", mcp.Description("New description.")),
			mcp.WithArray("source_ports", mcp.Description(descSourcePorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description("Destination port list."), mcp.WithStringItems()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedPortForwardRequest{
				Name:             mcp.ParseString(req, "name", ""),
				Protocol:         model.PortForwardProtocolEnum(mcp.ParseString(req, "protocol", "")),
				ListenIP:         mcp.ParseString(req, "listener_id", ""),
				Target:           parsePortForwardTarget(mcp.ParseString(req, "target", "")),
				Description:      mcp.ParseString(req, "description", ""),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
			}
			if err := patchReq.Validate(); err != nil {
				return errResult(err)
			}
			fwd, err := client.PortForward().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(fwd)
		},
	)
}

// registerPortForwardDelete registers the PortForwardDelete tool.
func registerPortForwardDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_port_forward_delete",
			mcp.WithDescription("Delete a port forwarding rule."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the port forwarding rule to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.PortForward().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Port forwarding rule deleted successfully."), nil
		},
	)
}

const (
	descListener        = "ID of the listener public IP (an address is not accepted): a public IP of the network that is not attached to a VM, such as the network's default public IP."
	descSourcePorts     = "Source port list: each a single port or a 'start-end' range within 1-65535. Required when protocol is 'tcp' or 'udp'; must be omitted for a default forward (protocol 'any')."
	descForwardProtocol = "Protocol: 'tcp' or 'udp' when source_ports are given, 'any' for a default forward without ports."
)

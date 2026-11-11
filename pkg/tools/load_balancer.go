package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const descLoadBalancerID = "ID of the load balancer."

// registerLoadBalancerTools registers the load balancer tools; gated in RegisterAll.
func registerLoadBalancerTools(s *server.MCPServer, client sdk.Client) {
	registerLoadBalancerList(s, client)
	registerLoadBalancerGet(s, client)
	registerLoadBalancerCreate(s, client)
	registerLoadBalancerUpdate(s, client)
	registerLoadBalancerPatch(s, client)
	registerLoadBalancerDelete(s, client)
}

func registerLoadBalancerList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all load balancers in the current organization and realm."),
			}, withListOptionsFor(filtersLoadBalancer)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.LoadBalancer().List(ctx, listValues)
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

func registerLoadBalancerGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_get",
			mcp.WithDescription("Get details of a specific load balancer."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descLoadBalancerID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			lb, err := client.LoadBalancer().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(lb)
		},
	)
}

func registerLoadBalancerCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_create",
			mcp.WithDescription("Create a load balancer. The platform reserves a virtual IP (the listener, shown once status is READY) in the district and forwards protocol traffic from source_ports to destination_ports of the members of target_group_id, a VM group. "+
				"The group must be in the same district and load balancer capable (loadbalancer_capable=true: the members of one block share one network). Billed while it exists. district_id, target_group_id and ip_family cannot be changed later."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the load balancer. "+descNameRule)),
			mcp.WithString("protocol", mcp.Required(), mcp.Description("Protocol: 'tcp' or 'udp'.")),
			mcp.WithArray("source_ports", mcp.Required(), mcp.Description(descLBPorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description(descLBDestPorts), mcp.WithStringItems()),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the district (availability zone) the load balancer belongs to.")),
			mcp.WithString("target_group_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the VM group whose members receive the traffic (eos_compute_vm_group_list). It must be in district_id and have loadbalancer_capable=true.")),
			mcp.WithNumber("ip_family", mcp.Required(), mcp.Description("IP family: 4 for IPv4, 6 for IPv6.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			lbReq := model.LoadBalancerRequest{
				Name:             mcp.ParseString(req, "name", ""),
				Protocol:         model.LoadBalancerProtocolEnum(mcp.ParseString(req, "protocol", "")),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
				DistrictID:       mcp.ParseString(req, "district_id", ""),
				TargetGroupID:    mcp.ParseString(req, "target_group_id", ""),
				IpFamily:         model.IpFamilyEnum(mcp.ParseInt(req, "ip_family", 4)),
				Description:      mcp.ParseString(req, "description", ""),
			}
			lb, err := client.LoadBalancer().Create(ctx, &lbReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(lb)
		},
	)
}

func registerLoadBalancerUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_update",
			mcp.WithDescription("Update a load balancer's mutable fields."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descLoadBalancerID)),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name. "+descNameRule)),
			mcp.WithString("protocol", mcp.Required(), mcp.Description("Protocol: 'tcp' or 'udp'.")),
			mcp.WithArray("source_ports", mcp.Required(), mcp.Description(descLBPorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description(descLBDestPorts), mcp.WithStringItems()),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			lbReq := model.LoadBalancerRequest{
				Name:             mcp.ParseString(req, "name", ""),
				Protocol:         model.LoadBalancerProtocolEnum(mcp.ParseString(req, "protocol", "")),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
				Description:      mcp.ParseString(req, "description", ""),
			}
			lb, err := client.LoadBalancer().Update(ctx, id, &lbReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(lb)
		},
	)
}

func registerLoadBalancerPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_patch",
			mcp.WithDescription("Partially update a load balancer (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descLoadBalancerID)),
			mcp.WithString("name", mcp.Description("New name. "+descNameRule)),
			mcp.WithString("protocol", mcp.Description("Protocol: 'tcp' or 'udp'.")),
			mcp.WithArray("source_ports", mcp.Description(descLBPorts), mcp.WithStringItems()),
			mcp.WithArray("destination_ports", mcp.Description(descLBDestPorts), mcp.WithStringItems()),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedLoadBalancerRequest{
				Name:             mcp.ParseString(req, "name", ""),
				Protocol:         model.LoadBalancerProtocolEnum(mcp.ParseString(req, "protocol", "")),
				SourcePorts:      parseStringSlice(req, "source_ports"),
				DestinationPorts: parseStringSlice(req, "destination_ports"),
				Description:      mcp.ParseString(req, "description", ""),
			}
			lb, err := client.LoadBalancer().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(lb)
		},
	)
}

func registerLoadBalancerDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_load_balancer_delete",
			mcp.WithDescription("Delete a load balancer."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the load balancer to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.LoadBalancer().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Load balancer deleted successfully."), nil
		},
	)
}

const (
	descLBPorts     = "Listener port list: each a single port or a 'start-end' range within 1-65535, e.g. [\"80\", \"8000-8010\"]. Must not overlap another load balancer on the same listener and protocol."
	descLBDestPorts = "Backend port list. Defaults to source_ports. It needs the same number of entries as source_ports, each a single port or a range of the same size as its source entry."
)

package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const (
	descPublicIPID = "ID of the public IP."
)

func registerPublicIPTools(s *server.MCPServer, client sdk.Client) {
	registerPublicIPList(s, client)
	registerPublicIPGet(s, client)
	registerPublicIPCreate(s, client)
	registerPublicIPUpdate(s, client)
	registerPublicIPPatch(s, client)
	registerPublicIPDelete(s, client)
	registerPublicIPAttach(s, client)
	registerPublicIPDetach(s, client)
}

func registerPublicIPList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all public IP addresses in the current organization and realm."),
			}, withListOptionsFor(filtersPublicIP)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.PublicIP().List(ctx, listValues)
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

func registerPublicIPGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_get",
			mcp.WithDescription("Get details of a specific public IP address."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPublicIPID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			pip, err := client.PublicIP().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

func registerPublicIPCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_create",
			mcp.WithDescription("Allocate a new public IP address on a network. The platform picks the address: ip is empty until status is READY. It is billed while it exists. Organization limits per IP family apply. Then attach it to a VM (eos_compute_public_ip_attach) or use it as the listener of a port forward."),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Network ID to associate the public IP with.")),
			mcp.WithNumber("ip_family", mcp.Required(), mcp.Description("IP family: 4 for IPv4, 6 for IPv6.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			pipReq := model.PublicIPRequest{
				Network:  mcp.ParseString(req, "network_id", ""),
				IPFamily: model.IpFamilyEnum(mcp.ParseInt(req, "ip_family", 4)),
			}
			pip, err := client.PublicIP().Create(ctx, &pipReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

func registerPublicIPUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_update",
			mcp.WithDescription("Update a public IP's mutable fields."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPublicIPID)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedPublicIPRequest{
				Description: mcp.ParseString(req, "description", ""),
			}
			pip, err := client.PublicIP().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

func registerPublicIPPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_patch",
			mcp.WithDescription("Partially update a public IP (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPublicIPID)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedPublicIPRequest{
				Description: mcp.ParseString(req, "description", ""),
			}
			pip, err := client.PublicIP().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

func registerPublicIPDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_delete",
			mcp.WithDescription("Release (delete) a public IP address. It fails with 422 for a network's default IPs (default=true), while the IP is attached to a VM (detach it first) and while a port forward uses it as listener."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the public IP to release.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.PublicIP().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Public IP released successfully."), nil
		},
	)
}

func registerPublicIPAttach(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_attach",
			mcp.WithDescription("Attach a public IP address to a virtual machine as its external address. IP and VM must be READY, the IP unattached, not a default IP and not the listener of a port forward, and the VM must have an address of the IP's family. A VM holds at most one public IP per family: attaching another replaces the old one, which becomes unattached."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPublicIPID)),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the virtual machine to attach to.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			attachReq := model.PublicIPAttachRequest{
				VM: mcp.ParseString(req, "vm_id", ""),
			}
			pip, err := client.PublicIP().Attach(ctx, &id, &attachReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

func registerPublicIPDetach(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_public_ip_detach",
			mcp.WithDescription("Detach a public IP address from its virtual machine."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descPublicIPID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			pip, err := client.PublicIP().Detach(ctx, &id)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(pip)
		},
	)
}

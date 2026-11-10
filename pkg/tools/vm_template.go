package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerVMTemplateTools(s *server.MCPServer, client sdk.Client) {
	registerVMTemplateList(s, client)
	registerVMTemplateGet(s, client)
	registerVMTemplateCreate(s, client)
	registerVMTemplateUpdate(s, client)
	registerVMTemplatePatch(s, client)
	registerVMTemplateDelete(s, client)
}

func registerVMTemplateList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all VM templates in the current organization and realm."),
			}, withListOptionsFor(filtersTemplate)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.VMTemplate().List(ctx, listValues)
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

func registerVMTemplateGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_get",
			mcp.WithDescription("Get details of a specific VM template."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the template.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			tmpl, err := client.VMTemplate().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(tmpl)
		},
	)
}

func registerVMTemplateCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_create",
			mcp.WithDescription("Create a reusable VM template from a virtual machine. The source VM must be READY and stopped, with a root disk of at most 50000 MB (server default). The template name must be unique in the realm. The template can only be used for VMs in the source VM's block. The VM is locked (UPDATING) while the template is created. An organization limit applies."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name for the template. "+descNameRule)),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the source virtual machine; it must be stopped.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			desc := mcp.ParseString(req, "description", "")
			tmplReq := model.TemplateRequest{
				Name: mcp.ParseString(req, "name", ""),
				VM:   mcp.ParseString(req, "vm_id", ""),
			}
			if desc != "" {
				tmplReq.Description = &desc
			}
			tmpl, err := client.VMTemplate().Create(ctx, &tmplReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(tmpl)
		},
	)
}

func registerVMTemplateUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_update",
			mcp.WithDescription("Fully update a VM template (replaces name and description)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the template to update.")),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name for the template. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description for the template.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			tmplReq := model.PatchedTemplateRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			desc := mcp.ParseString(req, "description", "")
			if desc != "" {
				tmplReq.Description = &desc
			}
			tmpl, err := client.VMTemplate().Update(ctx, id, &tmplReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(tmpl)
		},
	)
}

func registerVMTemplatePatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_patch",
			mcp.WithDescription("Partially update a VM template (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the template to patch.")),
			mcp.WithString("name", mcp.Description("New name for the template. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description for the template.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			tmplReq := model.PatchedTemplateRequest{
				Name: mcp.ParseString(req, "name", ""),
			}
			desc := mcp.ParseString(req, "description", "")
			if desc != "" {
				tmplReq.Description = &desc
			}
			tmpl, err := client.VMTemplate().UpdatePartial(ctx, id, &tmplReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(tmpl)
		},
	)
}

func registerVMTemplateDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_template_delete",
			mcp.WithDescription("Delete a VM template. VMs already created from it are not affected."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the template to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.VMTemplate().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Template deleted successfully."), nil
		},
	)
}

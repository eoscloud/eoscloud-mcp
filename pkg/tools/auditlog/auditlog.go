// Package auditlog provides MCP tool registrations for the eos cloud
// auditlog service.
package auditlog

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
)

// RegisterAuditlogTools registers the auditlog MCP tools.
func RegisterAuditlogTools(s *server.MCPServer, client sdk.Client) {
	registerAuditlogList(s, client)
	registerAuditlogGet(s, client)
	registerAuditlogIdentityList(s, client)
	registerAuditlogServiceList(s, client)
	registerAuditlogResourceKindList(s, client)
	registerAuditlogResourceList(s, client)
	registerAuditlogActionTypeList(s, client)
}

func registerAuditlogList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List audit log entries. Supported filter keys: resource_id, resource_kind, " +
					"type, service, realm_id, timestamp__gte, timestamp__lte."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.Auditlog().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

func registerAuditlogGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_get",
			mcp.WithDescription("Get a single audit log entry by ID."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the audit log entry.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			entry, err := client.Auditlog().Get(ctx, id)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(entry)
		},
	)
}

func registerAuditlogIdentityList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_identity_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List identities that can be used to filter audit log entries (for the identity_id filter)."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.AuditlogIdentity().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

func registerAuditlogServiceList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_service_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List services that can be used to filter audit log entries (for the service filter)."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.AuditlogService().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

func registerAuditlogResourceKindList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_resource_kind_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List resource kinds that can be used to filter audit log entries (for the resource_kind filter). " +
					"Supported filter keys: service."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.AuditlogResourceKind().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

func registerAuditlogResourceList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_resource_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List resources that can be used to filter audit log entries (for the resource_id filter). " +
					"Supported filter keys: service, resource_kind."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.AuditlogResource().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

func registerAuditlogActionTypeList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_auditlog_action_type_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List action types that can be used to filter audit log entries (for the type filter). " +
					"Supported filter keys: service, resource_kind."),
			}, toolutil.WithListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := toolutil.ParseListValues(req)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			page, err := client.AuditlogActionType().List(ctx, listValues)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			projected, err := toolutil.ProjectFields(req, page)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(projected)
		},
	)
}

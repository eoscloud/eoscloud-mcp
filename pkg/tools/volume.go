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
	descVolumeID = "ID of the volume."
)

func registerVolumeTools(s *server.MCPServer, client sdk.Client) {
	registerVolumeList(s, client)
	registerVolumeGet(s, client)
	registerVolumeCreate(s, client)
	registerVolumeUpdate(s, client)
	registerVolumePatch(s, client)
	registerVolumeDelete(s, client)
	registerVolumeAttach(s, client)
	registerVolumeDetach(s, client)
	registerVolumeGrow(s, client)
}

func registerVolumeList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all volumes in the current organization and realm."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.Volume().List(ctx, listValues)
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

func registerVolumeGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_get",
			mcp.WithDescription("Get details of a specific volume."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			vol, err := client.Volume().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumeCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_create",
			mcp.WithDescription("Create a new volume."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the volume. "+descVolumeNameRule)),
			mcp.WithString("block_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Block (availability zone) ID.")),
			mcp.WithNumber("capacity", mcp.Required(), mcp.Description("Volume capacity in MB (e.g. 10000 for 10 GB).")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			volReq := model.VolumeRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Block:       mcp.ParseString(req, "block_id", ""),
				Capacity:    mcp.ParseInt(req, "capacity", 0),
				Description: mcp.ParseString(req, "description", ""),
			}
			vol, err := client.Volume().Create(ctx, &volReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumeUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_update",
			mcp.WithDescription("Update a volume's mutable fields. To resize, use `compute_volume_grow`."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name. "+descVolumeNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVolumeRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			vol, err := client.Volume().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumePatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_patch",
			mcp.WithDescription("Partially update a volume (only provided fields are changed). To resize, use `compute_volume_grow`."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
			mcp.WithString("name", mcp.Description("New name. "+descVolumeNameRule)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVolumeRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			vol, err := client.Volume().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumeDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_delete",
			mcp.WithDescription("Delete a volume."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the volume to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.Volume().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Volume deleted successfully."), nil
		},
	)
}

func registerVolumeAttach(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_attach",
			mcp.WithDescription("Attach a volume to a virtual machine."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the virtual machine to attach to.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			attachReq := model.VolumeAttachRequest{
				VM: mcp.ParseString(req, "vm_id", ""),
			}
			vol, err := client.Volume().Attach(ctx, &id, &attachReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumeDetach(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_detach",
			mcp.WithDescription("Detach a volume from its virtual machine."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			vol, err := client.Volume().Detach(ctx, &id)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

func registerVolumeGrow(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_volume_grow",
			mcp.WithDescription("Grow a volume to a new capacity (must be larger than current capacity)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVolumeID)),
			mcp.WithNumber("capacity", mcp.Required(), mcp.Description("New capacity in MB (e.g. 20000 for 20 GB), must be larger than current capacity.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			growReq := model.GrowVolumeRequest{
				Capacity: mcp.ParseInt(req, "capacity", 0),
			}
			vol, err := client.Volume().Grow(ctx, &id, &growReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vol)
		},
	)
}

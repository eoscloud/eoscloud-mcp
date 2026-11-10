package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func registerVMSnapshotTools(s *server.MCPServer, client sdk.Client) {
	registerVMSnapshotList(s, client)
	registerVMSnapshotGet(s, client)
	registerVMSnapshotCreate(s, client)
	registerVMSnapshotUpdate(s, client)
	registerVMSnapshotPatch(s, client)
	registerVMSnapshotRestore(s, client)
	registerVMSnapshotDelete(s, client)
}

func registerVMSnapshotList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all VM snapshots in the current organization and realm."),
			}, withListOptionsFor(filtersSnapshot)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.VMSnapshot().List(ctx, listValues)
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

func registerVMSnapshotGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_get",
			mcp.WithDescription("Get details of a specific VM snapshot."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the snapshot.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			snap, err := client.VMSnapshot().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(snap)
		},
	)
}

func registerVMSnapshotCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_create",
			mcp.WithDescription("Create a disk-only snapshot of a virtual machine (no memory state). The VM must be READY and started or stopped. The name must be unique per VM. A started VM is frozen on a best effort basis, so its filesystems may not be crash-consistent: stop it first for a clean snapshot. The VM is locked (UPDATING) while the snapshot is taken. A VM with snapshots cannot be deleted. An organization limit applies."),
			mcp.WithString("vm_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the virtual machine to snapshot.")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name for the snapshot. "+descNameRule)),
			mcp.WithString("description", mcp.Description("Optional description for the snapshot.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			snapReq := model.SnapshotRequest{
				VM:          mcp.ParseString(req, "vm_id", ""),
				Name:        mcp.ParseString(req, "name", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			snap, err := client.VMSnapshot().Create(ctx, &snapReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(snap)
		},
	)
}

func registerVMSnapshotUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_update",
			mcp.WithDescription("Fully update a VM snapshot (replaces name and description)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the snapshot to update.")),
			mcp.WithString("name", mcp.Required(), mcp.Description("New name for the snapshot. "+descNameRule)),
			mcp.WithString("description", mcp.Required(), mcp.Description("New description for the snapshot.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			snapReq := model.PatchedSnapshotRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			snap, err := client.VMSnapshot().Update(ctx, id, &snapReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(snap)
		},
	)
}

func registerVMSnapshotPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_patch",
			mcp.WithDescription("Partially update a VM snapshot (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the snapshot to patch.")),
			mcp.WithString("name", mcp.Description("New name for the snapshot. "+descNameRule)),
			mcp.WithString("description", mcp.Description("New description for the snapshot.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			snapReq := model.PatchedSnapshotRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Description: mcp.ParseString(req, "description", ""),
			}
			snap, err := client.VMSnapshot().UpdatePartial(ctx, id, &snapReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(snap)
		},
	)
}

func registerVMSnapshotRestore(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_restore",
			mcp.WithDescription("Restore a virtual machine's disk from one of its own snapshots. Destructive: everything written after the snapshot is lost. The VM must be READY and started or stopped. Disk only, no request body."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the snapshot to restore from.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			snap, err := client.VMSnapshot().Restore(ctx, &id)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(snap)
		},
	)
}

func registerVMSnapshotDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_snapshot_delete",
			mcp.WithDescription("Delete a VM snapshot. The VM must be READY. Delete all snapshots of a VM before deleting the VM."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the snapshot to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.VMSnapshot().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Snapshot deleted successfully."), nil
		},
	)
}

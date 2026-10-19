package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// vmSnapshotTestCtx holds the common mocks wired for VM snapshot handler tests.
type vmSnapshotTestCtx struct {
	ctrl     *gomock.Controller
	client   *mocks.MockClient
	snapshot *mocks.MockVMSnapshotClient
}

func newVMSnapshotTestCtx(t *testing.T) *vmSnapshotTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	snapshot := mocks.NewMockVMSnapshotClient(ctrl)
	client.EXPECT().VMSnapshot().Return(snapshot).AnyTimes()
	return &vmSnapshotTestCtx{ctrl: ctrl, client: client, snapshot: snapshot}
}

func fakeSnapshot(id, name string) *computemodel.Snapshot {
	return &computemodel.Snapshot{ID: id, Name: name}
}

func fakeSnapshotPage() *api.Page[computemodel.Snapshot] {
	return &api.Page[computemodel.Snapshot]{
		Count:   1,
		Results: []computemodel.Snapshot{{ID: "snap-1", Name: "my-snapshot"}},
	}
}

// ---- compute_vm_snapshot_list ----

func TestVMSnapshotList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeSnapshotPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("api unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_list", map[string]any{})
		assertResultError(t, res, err, "api unavailable")
	})
}

// ---- compute_vm_snapshot_get ----

func TestVMSnapshotGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Get(gomock.Any(), "snap-abc", gomock.Any()).
			Return(fakeSnapshot("snap-abc", "test-snap"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_get", map[string]any{"id": "snap-abc"})
		text := assertResultText(t, res, err)

		var snap computemodel.Snapshot
		assertResultJSON(t, text, &snap)
		if snap.ID != "snap-abc" {
			t.Errorf("ID = %q, want %q", snap.ID, "snap-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_vm_snapshot_create ----

func TestVMSnapshotCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)

		var captured *computemodel.SnapshotRequest
		tc.snapshot.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.SnapshotRequest) (*computemodel.Snapshot, error) {
				captured = req
				return fakeSnapshot("snap-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_create", map[string]any{
			"vm_id":       "vm-1",
			"name":        "my-snap",
			"description": "test snapshot",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("SnapshotRequest was not captured")
		}
		if captured.VM != "vm-1" {
			t.Errorf("VM = %q, want %q", captured.VM, "vm-1")
		}
		if captured.Name != "my-snap" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-snap")
		}
		if captured.Description != "test snapshot" {
			t.Errorf("Description = %q, want %q", captured.Description, "test snapshot")
		}

		var snap computemodel.Snapshot
		assertResultJSON(t, text, &snap)
		if snap.ID != "snap-new" {
			t.Errorf("ID = %q, want %q", snap.ID, "snap-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_create", map[string]any{
			"vm_id": "vm-1", "name": "snap",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_vm_snapshot_update ----

func TestVMSnapshotUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Update(gomock.Any(), "snap-1", gomock.Any()).
			Return(fakeSnapshot("snap-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_update", map[string]any{
			"id":          "snap-1",
			"name":        "new-name",
			"description": "new desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Update(gomock.Any(), "snap-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_update", map[string]any{
			"id": "snap-1", "name": "n", "description": "d",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_vm_snapshot_patch ----

func TestVMSnapshotPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().UpdatePartial(gomock.Any(), "snap-2", gomock.Any()).
			Return(fakeSnapshot("snap-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_patch", map[string]any{
			"id":   "snap-2",
			"name": "patched-name",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().UpdatePartial(gomock.Any(), "snap-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_patch", map[string]any{"id": "snap-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_vm_snapshot_restore ----

func TestVMSnapshotRestore(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Restore(gomock.Any(), ptrStr("snap-r")).
			Return(fakeSnapshot("snap-r", "restored"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_restore", map[string]any{"id": "snap-r"})
		text := assertResultText(t, res, err)

		var snap computemodel.Snapshot
		assertResultJSON(t, text, &snap)
		if snap.ID != "snap-r" {
			t.Errorf("ID = %q, want %q", snap.ID, "snap-r")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Restore(gomock.Any(), gomock.Any()).Return(nil, errors.New("restore failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_restore", map[string]any{"id": "snap-r"})
		assertResultError(t, res, err, "restore failed")
	})
}

// ---- compute_vm_snapshot_delete ----

func TestVMSnapshotDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Delete(gomock.Any(), "snap-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_delete", map[string]any{"id": "snap-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMSnapshotTestCtx(t)
		tc.snapshot.EXPECT().Delete(gomock.Any(), "snap-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_snapshot_delete", map[string]any{"id": "snap-del"})
		assertResultError(t, res, err, "in use")
	})
}

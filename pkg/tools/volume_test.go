package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// volumeTestCtx holds the common mocks wired for volume handler tests.
type volumeTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	volume *mocks.MockVolumeClient
}

func newVolumeTestCtx(t *testing.T) *volumeTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	volume := mocks.NewMockVolumeClient(ctrl)
	client.EXPECT().Volume().Return(volume).AnyTimes()
	return &volumeTestCtx{ctrl: ctrl, client: client, volume: volume}
}

func fakeVolumeDetail(id, name string) *computemodel.VolumeDetail {
	return &computemodel.VolumeDetail{ID: id, Name: name}
}

func fakeVolumePage() *api.Page[computemodel.ListVolume] {
	return &api.Page[computemodel.ListVolume]{
		Count:   1,
		Results: []computemodel.ListVolume{{ID: "vol-1", Name: "my-volume"}},
	}
}

// ---- compute_volume_list ----

func TestVolumeList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeVolumePage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("volume unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_list", map[string]any{})
		assertResultError(t, res, err, "volume unavailable")
	})
}

// ---- compute_volume_get ----

func TestVolumeGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Get(gomock.Any(), "vol-abc", gomock.Any()).
			Return(fakeVolumeDetail("vol-abc", "test-vol"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_get", map[string]any{"id": "vol-abc"})
		text := assertResultText(t, res, err)

		var vol computemodel.VolumeDetail
		assertResultJSON(t, text, &vol)
		if vol.ID != "vol-abc" {
			t.Errorf("ID = %q, want %q", vol.ID, "vol-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_volume_create ----

func TestVolumeCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)

		var captured *computemodel.VolumeRequest
		tc.volume.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.VolumeRequest) (*computemodel.VolumeDetail, error) {
				captured = req
				return fakeVolumeDetail("vol-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_create", map[string]any{
			"name":         "my-vol",
			"block_id":     "block-1",
			"capacity":     float64(10240),
			"storage_type": "local",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("VolumeRequest was not captured")
		}
		if captured.Name != "my-vol" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-vol")
		}
		if captured.Block != "block-1" {
			t.Errorf("Block = %q, want %q", captured.Block, "block-1")
		}
		if captured.Capacity != 10240 {
			t.Errorf("Capacity = %d, want 10240", captured.Capacity)
		}
		if captured.StorageType != computemodel.StorageTypeLocal {
			t.Errorf("StorageType = %q, want %q", captured.StorageType, computemodel.StorageTypeLocal)
		}

		var vol computemodel.VolumeDetail
		assertResultJSON(t, text, &vol)
		if vol.ID != "vol-new" {
			t.Errorf("ID = %q, want %q", vol.ID, "vol-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_create", map[string]any{
			"name": "x", "block_id": "b", "capacity": float64(10240),
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_volume_update ----

func TestVolumeUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Update(gomock.Any(), "vol-1", gomock.Any()).
			Return(fakeVolumeDetail("vol-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_update", map[string]any{
			"id":   "vol-1",
			"name": "updated",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Update(gomock.Any(), "vol-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_update", map[string]any{
			"id": "vol-1", "name": "updated",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_volume_patch ----

func TestVolumePatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().UpdatePartial(gomock.Any(), "vol-2", gomock.Any()).
			Return(fakeVolumeDetail("vol-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_patch", map[string]any{
			"id":          "vol-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().UpdatePartial(gomock.Any(), "vol-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_patch", map[string]any{"id": "vol-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_volume_delete ----

func TestVolumeDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Delete(gomock.Any(), "vol-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_delete", map[string]any{"id": "vol-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Delete(gomock.Any(), "vol-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_delete", map[string]any{"id": "vol-del"})
		assertResultError(t, res, err, "in use")
	})
}

// ---- compute_volume_attach ----

func TestVolumeAttach(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)

		// Attach takes id as *string and a VolumeAttachRequest body.
		// We verify the id pointer dereferences to the expected value, and
		// capture the body to assert the VM field is forwarded correctly.
		var capturedReq *computemodel.VolumeAttachRequest
		tc.volume.EXPECT().Attach(gomock.Any(), ptrStr("vol-att"), gomock.Any()).
			DoAndReturn(func(_ any, _ *string, req *computemodel.VolumeAttachRequest) (*computemodel.VolumeDetail, error) {
				capturedReq = req
				return fakeVolumeDetail("vol-att", "attached"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_attach", map[string]any{
			"id":    "vol-att",
			"vm_id": "vm-123",
		})
		text := assertResultText(t, res, err)

		if capturedReq == nil {
			t.Fatal("VolumeAttachRequest was not captured")
		}
		if capturedReq.VM != "vm-123" {
			t.Errorf("VM = %q, want %q", capturedReq.VM, "vm-123")
		}

		var vol computemodel.VolumeDetail
		assertResultJSON(t, text, &vol)
		if vol.ID != "vol-att" {
			t.Errorf("ID = %q, want %q", vol.ID, "vol-att")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Attach(gomock.Any(), ptrStr("vol-att"), gomock.Any()).
			Return(nil, errors.New("attach failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_attach", map[string]any{
			"id":    "vol-att",
			"vm_id": "vm-123",
		})
		assertResultError(t, res, err, "attach failed")
	})
}

// ---- compute_volume_detach ----

func TestVolumeDetach(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)

		// Detach takes only id as *string (no body).
		tc.volume.EXPECT().Detach(gomock.Any(), ptrStr("vol-det")).
			Return(fakeVolumeDetail("vol-det", "detached"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_detach", map[string]any{
			"id": "vol-det",
		})
		text := assertResultText(t, res, err)

		var vol computemodel.VolumeDetail
		assertResultJSON(t, text, &vol)
		if vol.ID != "vol-det" {
			t.Errorf("ID = %q, want %q", vol.ID, "vol-det")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Detach(gomock.Any(), ptrStr("vol-det")).
			Return(nil, errors.New("detach failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_detach", map[string]any{
			"id": "vol-det",
		})
		assertResultError(t, res, err, "detach failed")
	})
}

// ---- compute_volume_grow ----

func TestVolumeGrow(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVolumeTestCtx(t)

		// Grow takes id as *string and a GrowVolumeRequest body.
		var capturedReq *computemodel.GrowVolumeRequest
		tc.volume.EXPECT().Grow(gomock.Any(), ptrStr("vol-grow"), gomock.Any()).
			DoAndReturn(func(_ any, _ *string, req *computemodel.GrowVolumeRequest) (*computemodel.VolumeDetail, error) {
				capturedReq = req
				return fakeVolumeDetail("vol-grow", "grown"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_grow", map[string]any{
			"id":       "vol-grow",
			"capacity": float64(20480),
		})
		text := assertResultText(t, res, err)

		if capturedReq == nil {
			t.Fatal("GrowVolumeRequest was not captured")
		}
		if capturedReq.Capacity != 20480 {
			t.Errorf("Capacity = %d, want 20480", capturedReq.Capacity)
		}

		var vol computemodel.VolumeDetail
		assertResultJSON(t, text, &vol)
		if vol.ID != "vol-grow" {
			t.Errorf("ID = %q, want %q", vol.ID, "vol-grow")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVolumeTestCtx(t)
		tc.volume.EXPECT().Grow(gomock.Any(), ptrStr("vol-grow"), gomock.Any()).
			Return(nil, errors.New("grow failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_volume_grow", map[string]any{
			"id":       "vol-grow",
			"capacity": float64(20480),
		})
		assertResultError(t, res, err, "grow failed")
	})
}

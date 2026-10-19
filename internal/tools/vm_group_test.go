package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// vmGroupTestCtx holds the common mocks wired for VM group handler tests.
type vmGroupTestCtx struct {
	ctrl    *gomock.Controller
	client  *mocks.MockClient
	vmGroup *mocks.MockVMGroupClient
}

func newVMGroupTestCtx(t *testing.T) *vmGroupTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	vmGroup := mocks.NewMockVMGroupClient(ctrl)
	client.EXPECT().VMGroups().Return(vmGroup).AnyTimes()
	return &vmGroupTestCtx{ctrl: ctrl, client: client, vmGroup: vmGroup}
}

func fakeVMGroup(id, name string) *computemodel.VMGroup {
	return &computemodel.VMGroup{ID: id, Name: name}
}

func fakeVMGroupPage() *api.Page[computemodel.VMGroup] {
	return &api.Page[computemodel.VMGroup]{
		Count:   1,
		Results: []computemodel.VMGroup{{ID: "grp-1", Name: "my-group"}},
	}
}

// ---- compute_vm_group_list ----

func TestVMGroupList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeVMGroupPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("vm groups unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_list", map[string]any{})
		assertResultError(t, res, err, "vm groups unavailable")
	})
}

// ---- compute_vm_group_get ----

func TestVMGroupGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Get(gomock.Any(), "grp-abc", gomock.Any()).
			Return(fakeVMGroup("grp-abc", "test-group"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_get", map[string]any{"id": "grp-abc"})
		text := assertResultText(t, res, err)

		var group computemodel.VMGroup
		assertResultJSON(t, text, &group)
		if group.ID != "grp-abc" {
			t.Errorf("ID = %q, want %q", group.ID, "grp-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_vm_group_create ----

func TestVMGroupCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)

		var captured *computemodel.VMGroupRequest
		tc.vmGroup.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.VMGroupRequest) (*computemodel.VMGroup, error) {
				captured = req
				return fakeVMGroup("grp-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_create", map[string]any{
			"name":        "my-group",
			"description": "a group",
			"district_id": "district-1",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("VMGroupRequest was not captured")
		}
		if captured.Name != "my-group" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-group")
		}
		if captured.Description == nil || *captured.Description != "a group" {
			t.Errorf("Description = %v, want %q", captured.Description, "a group")
		}
		if captured.DistrictID != "district-1" {
			t.Errorf("DistrictID = %q, want %q", captured.DistrictID, "district-1")
		}

		var group computemodel.VMGroup
		assertResultJSON(t, text, &group)
		if group.ID != "grp-new" {
			t.Errorf("ID = %q, want %q", group.ID, "grp-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_create", map[string]any{
			"name":        "x",
			"district_id": "district-1",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_vm_group_update ----

func TestVMGroupUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Update(gomock.Any(), "grp-1", gomock.Any()).
			Return(fakeVMGroup("grp-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_update", map[string]any{
			"id":   "grp-1",
			"name": "updated",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Update(gomock.Any(), "grp-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_update", map[string]any{
			"id": "grp-1", "name": "updated",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_vm_group_patch ----

func TestVMGroupPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().UpdatePartial(gomock.Any(), "grp-2", gomock.Any()).
			Return(fakeVMGroup("grp-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_patch", map[string]any{
			"id":          "grp-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().UpdatePartial(gomock.Any(), "grp-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_patch", map[string]any{"id": "grp-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_vm_group_add_member ----

func TestVMGroupAddMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)

		var capturedID *string
		var captured *computemodel.VMGroupMemberRequest
		tc.vmGroup.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.VMGroupMemberRequest) (*computemodel.VMGroup, error) {
				capturedID = id
				captured = req
				return fakeVMGroup("grp-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_add_member", map[string]any{
			"id":    "grp-1",
			"vm_id": "vm-1",
		})
		assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "grp-1" {
			t.Errorf("id = %v, want %q", capturedID, "grp-1")
		}
		if captured == nil || captured.VM != "vm-1" {
			t.Errorf("VM = %v, want %q", captured, "vm-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_add_member", map[string]any{
			"id":    "grp-1",
			"vm_id": "vm-1",
		})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_vm_group_remove_member ----

func TestVMGroupRemoveMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)

		var capturedID *string
		var captured *computemodel.VMGroupMemberRequest
		tc.vmGroup.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.VMGroupMemberRequest) (*computemodel.VMGroup, error) {
				capturedID = id
				captured = req
				return fakeVMGroup("grp-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_remove_member", map[string]any{
			"id":    "grp-1",
			"vm_id": "vm-1",
		})
		assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "grp-1" {
			t.Errorf("id = %v, want %q", capturedID, "grp-1")
		}
		if captured == nil || captured.VM != "vm-1" {
			t.Errorf("VM = %v, want %q", captured, "vm-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not a member"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_remove_member", map[string]any{
			"id":    "grp-1",
			"vm_id": "vm-1",
		})
		assertResultError(t, res, err, "not a member")
	})
}

// ---- compute_vm_group_delete ----

func TestVMGroupDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Delete(gomock.Any(), "grp-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_delete", map[string]any{"id": "grp-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMGroupTestCtx(t)
		tc.vmGroup.EXPECT().Delete(gomock.Any(), "grp-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_group_delete", map[string]any{"id": "grp-del"})
		assertResultError(t, res, err, "in use")
	})
}

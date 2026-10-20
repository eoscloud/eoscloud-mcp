package tools

import (
	"errors"
	"slices"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// peeringGroupTestCtx holds the common mocks wired for peering group handler tests.
type peeringGroupTestCtx struct {
	ctrl         *gomock.Controller
	client       *mocks.MockClient
	peeringGroup *mocks.MockPeeringGroupClient
}

func newPeeringGroupTestCtx(t *testing.T) *peeringGroupTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	peeringGroup := mocks.NewMockPeeringGroupClient(ctrl)
	client.EXPECT().PeeringGroup().Return(peeringGroup).AnyTimes()
	return &peeringGroupTestCtx{ctrl: ctrl, client: client, peeringGroup: peeringGroup}
}

func fakePeeringGroup(id, name string) *computemodel.PeeringGroup {
	return &computemodel.PeeringGroup{ID: id, Name: name}
}

func fakePeeringGroupPage() *api.Page[computemodel.PeeringGroup] {
	return &api.Page[computemodel.PeeringGroup]{
		Count:   1,
		Results: []computemodel.PeeringGroup{{ID: "netgrp-1", Name: "my-group"}},
	}
}

func TestPeeringGroupList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakePeeringGroupPage(), nil)

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("peering groups unavailable"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_list", map[string]any{})
		assertResultError(t, res, err, "peering groups unavailable")
	})
}

func TestPeeringGroupGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Get(gomock.Any(), "ng-abc", gomock.Any()).
			Return(fakePeeringGroup("ng-abc", "test-group"), nil)

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_get", map[string]any{"id": "ng-abc"})
		text := assertResultText(t, res, err)

		var group computemodel.PeeringGroup
		assertResultJSON(t, text, &group)
		if group.ID != "ng-abc" {
			t.Errorf("ID = %q, want %q", group.ID, "ng-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

func TestPeeringGroupCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)

		var captured *computemodel.PeeringGroupRequest
		tc.peeringGroup.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.PeeringGroupRequest) (*computemodel.PeeringGroup, error) {
				captured = req
				return fakePeeringGroup("ng-new", req.Name), nil
			})

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_create", map[string]any{
			"name":        "my-group",
			"description": "a group",
			"district_id": "district-1",
			"network_ids": []any{"net-1", "net-2"},
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PeeringGroupRequest was not captured")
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
		if !slices.Equal(captured.NetworkIds, []string{"net-1", "net-2"}) {
			t.Errorf("NetworkIds = %v, want %v", captured.NetworkIds, []string{"net-1", "net-2"})
		}

		var group computemodel.PeeringGroup
		assertResultJSON(t, text, &group)
		if group.ID != "ng-new" {
			t.Errorf("ID = %q, want %q", group.ID, "ng-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_create", map[string]any{
			"name":        "x",
			"district_id": "district-1",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

func TestPeeringGroupUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)

		var captured *computemodel.PeeringGroupRequest
		tc.peeringGroup.EXPECT().Update(gomock.Any(), "ng-1", gomock.Any()).
			DoAndReturn(func(_ any, _ string, req *computemodel.PeeringGroupRequest) (*computemodel.PeeringGroup, error) {
				captured = req
				return fakePeeringGroup("ng-1", req.Name), nil
			})

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_update", map[string]any{
			"id":          "ng-1",
			"name":        "updated",
			"district_id": "district-1",
			"network_ids": []any{"net-1"},
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PeeringGroupRequest was not captured")
		}
		if captured.Name != "updated" {
			t.Errorf("Name = %q, want %q", captured.Name, "updated")
		}
		if captured.DistrictID != "district-1" {
			t.Errorf("DistrictID = %q, want %q", captured.DistrictID, "district-1")
		}
		if !slices.Equal(captured.NetworkIds, []string{"net-1"}) {
			t.Errorf("NetworkIds = %v, want %v", captured.NetworkIds, []string{"net-1"})
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Update(gomock.Any(), "ng-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_update", map[string]any{
			"id": "ng-1", "name": "updated", "district_id": "district-1",
		})
		assertResultError(t, res, err, "conflict")
	})
}

func TestPeeringGroupPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().UpdatePartial(gomock.Any(), "ng-2", gomock.Any()).
			Return(fakePeeringGroup("ng-2", "patched"), nil)

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_patch", map[string]any{
			"id":          "ng-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().UpdatePartial(gomock.Any(), "ng-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_patch", map[string]any{"id": "ng-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

func TestPeeringGroupAddMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)

		var capturedID *string
		var captured *computemodel.PeeringGroupMemberRequest
		tc.peeringGroup.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.PeeringGroupMemberRequest) (*computemodel.PeeringGroup, error) {
				capturedID = id
				captured = req
				return fakePeeringGroup("ng-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_add_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "ng-1" {
			t.Errorf("id = %v, want %q", capturedID, "ng-1")
		}
		if captured == nil || captured.Network != "net-1" {
			t.Errorf("Network = %v, want %q", captured, "net-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_add_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultError(t, res, err, "not found")
	})
}

func TestPeeringGroupRemoveMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)

		var capturedID *string
		var captured *computemodel.PeeringGroupMemberRequest
		tc.peeringGroup.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.PeeringGroupMemberRequest) (*computemodel.PeeringGroup, error) {
				capturedID = id
				captured = req
				return fakePeeringGroup("ng-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_remove_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "ng-1" {
			t.Errorf("id = %v, want %q", capturedID, "ng-1")
		}
		if captured == nil || captured.Network != "net-1" {
			t.Errorf("Network = %v, want %q", captured, "net-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not a member"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_remove_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultError(t, res, err, "not a member")
	})
}

func TestPeeringGroupDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Delete(gomock.Any(), "ng-del").Return(nil)

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_delete", map[string]any{"id": "ng-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPeeringGroupTestCtx(t)
		tc.peeringGroup.EXPECT().Delete(gomock.Any(), "ng-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client, WithPeeringGroups())
		res, err := callTool(t, s, "eos_compute_peering_group_delete", map[string]any{"id": "ng-del"})
		assertResultError(t, res, err, "in use")
	})
}

func TestPeeringGroupToolsGatedByFeatureFlag(t *testing.T) {
	t.Run("DisabledByDefault", func(t *testing.T) {
		s := newTestServer(t, nil)
		if s.GetTool("eos_compute_peering_group_list") != nil {
			t.Error("expected eos_compute_peering_group_list to be absent when the peering-groups flag is disabled")
		}
	})

	t.Run("EnabledByOption", func(t *testing.T) {
		s := newTestServer(t, nil, WithPeeringGroups())
		if s.GetTool("eos_compute_peering_group_list") == nil {
			t.Error("expected eos_compute_peering_group_list to be registered when the peering-groups flag is enabled")
		}
	})
}

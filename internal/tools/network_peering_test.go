package tools

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
	eosclient "go.eoscloud.io/eoscloud-mcp/internal/client"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// enableNetworkPeeringsFeature flips the network-peerings flag on for the test's duration.
func enableNetworkPeeringsFeature(t *testing.T) {
	t.Helper()
	eosclient.SetupFeatureFlags()
	viper.Set(eosclient.ViperKeyFeatureNetworkPeerings, true)
	t.Cleanup(func() { viper.Set(eosclient.ViperKeyFeatureNetworkPeerings, false) })
}

// networkPeeringTestCtx holds the common mocks wired for network peering handler tests.
type networkPeeringTestCtx struct {
	ctrl           *gomock.Controller
	client         *mocks.MockClient
	networkPeering *mocks.MockNetworkPeeringClient
}

func newNetworkPeeringTestCtx(t *testing.T) *networkPeeringTestCtx {
	t.Helper()
	enableNetworkPeeringsFeature(t)
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	networkPeering := mocks.NewMockNetworkPeeringClient(ctrl)
	client.EXPECT().NetworkPeering().Return(networkPeering).AnyTimes()
	return &networkPeeringTestCtx{ctrl: ctrl, client: client, networkPeering: networkPeering}
}

func fakeNetworkPeering(id, name string) *computemodel.NetworkPeering {
	return &computemodel.NetworkPeering{ID: id, Name: name}
}

func fakeNetworkPeeringPage() *api.Page[computemodel.NetworkPeering] {
	return &api.Page[computemodel.NetworkPeering]{
		Count:   1,
		Results: []computemodel.NetworkPeering{{ID: "netgrp-1", Name: "my-group"}},
	}
}

func TestNetworkPeeringList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeNetworkPeeringPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("network peerings unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_list", map[string]any{})
		assertResultError(t, res, err, "network peerings unavailable")
	})
}

func TestNetworkPeeringGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Get(gomock.Any(), "ng-abc", gomock.Any()).
			Return(fakeNetworkPeering("ng-abc", "test-group"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_get", map[string]any{"id": "ng-abc"})
		text := assertResultText(t, res, err)

		var group computemodel.NetworkPeering
		assertResultJSON(t, text, &group)
		if group.ID != "ng-abc" {
			t.Errorf("ID = %q, want %q", group.ID, "ng-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

func TestNetworkPeeringCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)

		var captured *computemodel.NetworkPeeringRequest
		tc.networkPeering.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.NetworkPeeringRequest) (*computemodel.NetworkPeering, error) {
				captured = req
				return fakeNetworkPeering("ng-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_create", map[string]any{
			"name":        "my-group",
			"description": "a group",
			"district_id": "district-1",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("NetworkPeeringRequest was not captured")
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

		var group computemodel.NetworkPeering
		assertResultJSON(t, text, &group)
		if group.ID != "ng-new" {
			t.Errorf("ID = %q, want %q", group.ID, "ng-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_create", map[string]any{
			"name":        "x",
			"district_id": "district-1",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

func TestNetworkPeeringUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Update(gomock.Any(), "ng-1", gomock.Any()).
			Return(fakeNetworkPeering("ng-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_update", map[string]any{
			"id":   "ng-1",
			"name": "updated",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Update(gomock.Any(), "ng-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_update", map[string]any{
			"id": "ng-1", "name": "updated",
		})
		assertResultError(t, res, err, "conflict")
	})
}

func TestNetworkPeeringPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().UpdatePartial(gomock.Any(), "ng-2", gomock.Any()).
			Return(fakeNetworkPeering("ng-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_patch", map[string]any{
			"id":          "ng-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().UpdatePartial(gomock.Any(), "ng-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_patch", map[string]any{"id": "ng-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

func TestNetworkPeeringAddMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)

		var capturedID *string
		var captured *computemodel.NetworkPeeringMemberRequest
		tc.networkPeering.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.NetworkPeeringMemberRequest) (*computemodel.NetworkPeering, error) {
				capturedID = id
				captured = req
				return fakeNetworkPeering("ng-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_add_member", map[string]any{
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
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_add_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultError(t, res, err, "not found")
	})
}

func TestNetworkPeeringRemoveMember(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)

		var capturedID *string
		var captured *computemodel.NetworkPeeringMemberRequest
		tc.networkPeering.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.NetworkPeeringMemberRequest) (*computemodel.NetworkPeering, error) {
				capturedID = id
				captured = req
				return fakeNetworkPeering("ng-1", "my-group"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_remove_member", map[string]any{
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
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("not a member"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_remove_member", map[string]any{
			"id":         "ng-1",
			"network_id": "net-1",
		})
		assertResultError(t, res, err, "not a member")
	})
}

func TestNetworkPeeringDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Delete(gomock.Any(), "ng-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_delete", map[string]any{"id": "ng-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkPeeringTestCtx(t)
		tc.networkPeering.EXPECT().Delete(gomock.Any(), "ng-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_peering_delete", map[string]any{"id": "ng-del"})
		assertResultError(t, res, err, "in use")
	})
}

func TestNetworkPeeringToolsGatedByFeatureFlag(t *testing.T) {
	t.Run("DisabledByDefault", func(t *testing.T) {
		eosclient.SetupFeatureFlags()
		viper.Set(eosclient.ViperKeyFeatureNetworkPeerings, false)
		t.Cleanup(func() { viper.Set(eosclient.ViperKeyFeatureNetworkPeerings, false) })

		s := newTestServer(t, nil)
		if s.GetTool("eos_compute_network_peering_list") != nil {
			t.Error("expected eos_compute_network_peering_list to be absent when the network-peerings flag is disabled")
		}
	})

	t.Run("EnabledByFlag", func(t *testing.T) {
		enableNetworkPeeringsFeature(t)

		s := newTestServer(t, nil)
		if s.GetTool("eos_compute_network_peering_list") == nil {
			t.Error("expected eos_compute_network_peering_list to be registered when the network-peerings flag is enabled")
		}
	})
}

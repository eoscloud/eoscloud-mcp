package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// networkTestCtx holds the common mocks wired for network handler tests.
type networkTestCtx struct {
	ctrl    *gomock.Controller
	client  *mocks.MockClient
	network *mocks.MockNetworkClient
}

func newNetworkTestCtx(t *testing.T) *networkTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	network := mocks.NewMockNetworkClient(ctrl)
	client.EXPECT().Network().Return(network).AnyTimes()
	return &networkTestCtx{ctrl: ctrl, client: client, network: network}
}

func fakeNetwork(id, name string) *computemodel.Network {
	return &computemodel.Network{ID: id, Name: name}
}

func fakeNetworkPage() *api.Page[computemodel.Network] {
	return &api.Page[computemodel.Network]{
		Count:   1,
		Results: []computemodel.Network{{ID: "net-1", Name: "my-network"}},
	}
}

// ---- compute_network_list ----

func TestNetworkList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeNetworkPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("network unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_list", map[string]any{})
		assertResultError(t, res, err, "network unavailable")
	})
}

// ---- compute_network_get ----

func TestNetworkGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Get(gomock.Any(), "net-abc", gomock.Any()).
			Return(fakeNetwork("net-abc", "test-net"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_get", map[string]any{"id": "net-abc"})
		text := assertResultText(t, res, err)

		var net computemodel.Network
		assertResultJSON(t, text, &net)
		if net.ID != "net-abc" {
			t.Errorf("ID = %q, want %q", net.ID, "net-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_network_create ----

func TestNetworkCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)

		var captured *computemodel.NetworkRequest
		tc.network.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.NetworkRequest) (*computemodel.Network, error) {
				captured = req
				return fakeNetwork("net-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_create", map[string]any{
			"name":      "my-net",
			"block_id":  "block-1",
			"v4_prefix": "10.0.0.0/24",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("NetworkRequest was not captured")
		}
		if captured.Name != "my-net" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-net")
		}
		if captured.Block != "block-1" {
			t.Errorf("Block = %q, want %q", captured.Block, "block-1")
		}
		if captured.V4Prefix == nil || *captured.V4Prefix != "10.0.0.0/24" {
			t.Errorf("V4Prefix = %v, want %q", captured.V4Prefix, "10.0.0.0/24")
		}

		var net computemodel.Network
		assertResultJSON(t, text, &net)
		if net.ID != "net-new" {
			t.Errorf("ID = %q, want %q", net.ID, "net-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_create", map[string]any{
			"name": "x", "block_id": "b",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_network_update ----

func TestNetworkUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Update(gomock.Any(), "net-1", gomock.Any()).
			Return(fakeNetwork("net-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_update", map[string]any{
			"id":          "net-1",
			"description": "new desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Update(gomock.Any(), "net-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_update", map[string]any{
			"id": "net-1",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_network_patch ----

func TestNetworkPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().UpdatePartial(gomock.Any(), "net-2", gomock.Any()).
			Return(fakeNetwork("net-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_patch", map[string]any{
			"id":          "net-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().UpdatePartial(gomock.Any(), "net-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_patch", map[string]any{"id": "net-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_network_delete ----

func TestNetworkDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Delete(gomock.Any(), "net-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_delete", map[string]any{"id": "net-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newNetworkTestCtx(t)
		tc.network.EXPECT().Delete(gomock.Any(), "net-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_network_delete", map[string]any{"id": "net-del"})
		assertResultError(t, res, err, "in use")
	})
}

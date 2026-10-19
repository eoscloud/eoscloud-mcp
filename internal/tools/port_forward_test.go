package tools

import (
	"context"
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// portForwardTestCtx holds the common mocks wired for Port Forward handler tests.
type portForwardTestCtx struct {
	ctrl        *gomock.Controller
	client      *mocks.MockClient
	portForward *mocks.MockPortForwardClient
}

func newPortForwardTestCtx(t *testing.T) *portForwardTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	portForward := mocks.NewMockPortForwardClient(ctrl)
	client.EXPECT().PortForward().Return(portForward).AnyTimes()
	return &portForwardTestCtx{ctrl: ctrl, client: client, portForward: portForward}
}

func fakePortForward(id string) *computemodel.PortForward {
	return &computemodel.PortForward{ID: id}
}

func fakePortForwardPage() *api.Page[computemodel.PortForward] {
	return &api.Page[computemodel.PortForward]{
		Count:   1,
		Results: []computemodel.PortForward{{ID: "pf-1"}},
	}
}

// ---- compute_port_forward_list ----

func TestPortForwardList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakePortForwardPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("pf unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_list", map[string]any{})
		assertResultError(t, res, err, "pf unavailable")
	})
}

// ---- compute_port_forward_get ----

func TestPortForwardGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Get(gomock.Any(), "pf-abc", gomock.Any()).
			Return(fakePortForward("pf-abc"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_get", map[string]any{"id": "pf-abc"})
		text := assertResultText(t, res, err)

		var fwd computemodel.PortForward
		assertResultJSON(t, text, &fwd)
		if fwd.ID != "pf-abc" {
			t.Errorf("ID = %q, want %q", fwd.ID, "pf-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_port_forward_create ----

func TestPortForwardCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)

		var captured *computemodel.PortForwardRequest
		tc.portForward.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.PortForwardRequest) (*computemodel.PortForward, error) {
				captured = req
				return fakePortForward("pf-new"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_create", map[string]any{
			"network_id":  "net-1",
			"listener_id": "pip-1",
			"target":      "10.0.0.5",
			"protocol":    "tcp",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PortForwardRequest was not captured")
		}
		if captured.Network != "net-1" {
			t.Errorf("Network = %q, want %q", captured.Network, "net-1")
		}
		if captured.ListenIP != "pip-1" {
			t.Errorf("ListenIP = %q, want %q", captured.ListenIP, "pip-1")
		}
		ip, ok := captured.Target.PortForwardTarget.(computemodel.PortForwardTargetIP)
		if !ok || ip.IP != "10.0.0.5" {
			t.Errorf("Target = %#v, want IP target 10.0.0.5", captured.Target)
		}
		if string(captured.Protocol) != "tcp" {
			t.Errorf("Protocol = %q, want %q", captured.Protocol, "tcp")
		}

		var fwd computemodel.PortForward
		assertResultJSON(t, text, &fwd)
		if fwd.ID != "pf-new" {
			t.Errorf("ID = %q, want %q", fwd.ID, "pf-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("invalid config"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_create", map[string]any{
			"network_id": "net-1", "listener_id": "pip-1",
			"target": "10.0.0.5", "protocol": "tcp",
		})
		assertResultError(t, res, err, "invalid config")
	})
}

// ---- compute_port_forward_update ----

func TestPortForwardUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)

		var captured *computemodel.PortForwardRequest
		tc.portForward.EXPECT().Update(gomock.Any(), "pf-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, req *computemodel.PortForwardRequest) (*computemodel.PortForward, error) {
				captured = req
				return fakePortForward("pf-1"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_update", map[string]any{
			"id":          "pf-1",
			"network_id":  "net-1",
			"listener_id": "pip-1",
			"protocol":    "udp",
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PortForwardRequest was not captured")
		}
		if captured.ListenIP != "pip-1" {
			t.Errorf("ListenIP = %q, want %q", captured.ListenIP, "pip-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Update(gomock.Any(), "pf-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_update", map[string]any{
			"id": "pf-1", "listener_id": "pip-1", "protocol": "tcp",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_port_forward_patch ----

func TestPortForwardPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)

		var captured *computemodel.PatchedPortForwardRequest
		tc.portForward.EXPECT().UpdatePartial(gomock.Any(), "pf-2", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, req *computemodel.PatchedPortForwardRequest) (*computemodel.PortForward, error) {
				captured = req
				return fakePortForward("pf-2"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_patch", map[string]any{
			"id":          "pf-2",
			"listener_id": "pip-2",
			"description": "patched",
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PatchedPortForwardRequest was not captured")
		}
		if captured.ListenIP != "pip-2" {
			t.Errorf("ListenIP = %q, want %q", captured.ListenIP, "pip-2")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().UpdatePartial(gomock.Any(), "pf-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_patch", map[string]any{"id": "pf-2", "listener_id": "pip-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_port_forward_delete ----

func TestPortForwardDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Delete(gomock.Any(), "pf-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_delete", map[string]any{"id": "pf-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPortForwardTestCtx(t)
		tc.portForward.EXPECT().Delete(gomock.Any(), "pf-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_port_forward_delete", map[string]any{"id": "pf-del"})
		assertResultError(t, res, err, "in use")
	})
}

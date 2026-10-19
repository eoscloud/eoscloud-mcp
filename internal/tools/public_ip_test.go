package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// publicIPTestCtx holds the common mocks wired for Public IP handler tests.
type publicIPTestCtx struct {
	ctrl     *gomock.Controller
	client   *mocks.MockClient
	publicIP *mocks.MockPublicIPClient
}

func newPublicIPTestCtx(t *testing.T) *publicIPTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	publicIP := mocks.NewMockPublicIPClient(ctrl)
	client.EXPECT().PublicIP().Return(publicIP).AnyTimes()
	return &publicIPTestCtx{ctrl: ctrl, client: client, publicIP: publicIP}
}

func fakePublicIP(id string) *computemodel.PublicIP {
	return &computemodel.PublicIP{ID: id}
}

func fakePublicIPPage() *api.Page[computemodel.PublicIP] {
	return &api.Page[computemodel.PublicIP]{
		Count:   1,
		Results: []computemodel.PublicIP{{ID: "pip-1"}},
	}
}

// ---- compute_public_ip_list ----

func TestPublicIPList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakePublicIPPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("ip unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_list", map[string]any{})
		assertResultError(t, res, err, "ip unavailable")
	})
}

// ---- compute_public_ip_get ----

func TestPublicIPGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Get(gomock.Any(), "pip-abc", gomock.Any()).
			Return(fakePublicIP("pip-abc"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_get", map[string]any{"id": "pip-abc"})
		text := assertResultText(t, res, err)

		var pip computemodel.PublicIP
		assertResultJSON(t, text, &pip)
		if pip.ID != "pip-abc" {
			t.Errorf("ID = %q, want %q", pip.ID, "pip-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_public_ip_create ----

func TestPublicIPCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)

		var captured *computemodel.PublicIPRequest
		tc.publicIP.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.PublicIPRequest) (*computemodel.PublicIP, error) {
				captured = req
				return fakePublicIP("pip-new"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_create", map[string]any{
			"network_id": "net-1",
			"ip_family":  float64(4),
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("PublicIPRequest was not captured")
		}
		if captured.Network != "net-1" {
			t.Errorf("Network = %q, want %q", captured.Network, "net-1")
		}
		if int(captured.IPFamily) != 4 {
			t.Errorf("IPFamily = %v, want 4", captured.IPFamily)
		}

		var pip computemodel.PublicIP
		assertResultJSON(t, text, &pip)
		if pip.ID != "pip-new" {
			t.Errorf("ID = %q, want %q", pip.ID, "pip-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_create", map[string]any{
			"network_id": "net-1", "ip_family": float64(4),
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_public_ip_delete ----

func TestPublicIPDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Delete(gomock.Any(), "pip-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_delete", map[string]any{"id": "pip-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Delete(gomock.Any(), "pip-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_delete", map[string]any{"id": "pip-del"})
		assertResultError(t, res, err, "in use")
	})
}

// ---- compute_public_ip_attach ----
// Attach takes id *string and input *PublicIPAttachRequest{VM: string}.

func TestPublicIPAttach(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)

		var capturedID *string
		var capturedReq *computemodel.PublicIPAttachRequest
		tc.publicIP.EXPECT().Attach(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string, req *computemodel.PublicIPAttachRequest) (*computemodel.PublicIP, error) {
				capturedID = id
				capturedReq = req
				return fakePublicIP("pip-1"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_attach", map[string]any{
			"id":    "pip-1",
			"vm_id": "vm-99",
		})
		text := assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "pip-1" {
			t.Errorf("id = %v, want pip-1", capturedID)
		}
		if capturedReq == nil || capturedReq.VM != "vm-99" {
			t.Errorf("VM = %v, want vm-99", capturedReq)
		}

		var pip computemodel.PublicIP
		assertResultJSON(t, text, &pip)
		if pip.ID != "pip-1" {
			t.Errorf("ID = %q, want %q", pip.ID, "pip-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Attach(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("vm not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_attach", map[string]any{
			"id": "pip-1", "vm_id": "bad-vm",
		})
		assertResultError(t, res, err, "vm not found")
	})
}

// ---- compute_public_ip_detach ----
// Detach takes id *string only (no request body).

func TestPublicIPDetach(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)

		var capturedID *string
		tc.publicIP.EXPECT().Detach(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, id *string) (*computemodel.PublicIP, error) {
				capturedID = id
				return fakePublicIP("pip-1"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_detach", map[string]any{
			"id": "pip-1",
		})
		text := assertResultText(t, res, err)

		if capturedID == nil || *capturedID != "pip-1" {
			t.Errorf("id = %v, want pip-1", capturedID)
		}

		var pip computemodel.PublicIP
		assertResultJSON(t, text, &pip)
		if pip.ID != "pip-1" {
			t.Errorf("ID = %q, want %q", pip.ID, "pip-1")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newPublicIPTestCtx(t)
		tc.publicIP.EXPECT().Detach(gomock.Any(), gomock.Any()).Return(nil, errors.New("not attached"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_public_ip_detach", map[string]any{"id": "pip-1"})
		assertResultError(t, res, err, "not attached")
	})
}

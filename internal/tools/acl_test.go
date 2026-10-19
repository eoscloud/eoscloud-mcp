package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// aclTestCtx holds the common mocks wired for ACL handler tests.
type aclTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	acl    *mocks.MockACLClient
}

func newACLTestCtx(t *testing.T) *aclTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	acl := mocks.NewMockACLClient(ctrl)
	client.EXPECT().ACL().Return(acl).AnyTimes()
	return &aclTestCtx{ctrl: ctrl, client: client, acl: acl}
}

func fakeACL(id, name string) *computemodel.ACL {
	return &computemodel.ACL{ID: id, Name: name}
}

func fakeACLPage() *api.Page[computemodel.ACL] {
	return &api.Page[computemodel.ACL]{
		Count:   1,
		Results: []computemodel.ACL{{ID: "acl-1", Name: "my-acl"}},
	}
}

// ---- compute_acl_list ----

func TestACLList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeACLPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("acl unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_list", map[string]any{})
		assertResultError(t, res, err, "acl unavailable")
	})
}

// ---- compute_acl_get ----

func TestACLGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().Get(gomock.Any(), "acl-abc", gomock.Any()).
			Return(fakeACL("acl-abc", "test-acl"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_get", map[string]any{"id": "acl-abc"})
		text := assertResultText(t, res, err)

		var acl computemodel.ACL
		assertResultJSON(t, text, &acl)
		if acl.ID != "acl-abc" {
			t.Errorf("ID = %q, want %q", acl.ID, "acl-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_acl_create ----

func TestACLCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLTestCtx(t)

		var captured *computemodel.ACLRequest
		tc.acl.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.ACLRequest) (*computemodel.ACL, error) {
				captured = req
				return fakeACL("acl-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_create", map[string]any{
			"name":        "my-acl",
			"block_id":    "block-1",
			"description": "test ACL",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("ACLRequest was not captured")
		}
		if captured.Name != "my-acl" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-acl")
		}
		if captured.Block != "block-1" {
			t.Errorf("Block = %q, want %q", captured.Block, "block-1")
		}
		if captured.Description != "test ACL" {
			t.Errorf("Description = %q, want %q", captured.Description, "test ACL")
		}

		var acl computemodel.ACL
		assertResultJSON(t, text, &acl)
		if acl.ID != "acl-new" {
			t.Errorf("ID = %q, want %q", acl.ID, "acl-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_create", map[string]any{
			"name": "x", "block_id": "b",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_acl_patch ----

func TestACLPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().UpdatePartial(gomock.Any(), "acl-2", gomock.Any()).
			Return(fakeACL("acl-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_patch", map[string]any{
			"id":          "acl-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().UpdatePartial(gomock.Any(), "acl-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_patch", map[string]any{
			"id": "acl-2", "description": "x",
		})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_acl_delete ----

func TestACLDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().Delete(gomock.Any(), "acl-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_delete", map[string]any{"id": "acl-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLTestCtx(t)
		tc.acl.EXPECT().Delete(gomock.Any(), "acl-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_delete", map[string]any{"id": "acl-del"})
		assertResultError(t, res, err, "in use")
	})
}

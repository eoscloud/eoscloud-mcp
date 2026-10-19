package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// vmTemplateTestCtx holds the common mocks wired for VM template handler tests.
type vmTemplateTestCtx struct {
	ctrl     *gomock.Controller
	client   *mocks.MockClient
	template *mocks.MockVMTemplateClient
}

func newVMTemplateTestCtx(t *testing.T) *vmTemplateTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	tmpl := mocks.NewMockVMTemplateClient(ctrl)
	client.EXPECT().VMTemplate().Return(tmpl).AnyTimes()
	return &vmTemplateTestCtx{ctrl: ctrl, client: client, template: tmpl}
}

func fakeTemplate(id, name string) *computemodel.Template {
	return &computemodel.Template{ID: id, Name: name}
}

func fakeTemplatePage() *api.Page[computemodel.Template] {
	return &api.Page[computemodel.Template]{
		Count:   1,
		Results: []computemodel.Template{{ID: "tmpl-1", Name: "my-template"}},
	}
}

// ---- compute_vm_template_list ----

func TestVMTemplateList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeTemplatePage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("api unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_list", map[string]any{})
		assertResultError(t, res, err, "api unavailable")
	})
}

// ---- compute_vm_template_get ----

func TestVMTemplateGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Get(gomock.Any(), "tmpl-abc", gomock.Any()).
			Return(fakeTemplate("tmpl-abc", "test-tmpl"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_get", map[string]any{"id": "tmpl-abc"})
		text := assertResultText(t, res, err)

		var tmpl computemodel.Template
		assertResultJSON(t, text, &tmpl)
		if tmpl.ID != "tmpl-abc" {
			t.Errorf("ID = %q, want %q", tmpl.ID, "tmpl-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_vm_template_create ----

func TestVMTemplateCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)

		var captured *computemodel.TemplateRequest
		tc.template.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.TemplateRequest) (*computemodel.Template, error) {
				captured = req
				return fakeTemplate("tmpl-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_create", map[string]any{
			"name":        "my-template",
			"vm_id":       "vm-1",
			"description": "test template",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("TemplateRequest was not captured")
		}
		if captured.Name != "my-template" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-template")
		}
		if captured.VM != "vm-1" {
			t.Errorf("VM = %q, want %q", captured.VM, "vm-1")
		}
		if captured.Description == nil || *captured.Description != "test template" {
			t.Errorf("Description = %v, want %q", captured.Description, "test template")
		}

		var tmpl computemodel.Template
		assertResultJSON(t, text, &tmpl)
		if tmpl.ID != "tmpl-new" {
			t.Errorf("ID = %q, want %q", tmpl.ID, "tmpl-new")
		}
	})

	t.Run("NoDescription", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)

		var captured *computemodel.TemplateRequest
		tc.template.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.TemplateRequest) (*computemodel.Template, error) {
				captured = req
				return fakeTemplate("tmpl-nodesc", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_create", map[string]any{
			"name":  "no-desc",
			"vm_id": "vm-2",
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("TemplateRequest was not captured")
		}
		if captured.Description != nil {
			t.Errorf("Description = %v, want nil", captured.Description)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_create", map[string]any{
			"name": "t", "vm_id": "vm-1",
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_vm_template_update ----

func TestVMTemplateUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Update(gomock.Any(), "tmpl-1", gomock.Any()).
			Return(fakeTemplate("tmpl-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_update", map[string]any{
			"id":   "tmpl-1",
			"name": "new-name",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Update(gomock.Any(), "tmpl-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_update", map[string]any{
			"id": "tmpl-1", "name": "n",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_vm_template_patch ----

func TestVMTemplatePatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().UpdatePartial(gomock.Any(), "tmpl-2", gomock.Any()).
			Return(fakeTemplate("tmpl-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_patch", map[string]any{
			"id":   "tmpl-2",
			"name": "patched-name",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().UpdatePartial(gomock.Any(), "tmpl-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_patch", map[string]any{"id": "tmpl-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_vm_template_delete ----

func TestVMTemplateDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Delete(gomock.Any(), "tmpl-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_delete", map[string]any{"id": "tmpl-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTemplateTestCtx(t)
		tc.template.EXPECT().Delete(gomock.Any(), "tmpl-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_template_delete", map[string]any{"id": "tmpl-del"})
		assertResultError(t, res, err, "in use")
	})
}

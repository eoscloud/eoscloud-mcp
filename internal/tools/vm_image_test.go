package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// vmImageTestCtx holds the common mocks wired for VM image handler tests.
type vmImageTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	image  *mocks.MockVMImageClient
}

func newVMImageTestCtx(t *testing.T) *vmImageTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	image := mocks.NewMockVMImageClient(ctrl)
	client.EXPECT().VMImage().Return(image).AnyTimes()
	return &vmImageTestCtx{ctrl: ctrl, client: client, image: image}
}

func fakeVMImagePage() *api.Page[computemodel.VMImage] {
	return &api.Page[computemodel.VMImage]{
		Count:   2,
		Results: []computemodel.VMImage{{ID: "img-1", Name: "ubuntu-22.04"}, {ID: "img-2", Name: "debian-12"}},
	}
}

// ---- compute_vm_image_list ----

func TestVMImageList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMImageTestCtx(t)
		tc.image.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeVMImagePage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_image_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(2) {
			t.Errorf("count = %v, want 2", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMImageTestCtx(t)
		tc.image.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("api unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_image_list", map[string]any{})
		assertResultError(t, res, err, "api unavailable")
	})

	t.Run("FieldsProjection", func(t *testing.T) {
		tc := newVMImageTestCtx(t)
		tc.image.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeVMImagePage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_image_list", map[string]any{"fields": "id,name"})
		text := assertResultText(t, res, err)

		// Should still be valid JSON after field projection.
		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
	})
}

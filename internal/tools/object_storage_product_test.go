package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// osProductTestCtx holds the common mocks wired for object storage product handler tests.
type osProductTestCtx struct {
	ctrl    *gomock.Controller
	client  *mocks.MockClient
	product *mocks.MockOSProductClient
}

func newOSProductTestCtx(t *testing.T) *osProductTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	product := mocks.NewMockOSProductClient(ctrl)
	client.EXPECT().OSProduct().Return(product).AnyTimes()
	return &osProductTestCtx{ctrl: ctrl, client: client, product: product}
}

func fakeOSProductPage() *api.Page[osmodel.Product] {
	return &api.Page[osmodel.Product]{
		Count:   1,
		Results: []osmodel.Product{{ID: "p-1", Name: "standard"}},
	}
}

// ---- object_storage_product_list ----

func TestOSProductList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newOSProductTestCtx(t)
		tc.product.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeOSProductPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_product_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newOSProductTestCtx(t)
		tc.product.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("product list failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_product_list", map[string]any{})
		assertResultError(t, res, err, "product list failed")
	})
}

// ---- object_storage_product_get ----

func TestOSProductGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newOSProductTestCtx(t)
		tc.product.EXPECT().Get(gomock.Any(), "p-1", gomock.Any()).
			Return(&osmodel.Product{ID: "p-1", Name: "standard"}, nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_product_get", map[string]any{"id": "p-1"})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["id"] != "p-1" {
			t.Errorf("id = %v, want p-1", parsed["id"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newOSProductTestCtx(t)
		tc.product.EXPECT().Get(gomock.Any(), "missing", gomock.Any()).
			Return(nil, errors.New("product not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_product_get", map[string]any{"id": "missing"})
		assertResultError(t, res, err, "product not found")
	})
}

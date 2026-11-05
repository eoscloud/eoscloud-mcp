package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// ---- vm product ----

func TestVMProductList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		products := mocks.NewMockVMProductClient(ctrl)
		client.EXPECT().VMProduct().Return(products).AnyTimes()
		products.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.VMProduct]{
			Count:   1,
			Results: []model.VMProduct{{ID: "p-1", Name: "small", CPUCount: 2, Category: model.VMProductCategoryCPUOptimized}},
		}, nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_product_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
		results, _ := parsed["results"].([]any)
		if len(results) != 1 {
			t.Fatalf("results = %v, want 1 item", parsed["results"])
		}
		if got := results[0].(map[string]any)["category"]; got != "cpu-optimized" {
			t.Errorf("category = %v, want cpu-optimized", got)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		products := mocks.NewMockVMProductClient(ctrl)
		client.EXPECT().VMProduct().Return(products).AnyTimes()
		products.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("product list failed"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_product_list", map[string]any{})
		assertResultError(t, res, err, "product list failed")
	})
}

func TestVMProductGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		products := mocks.NewMockVMProductClient(ctrl)
		client.EXPECT().VMProduct().Return(products).AnyTimes()
		products.EXPECT().Get(gomock.Any(), "p-1", gomock.Any()).
			Return(&model.VMProduct{ID: "p-1", Name: "small"}, nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_product_get", map[string]any{"id": "p-1"})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["id"] != "p-1" {
			t.Errorf("id = %v, want p-1", parsed["id"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		products := mocks.NewMockVMProductClient(ctrl)
		client.EXPECT().VMProduct().Return(products).AnyTimes()
		products.EXPECT().Get(gomock.Any(), "missing", gomock.Any()).
			Return(nil, errors.New("product not found"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_product_get", map[string]any{"id": "missing"})
		assertResultError(t, res, err, "product not found")
	})
}

// ---- volume / public ip / load balancer products ----

func TestVolumeProductListAndGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	products := mocks.NewMockVolumeProductClient(ctrl)
	client.EXPECT().VolumeProduct().Return(products).AnyTimes()
	products.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.VolumeProduct]{
		Count: 1, Results: []model.VolumeProduct{{ID: "vp-1"}},
	}, nil)
	products.EXPECT().Get(gomock.Any(), "vp-1", gomock.Any()).Return(&model.VolumeProduct{ID: "vp-1"}, nil)

	s := newTestServer(t, client)
	res, err := callTool(t, s, "eos_compute_volume_product_list", map[string]any{})
	assertResultText(t, res, err)
	res, err = callTool(t, s, "eos_compute_volume_product_get", map[string]any{"id": "vp-1"})
	assertResultText(t, res, err)
}

func TestPublicIPProductListAndGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	products := mocks.NewMockPublicIPProductClient(ctrl)
	client.EXPECT().PublicIPProduct().Return(products).AnyTimes()
	products.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.PublicIPProduct]{
		Count: 1, Results: []model.PublicIPProduct{{ID: "ip-1"}},
	}, nil)
	products.EXPECT().Get(gomock.Any(), "ip-1", gomock.Any()).Return(&model.PublicIPProduct{ID: "ip-1"}, nil)

	s := newTestServer(t, client)
	res, err := callTool(t, s, "eos_compute_public_ip_product_list", map[string]any{})
	assertResultText(t, res, err)
	res, err = callTool(t, s, "eos_compute_public_ip_product_get", map[string]any{"id": "ip-1"})
	assertResultText(t, res, err)
}

func TestLoadBalancerProductListAndGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	products := mocks.NewMockLoadBalancerProductClient(ctrl)
	client.EXPECT().LoadBalancerProduct().Return(products).AnyTimes()
	products.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.LoadBalancerProduct]{
		Count: 1, Results: []model.LoadBalancerProduct{{ID: "lb-1"}},
	}, nil)
	products.EXPECT().Get(gomock.Any(), "lb-1", gomock.Any()).Return(&model.LoadBalancerProduct{ID: "lb-1"}, nil)

	s := newTestServer(t, client)
	res, err := callTool(t, s, "eos_compute_load_balancer_product_list", map[string]any{})
	assertResultText(t, res, err)
	res, err = callTool(t, s, "eos_compute_load_balancer_product_get", map[string]any{"id": "lb-1"})
	assertResultText(t, res, err)
}

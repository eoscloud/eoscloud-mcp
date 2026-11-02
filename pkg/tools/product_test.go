package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// productTestCtx holds the common mocks wired for compute product handler tests.
type productTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	vm     *mocks.MockVMProductClient
	volume *mocks.MockVolumeProductClient
	ip     *mocks.MockPublicIPProductClient
	lb     *mocks.MockLoadBalancerProductClient
}

func newProductTestCtx(t *testing.T) *productTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	tc := &productTestCtx{
		ctrl:   ctrl,
		client: client,
		vm:     mocks.NewMockVMProductClient(ctrl),
		volume: mocks.NewMockVolumeProductClient(ctrl),
		ip:     mocks.NewMockPublicIPProductClient(ctrl),
		lb:     mocks.NewMockLoadBalancerProductClient(ctrl),
	}
	client.EXPECT().VMProduct().Return(tc.vm).AnyTimes()
	client.EXPECT().VolumeProduct().Return(tc.volume).AnyTimes()
	client.EXPECT().PublicIPProduct().Return(tc.ip).AnyTimes()
	client.EXPECT().LoadBalancerProduct().Return(tc.lb).AnyTimes()
	return tc
}

// productCase describes one compute product kind: its tool prefix and how to
// wire List/Get expectations on the matching mock.
type productCase struct {
	tool       string
	expectList func(tc *productTestCtx, err error)
	expectGet  func(tc *productTestCtx, id string, err error)
}

var productCases = []productCase{
	{
		tool: "eos_compute_vm_product",
		expectList: func(tc *productTestCtx, err error) {
			var page *api.Page[computemodel.VMProduct]
			if err == nil {
				page = &api.Page[computemodel.VMProduct]{Count: 1, Results: []computemodel.VMProduct{{ID: "p-1", CPUCount: 2}}}
			}
			tc.vm.EXPECT().List(gomock.Any(), gomock.Any()).Return(page, err)
		},
		expectGet: func(tc *productTestCtx, id string, err error) {
			var p *computemodel.VMProduct
			if err == nil {
				p = &computemodel.VMProduct{ID: id, CPUCount: 2}
			}
			tc.vm.EXPECT().Get(gomock.Any(), id, gomock.Any()).Return(p, err)
		},
	},
	{
		tool: "eos_compute_volume_product",
		expectList: func(tc *productTestCtx, err error) {
			var page *api.Page[computemodel.VolumeProduct]
			if err == nil {
				page = &api.Page[computemodel.VolumeProduct]{Count: 1, Results: []computemodel.VolumeProduct{{ID: "p-1", IOPSLimit: 1000}}}
			}
			tc.volume.EXPECT().List(gomock.Any(), gomock.Any()).Return(page, err)
		},
		expectGet: func(tc *productTestCtx, id string, err error) {
			var p *computemodel.VolumeProduct
			if err == nil {
				p = &computemodel.VolumeProduct{ID: id, IOPSLimit: 1000}
			}
			tc.volume.EXPECT().Get(gomock.Any(), id, gomock.Any()).Return(p, err)
		},
	},
	{
		tool: "eos_compute_public_ip_product",
		expectList: func(tc *productTestCtx, err error) {
			var page *api.Page[computemodel.PublicIPProduct]
			if err == nil {
				page = &api.Page[computemodel.PublicIPProduct]{Count: 1, Results: []computemodel.PublicIPProduct{{ID: "p-1"}}}
			}
			tc.ip.EXPECT().List(gomock.Any(), gomock.Any()).Return(page, err)
		},
		expectGet: func(tc *productTestCtx, id string, err error) {
			var p *computemodel.PublicIPProduct
			if err == nil {
				p = &computemodel.PublicIPProduct{ID: id}
			}
			tc.ip.EXPECT().Get(gomock.Any(), id, gomock.Any()).Return(p, err)
		},
	},
	{
		tool: "eos_compute_load_balancer_product",
		expectList: func(tc *productTestCtx, err error) {
			var page *api.Page[computemodel.LoadBalancerProduct]
			if err == nil {
				page = &api.Page[computemodel.LoadBalancerProduct]{Count: 1, Results: []computemodel.LoadBalancerProduct{{ID: "p-1"}}}
			}
			tc.lb.EXPECT().List(gomock.Any(), gomock.Any()).Return(page, err)
		},
		expectGet: func(tc *productTestCtx, id string, err error) {
			var p *computemodel.LoadBalancerProduct
			if err == nil {
				p = &computemodel.LoadBalancerProduct{ID: id}
			}
			tc.lb.EXPECT().Get(gomock.Any(), id, gomock.Any()).Return(p, err)
		},
	},
}

// ---- compute_*_product_list ----

func TestComputeProductList(t *testing.T) {
	for _, pc := range productCases {
		t.Run(pc.tool, func(t *testing.T) {
			t.Run("Success", func(t *testing.T) {
				tc := newProductTestCtx(t)
				pc.expectList(tc, nil)

				s := newTestServer(t, tc.client)
				res, err := callTool(t, s, pc.tool+"_list", map[string]any{})
				text := assertResultText(t, res, err)

				var parsed map[string]any
				assertResultJSON(t, text, &parsed)
				if parsed["count"] != float64(1) {
					t.Errorf("count = %v, want 1", parsed["count"])
				}
			})

			t.Run("SDKError", func(t *testing.T) {
				tc := newProductTestCtx(t)
				pc.expectList(tc, errors.New("product list failed"))

				s := newTestServer(t, tc.client)
				res, err := callTool(t, s, pc.tool+"_list", map[string]any{})
				assertResultError(t, res, err, "product list failed")
			})
		})
	}
}

// ---- compute_*_product_get ----

func TestComputeProductGet(t *testing.T) {
	for _, pc := range productCases {
		t.Run(pc.tool, func(t *testing.T) {
			t.Run("Success", func(t *testing.T) {
				tc := newProductTestCtx(t)
				pc.expectGet(tc, "p-1", nil)

				s := newTestServer(t, tc.client)
				res, err := callTool(t, s, pc.tool+"_get", map[string]any{"id": "p-1"})
				text := assertResultText(t, res, err)

				var parsed map[string]any
				assertResultJSON(t, text, &parsed)
				if parsed["id"] != "p-1" {
					t.Errorf("id = %v, want p-1", parsed["id"])
				}
			})

			t.Run("SDKError", func(t *testing.T) {
				tc := newProductTestCtx(t)
				pc.expectGet(tc, "missing", errors.New("product not found"))

				s := newTestServer(t, tc.client)
				res, err := callTool(t, s, pc.tool+"_get", map[string]any{"id": "missing"})
				assertResultError(t, res, err, "product not found")
			})
		})
	}
}

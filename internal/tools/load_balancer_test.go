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

// enableLoadBalancersFeature flips the load-balancers flag on for the test's duration.
func enableLoadBalancersFeature(t *testing.T) {
	t.Helper()
	eosclient.SetupFeatureFlags()
	viper.Set(eosclient.ViperKeyFeatureLoadBalancers, true)
	t.Cleanup(func() { viper.Set(eosclient.ViperKeyFeatureLoadBalancers, false) })
}

// loadBalancerTestCtx holds the common mocks wired for load balancer handler tests.
type loadBalancerTestCtx struct {
	ctrl         *gomock.Controller
	client       *mocks.MockClient
	loadBalancer *mocks.MockLoadBalancerClient
}

func newLoadBalancerTestCtx(t *testing.T) *loadBalancerTestCtx {
	t.Helper()
	enableLoadBalancersFeature(t)
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	loadBalancer := mocks.NewMockLoadBalancerClient(ctrl)
	client.EXPECT().LoadBalancer().Return(loadBalancer).AnyTimes()
	return &loadBalancerTestCtx{ctrl: ctrl, client: client, loadBalancer: loadBalancer}
}

func fakeLoadBalancer(id, name string) *computemodel.LoadBalancer {
	return &computemodel.LoadBalancer{ID: id, Name: name}
}

func fakeLoadBalancerPage() *api.Page[computemodel.LoadBalancer] {
	return &api.Page[computemodel.LoadBalancer]{
		Count:   1,
		Results: []computemodel.LoadBalancer{{ID: "lb-1", Name: "my-lb"}},
	}
}

// ---- compute_load_balancer_list ----

func TestLoadBalancerList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeLoadBalancerPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("load balancers unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_list", map[string]any{})
		assertResultError(t, res, err, "load balancers unavailable")
	})
}

// ---- compute_load_balancer_get ----

func TestLoadBalancerGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Get(gomock.Any(), "lb-abc", gomock.Any()).
			Return(fakeLoadBalancer("lb-abc", "test-lb"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_get", map[string]any{"id": "lb-abc"})
		text := assertResultText(t, res, err)

		var lb computemodel.LoadBalancer
		assertResultJSON(t, text, &lb)
		if lb.ID != "lb-abc" {
			t.Errorf("ID = %q, want %q", lb.ID, "lb-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_load_balancer_create ----

func TestLoadBalancerCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)

		var captured *computemodel.LoadBalancerRequest
		tc.loadBalancer.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.LoadBalancerRequest) (*computemodel.LoadBalancer, error) {
				captured = req
				return fakeLoadBalancer("lb-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_create", map[string]any{
			"name":              "my-lb",
			"protocol":          "tcp",
			"source_ports":      []any{"80"},
			"destination_ports": []any{"8080"},
			"district_id":       "district-1",
			"target_group_id":   "tg-1",
			"ip_family":         4,
			"description":       "a load balancer",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("LoadBalancerRequest was not captured")
		}
		if captured.Name != "my-lb" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-lb")
		}
		if captured.Protocol != computemodel.LoadBalancerProtocolTCP {
			t.Errorf("Protocol = %q, want %q", captured.Protocol, computemodel.LoadBalancerProtocolTCP)
		}
		if len(captured.SourcePorts) != 1 || captured.SourcePorts[0] != "80" {
			t.Errorf("SourcePorts = %v, want [80]", captured.SourcePorts)
		}
		if len(captured.DestinationPorts) != 1 || captured.DestinationPorts[0] != "8080" {
			t.Errorf("DestinationPorts = %v, want [8080]", captured.DestinationPorts)
		}
		if captured.DistrictID != "district-1" {
			t.Errorf("DistrictID = %q, want %q", captured.DistrictID, "district-1")
		}
		if captured.TargetGroupID != "tg-1" {
			t.Errorf("TargetGroupID = %q, want %q", captured.TargetGroupID, "tg-1")
		}
		if captured.IpFamily != computemodel.IpFamily4 {
			t.Errorf("IpFamily = %v, want %v", captured.IpFamily, computemodel.IpFamily4)
		}
		if captured.Description != "a load balancer" {
			t.Errorf("Description = %q, want %q", captured.Description, "a load balancer")
		}

		var lb computemodel.LoadBalancer
		assertResultJSON(t, text, &lb)
		if lb.ID != "lb-new" {
			t.Errorf("ID = %q, want %q", lb.ID, "lb-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_create", map[string]any{
			"name":            "x",
			"protocol":        "udp",
			"source_ports":    []any{"53"},
			"district_id":     "district-1",
			"target_group_id": "tg-1",
			"ip_family":       6,
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_load_balancer_update ----

func TestLoadBalancerUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Update(gomock.Any(), "lb-1", gomock.Any()).
			Return(fakeLoadBalancer("lb-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_update", map[string]any{
			"id":           "lb-1",
			"name":         "updated",
			"protocol":     "tcp",
			"source_ports": []any{"443"},
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Update(gomock.Any(), "lb-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_update", map[string]any{
			"id": "lb-1", "name": "updated", "protocol": "tcp", "source_ports": []any{"443"},
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_load_balancer_patch ----

func TestLoadBalancerPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().UpdatePartial(gomock.Any(), "lb-2", gomock.Any()).
			Return(fakeLoadBalancer("lb-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_patch", map[string]any{
			"id":          "lb-2",
			"description": "patched desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().UpdatePartial(gomock.Any(), "lb-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_patch", map[string]any{"id": "lb-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_load_balancer_delete ----

func TestLoadBalancerDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Delete(gomock.Any(), "lb-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_delete", map[string]any{"id": "lb-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newLoadBalancerTestCtx(t)
		tc.loadBalancer.EXPECT().Delete(gomock.Any(), "lb-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_load_balancer_delete", map[string]any{"id": "lb-del"})
		assertResultError(t, res, err, "in use")
	})
}

// ---- feature flag gating ----

func TestLoadBalancerToolsGatedByFeatureFlag(t *testing.T) {
	t.Run("DisabledByDefault", func(t *testing.T) {
		eosclient.SetupFeatureFlags()
		viper.Set(eosclient.ViperKeyFeatureLoadBalancers, false)
		t.Cleanup(func() { viper.Set(eosclient.ViperKeyFeatureLoadBalancers, false) })

		s := newTestServer(t, nil)
		if s.GetTool("eos_compute_load_balancer_list") != nil {
			t.Error("expected eos_compute_load_balancer_list to be absent when the load-balancers flag is disabled")
		}
	})

	t.Run("EnabledByFlag", func(t *testing.T) {
		enableLoadBalancersFeature(t)

		s := newTestServer(t, nil)
		if s.GetTool("eos_compute_load_balancer_list") == nil {
			t.Error("expected eos_compute_load_balancer_list to be registered when the load-balancers flag is enabled")
		}
	})
}

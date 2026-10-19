package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.uber.org/mock/gomock"
)

func fakeResourceStats() *commonmodel.Statistics {
	return &commonmodel.Statistics{"some_count": 1}
}

// statsResourceCase describes one resource type for the resource-stats switch test.
type statsResourceCase struct {
	resource string
	setup    func(ctrl *gomock.Controller, client *mocks.MockClient) // wires mock expectation
}

func TestComputeResourceStatsSwitch(t *testing.T) {
	t.Run("PerResource", func(t *testing.T) {
		cases := []statsResourceCase{
			{
				resource: "vm",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().VM().Return(m).AnyTimes()
				},
			},
			{
				resource: "network",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockNetworkClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().Network().Return(m).AnyTimes()
				},
			},
			{
				resource: "volume",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVolumeClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().Volume().Return(m).AnyTimes()
				},
			},
			{
				resource: "acl",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockACLClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().ACL().Return(m).AnyTimes()
				},
			},
			{
				resource: "acl_rule",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockACLRuleClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().ACLRule().Return(m).AnyTimes()
				},
			},
			{
				resource: "public_ip",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockPublicIPClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().PublicIP().Return(m).AnyTimes()
				},
			},
			{
				resource: "port_forward",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockPortForwardClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().PortForward().Return(m).AnyTimes()
				},
			},
			{
				resource: "vm_snapshot",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMSnapshotClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().VMSnapshot().Return(m).AnyTimes()
				},
			},
			{
				resource: "vm_template",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMTemplateClient(ctrl)
					m.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(fakeResourceStats(), nil)
					client.EXPECT().VMTemplate().Return(m).AnyTimes()
				},
			},
		}

		for _, tc := range cases {
			t.Run("resource_"+tc.resource, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				client := mocks.NewMockClient(ctrl)
				tc.setup(ctrl, client)

				s := newTestServer(t, client)
				res, err := callTool(t, s, "eos_compute_resource_stats", map[string]any{
					"resource": tc.resource,
					"id":       "res-1",
				})
				assertResultText(t, res, err)
			})
		}
	})

	t.Run("UnknownResource", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		// No resource-level accessor should be called.

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_resource_stats", map[string]any{
			"resource": "unknown_thing",
			"id":       "x",
		})
		assertResultError(t, res, err, "unsupported resource type")
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		vm.EXPECT().Stats(gomock.Any(), gomock.Any()).Return(nil, errors.New("stats unavailable"))
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_resource_stats", map[string]any{
			"resource": "vm",
			"id":       "vm-1",
		})
		assertResultError(t, res, err, "stats unavailable")
	})
}

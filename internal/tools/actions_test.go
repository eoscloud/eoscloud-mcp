package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.uber.org/mock/gomock"
)

func fakeOptions() *commonmodel.ObjectOptionsResponse {
	return &commonmodel.ObjectOptionsResponse{}
}

// actionResourceCase describes one resource type for the actions switch test.
type actionResourceCase struct {
	resource string
	setup    func(ctrl *gomock.Controller, client *mocks.MockClient) // wires mock expectation
}

func TestActionsSwitch(t *testing.T) {
	t.Run("PerResource", func(t *testing.T) {
		cases := []actionResourceCase{
			{
				resource: "vm",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().VM().Return(m).AnyTimes()
				},
			},
			{
				resource: "network",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockNetworkClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().Network().Return(m).AnyTimes()
				},
			},
			{
				resource: "volume",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVolumeClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().Volume().Return(m).AnyTimes()
				},
			},
			{
				resource: "acl",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockACLClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().ACL().Return(m).AnyTimes()
				},
			},
			{
				resource: "acl_rule",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockACLRuleClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().ACLRule().Return(m).AnyTimes()
				},
			},
			{
				resource: "port_forward",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockPortForwardClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().PortForward().Return(m).AnyTimes()
				},
			},
			{
				resource: "public_ip",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockPublicIPClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().PublicIP().Return(m).AnyTimes()
				},
			},
			{
				resource: "vm_snapshot",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMSnapshotClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
					client.EXPECT().VMSnapshot().Return(m).AnyTimes()
				},
			},
			{
				resource: "vm_template",
				setup: func(ctrl *gomock.Controller, client *mocks.MockClient) {
					m := mocks.NewMockVMTemplateClient(ctrl)
					m.EXPECT().Actions(gomock.Any(), "res-1").Return(fakeOptions(), nil)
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
				res, err := callTool(t, s, "eos_compute_actions_list", map[string]any{
					"resource": tc.resource,
					"id":       "res-1",
				})
				// Options response is not nil → should return JSON, not error.
				assertResultText(t, res, err)
			})
		}
	})

	t.Run("UnknownResource", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		// No resource-level accessor should be called.

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_actions_list", map[string]any{
			"resource": "unknown_thing",
			"id":       "x",
		})
		assertResultError(t, res, err, "unsupported resource type")
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		vm.EXPECT().Actions(gomock.Any(), "vm-1").Return(nil, errors.New("actions unavailable"))
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_actions_list", map[string]any{
			"resource": "vm",
			"id":       "vm-1",
		})
		assertResultError(t, res, err, "actions unavailable")
	})

	t.Run("NilResult", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		// Actions returns nil (no actions available).
		vm.EXPECT().Actions(gomock.Any(), "vm-2").Return(nil, nil)
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_actions_list", map[string]any{
			"resource": "vm",
			"id":       "vm-2",
		})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty message for nil actions response")
		}
	})
}

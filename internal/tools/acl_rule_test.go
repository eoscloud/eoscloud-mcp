package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// aclRuleTestCtx holds the common mocks wired for ACL rule handler tests.
type aclRuleTestCtx struct {
	ctrl    *gomock.Controller
	client  *mocks.MockClient
	aclRule *mocks.MockACLRuleClient
}

func newACLRuleTestCtx(t *testing.T) *aclRuleTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	aclRule := mocks.NewMockACLRuleClient(ctrl)
	client.EXPECT().ACLRule().Return(aclRule).AnyTimes()
	return &aclRuleTestCtx{ctrl: ctrl, client: client, aclRule: aclRule}
}

func fakeACLRule(id string) *computemodel.ACLRule {
	return &computemodel.ACLRule{ID: id}
}

func fakeACLRuleListPage() *api.Page[computemodel.ACLRuleList] {
	return &api.Page[computemodel.ACLRuleList]{
		Count:   1,
		Results: []computemodel.ACLRuleList{{ID: "rule-1"}},
	}
}

// ---- compute_acl_rule_list ----

func TestACLRuleList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeACLRuleListPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("rule unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_list", map[string]any{})
		assertResultError(t, res, err, "rule unavailable")
	})
}

// ---- compute_acl_rule_get ----

func TestACLRuleGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().Get(gomock.Any(), "rule-abc", gomock.Any()).
			Return(fakeACLRule("rule-abc"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_get", map[string]any{"id": "rule-abc"})
		text := assertResultText(t, res, err)

		var rule computemodel.ACLRule
		assertResultJSON(t, text, &rule)
		if rule.ID != "rule-abc" {
			t.Errorf("ID = %q, want %q", rule.ID, "rule-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_acl_rule_create ----

func TestACLRuleCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)

		var captured *computemodel.ACLRuleRequest
		tc.aclRule.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.ACLRuleRequest) (*computemodel.ACLRule, error) {
				captured = req
				return fakeACLRule("rule-new"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_create", map[string]any{
			"acl_id":   "acl-1",
			"action":   "allow",
			"protocol": "tcp",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("ACLRuleRequest was not captured")
		}
		if string(captured.Action) != "allow" {
			t.Errorf("Action = %q, want %q", captured.Action, "allow")
		}
		if string(captured.Protocol) != "tcp" {
			t.Errorf("Protocol = %q, want %q", captured.Protocol, "tcp")
		}
		if captured.ACL != "acl-1" {
			t.Errorf("ACL = %q, want %q", captured.ACL, "acl-1")
		}

		var rule computemodel.ACLRule
		assertResultJSON(t, text, &rule)
		if rule.ID != "rule-new" {
			t.Errorf("ID = %q, want %q", rule.ID, "rule-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("invalid rule"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_create", map[string]any{
			"acl_id": "acl-1", "action": "allow",
		})
		assertResultError(t, res, err, "invalid rule")
	})
}

// ---- compute_acl_rule_patch ----

func TestACLRulePatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().UpdatePartial(gomock.Any(), "rule-2", gomock.Any()).
			Return(fakeACLRule("rule-2"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_patch", map[string]any{
			"id":          "rule-2",
			"description": "updated desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().UpdatePartial(gomock.Any(), "rule-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_patch", map[string]any{"id": "rule-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_acl_rule_delete ----

func TestACLRuleDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().Delete(gomock.Any(), "rule-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_delete", map[string]any{"id": "rule-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newACLRuleTestCtx(t)
		tc.aclRule.EXPECT().Delete(gomock.Any(), "rule-del").Return(errors.New("rule in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_acl_rule_delete", map[string]any{"id": "rule-del"})
		assertResultError(t, res, err, "rule in use")
	})
}

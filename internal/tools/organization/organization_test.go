package organization

import (
	"errors"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/testsupport"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

func newTestServer(t *testing.T, client *mocks.MockClient) *server.MCPServer {
	return testsupport.NewServer(t, func(s *server.MCPServer) {
		RegisterOrganizationTools(s, client)
		RegisterRealmTools(s, client)
		RegisterMemberTools(s, client)
		RegisterRoleTools(s, client)
		RegisterInvitationTools(s, client)
		RegisterClientCredentialTools(s, client)
	})
}

func TestOrganizationList(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	org := mocks.NewMockOrganizationClient(ctrl)

	client.EXPECT().Organization().Return(org).AnyTimes()
	org.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.Organization]{
		Count:   1,
		Results: []model.Organization{{ID: "org-1", Name: "Acme"}},
	}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_organization_list", map[string]any{})
	text := testsupport.AssertResultText(t, res, err)

	var parsed map[string]any
	testsupport.AssertResultJSON(t, text, &parsed)
	if parsed["count"] != float64(1) {
		t.Errorf("count = %v, want 1", parsed["count"])
	}
}

func TestOrganizationStats(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	org := mocks.NewMockOrganizationClient(ctrl)

	client.EXPECT().Organization().Return(org).AnyTimes()
	org.EXPECT().Stats(gomock.Any(), "org-1").Return(nil, errors.New("not found"))

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_organization_stats", map[string]any{"id": "org-1"})
	testsupport.AssertResultError(t, res, err, "not found")
}

func TestRealmSuspend(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	realm := mocks.NewMockRealmClient(ctrl)

	client.EXPECT().Realm().Return(realm).AnyTimes()
	realm.EXPECT().Suspend(gomock.Any(), "realm-1").Return(nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_realm_suspend", map[string]any{"id": "realm-1"})
	testsupport.AssertResultText(t, res, err)
}

func TestMemberCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	member := mocks.NewMockMemberClient(ctrl)

	client.EXPECT().Member().Return(member).AnyTimes()
	member.EXPECT().Create(gomock.Any(), &model.MemberRequest{
		RealmID:    "realm-1",
		IdentityID: "identity-1",
		Roles:      []string{"admin"},
	}).Return(&model.Member{ID: "member-1"}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_member_create", map[string]any{
		"realm_id":    "realm-1",
		"identity_id": "identity-1",
		"roles":       []any{"admin"},
	})
	testsupport.AssertResultText(t, res, err)
}

func TestRoleList(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	role := mocks.NewMockRoleClient(ctrl)

	client.EXPECT().Role().Return(role).AnyTimes()
	role.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.Role]{
		Count:   1,
		Results: []model.Role{{Role: "admin", Title: "Administrator"}},
	}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_role_list", map[string]any{})
	testsupport.AssertResultText(t, res, err)
}

func TestInvitationCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	inv := mocks.NewMockInvitationClient(ctrl)

	client.EXPECT().Invitation().Return(inv).AnyTimes()
	inv.EXPECT().Create(gomock.Any(), gomock.Any()).Return(&model.Invitation{ID: "inv-1"}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_invitation_create", map[string]any{
		"email":           "user@example.com",
		"organization_id": "org-1",
	})
	testsupport.AssertResultText(t, res, err)
}

func TestClientCredentialPatch(t *testing.T) {
	t.Run("RolesOmitted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		cred := mocks.NewMockClientCredentialClient(ctrl)

		client.EXPECT().ClientCredential().Return(cred).AnyTimes()
		name := "new-name"
		cred.EXPECT().UpdatePartial(gomock.Any(), "cred-1", &model.PatchedClientCredentialRequest{
			Name: &name,
		}).Return(&model.ClientCredential{ID: "cred-1"}, nil)

		s := newTestServer(t, client)
		res, err := testsupport.CallTool(t, s, "eos_client_credential_patch", map[string]any{
			"id":   "cred-1",
			"name": "new-name",
		})
		testsupport.AssertResultText(t, res, err)
	})

	t.Run("RolesCleared", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		cred := mocks.NewMockClientCredentialClient(ctrl)

		client.EXPECT().ClientCredential().Return(cred).AnyTimes()
		emptyRoles := []string{}
		cred.EXPECT().UpdatePartial(gomock.Any(), "cred-1", &model.PatchedClientCredentialRequest{
			Roles: &emptyRoles,
		}).Return(&model.ClientCredential{ID: "cred-1"}, nil)

		s := newTestServer(t, client)
		res, err := testsupport.CallTool(t, s, "eos_client_credential_patch", map[string]any{
			"id":    "cred-1",
			"roles": []any{},
		})
		testsupport.AssertResultText(t, res, err)
	})

	t.Run("RolesSet", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		cred := mocks.NewMockClientCredentialClient(ctrl)

		client.EXPECT().ClientCredential().Return(cred).AnyTimes()
		roles := []string{"admin"}
		cred.EXPECT().UpdatePartial(gomock.Any(), "cred-1", &model.PatchedClientCredentialRequest{
			Roles: &roles,
		}).Return(&model.ClientCredential{ID: "cred-1"}, nil)

		s := newTestServer(t, client)
		res, err := testsupport.CallTool(t, s, "eos_client_credential_patch", map[string]any{
			"id":    "cred-1",
			"roles": []any{"admin"},
		})
		testsupport.AssertResultText(t, res, err)
	})
}

func TestClientCredentialDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	cred := mocks.NewMockClientCredentialClient(ctrl)

	client.EXPECT().ClientCredential().Return(cred).AnyTimes()
	cred.EXPECT().Delete(gomock.Any(), "cred-1").Return(nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_client_credential_delete", map[string]any{"id": "cred-1"})
	testsupport.AssertResultText(t, res, err)
}

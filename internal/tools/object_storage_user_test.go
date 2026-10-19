package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// userTestCtx holds the common mocks wired for object storage user handler tests.
type userTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	user   *mocks.MockOSUserClient
}

func newUserTestCtx(t *testing.T) *userTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	user := mocks.NewMockOSUserClient(ctrl)
	client.EXPECT().OSUser().Return(user).AnyTimes()
	return &userTestCtx{ctrl: ctrl, client: client, user: user}
}

func fakeUser(id string) *osmodel.User {
	return &osmodel.User{ID: id, Name: "test-user"}
}

func fakeUserPage() *api.Page[osmodel.User] {
	return &api.Page[osmodel.User]{Count: 1, Results: []osmodel.User{{ID: "u-1", Name: "user-one"}}}
}

// ---- object_storage_user_list ----

func TestOSUserList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeUserPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("storage down"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_list", map[string]any{})
		assertResultError(t, res, err, "storage down")
	})
}

// ---- object_storage_user_get ----

func TestOSUserGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Get(gomock.Any(), "u-get", gomock.Any()).Return(fakeUser("u-get"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_get", map[string]any{"id": "u-get"})
		text := assertResultText(t, res, err)

		var u osmodel.User
		assertResultJSON(t, text, &u)
		if u.ID != "u-get" {
			t.Errorf("ID = %q, want %q", u.ID, "u-get")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- object_storage_user_create ----

func TestOSUserCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)

		var captured *osmodel.UserRequest
		tc.user.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *osmodel.UserRequest) (*osmodel.User, error) {
				captured = req
				return fakeUser("u-new"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_create", map[string]any{
			"name":        "my-account",
			"description": "a test account",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("UserRequest was not captured")
		}
		if captured.Name != "my-account" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-account")
		}
		if captured.Description == nil || *captured.Description != "a test account" {
			t.Errorf("Description = %v, want %q", captured.Description, "a test account")
		}

		var u osmodel.User
		assertResultJSON(t, text, &u)
		if u.ID != "u-new" {
			t.Errorf("ID = %q, want %q", u.ID, "u-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_create", map[string]any{"name": "x"})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- object_storage_user_patch ----

func TestOSUserPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().UpdatePartial(gomock.Any(), "u-patch", gomock.Any()).
			Return(fakeUser("u-patch"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_patch", map[string]any{
			"id":          "u-patch",
			"description": "new desc",
		})
		text := assertResultText(t, res, err)

		var u osmodel.User
		assertResultJSON(t, text, &u)
		if u.ID != "u-patch" {
			t.Errorf("ID = %q, want %q", u.ID, "u-patch")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().UpdatePartial(gomock.Any(), "u-patch", gomock.Any()).
			Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_patch", map[string]any{
			"id":          "u-patch",
			"description": "new desc",
		})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- object_storage_user_reset ----

func TestOSUserReset(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)
		idPtr := "u-reset"
		tc.user.EXPECT().Reset(gomock.Any(), &idPtr).Return(fakeUser("u-reset"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_reset", map[string]any{"id": "u-reset"})
		text := assertResultText(t, res, err)

		var u osmodel.User
		assertResultJSON(t, text, &u)
		if u.ID != "u-reset" {
			t.Errorf("ID = %q, want %q", u.ID, "u-reset")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Reset(gomock.Any(), gomock.Any()).Return(nil, errors.New("reset failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_reset", map[string]any{"id": "u-reset"})
		assertResultError(t, res, err, "reset failed")
	})
}

// ---- object_storage_user_delete ----

func TestOSUserDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Delete(gomock.Any(), "u-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_delete", map[string]any{"id": "u-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newUserTestCtx(t)
		tc.user.EXPECT().Delete(gomock.Any(), "u-del").Return(errors.New("in use"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_user_delete", map[string]any{"id": "u-del"})
		assertResultError(t, res, err, "in use")
	})
}

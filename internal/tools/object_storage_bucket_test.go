package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// statsTestCtx holds the common mocks wired for object_storage_stats handler tests.
type statsTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
}

func newStatsTestCtx(t *testing.T) *statsTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	return &statsTestCtx{ctrl: ctrl, client: client}
}

func fakeRealmStats() *commonmodel.Statistics {
	return &commonmodel.Statistics{
		"users_total_count":   2,
		"buckets_total_count": 5,
	}
}

// bucketTestCtx holds the common mocks wired for bucket handler tests.
type bucketTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	bucket *mocks.MockOSBucketClient
}

func newBucketTestCtx(t *testing.T) *bucketTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	bucket := mocks.NewMockOSBucketClient(ctrl)
	client.EXPECT().OSBucket().Return(bucket).AnyTimes()
	return &bucketTestCtx{ctrl: ctrl, client: client, bucket: bucket}
}

func fakeBucket(id string) *osmodel.Bucket {
	return &osmodel.Bucket{ID: id, Name: "test-bucket"}
}

func fakeBucketPage() *api.Page[osmodel.Bucket] {
	return &api.Page[osmodel.Bucket]{Count: 1, Results: []osmodel.Bucket{{ID: "b-1", Name: "bucket-one"}}}
}

// ---- object_storage_bucket_list ----

func TestOSBucketList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeBucketPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("storage down"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_list", map[string]any{})
		assertResultError(t, res, err, "storage down")
	})
}

// ---- object_storage_bucket_get ----

func TestOSBucketGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().Get(gomock.Any(), "b-get", gomock.Any()).Return(fakeBucket("b-get"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_get", map[string]any{"id": "b-get"})
		text := assertResultText(t, res, err)

		var b osmodel.Bucket
		assertResultJSON(t, text, &b)
		if b.ID != "b-get" {
			t.Errorf("ID = %q, want %q", b.ID, "b-get")
		}
	})
}

// ---- object_storage_bucket_grow (pointer-id quirk) ----

func TestOSBucketGrow(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newBucketTestCtx(t)

		// Verify the id argument is *string dereferences to "b-grow".
		tc.bucket.EXPECT().Grow(gomock.Any(), ptrStr("b-grow"), gomock.Any()).Return(nil, nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_grow", map[string]any{
			"id": "b-grow", "quota": float64(2_000_000_000),
		})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().Grow(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("quota violation"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_grow", map[string]any{
			"id": "b-grow", "quota": float64(1),
		})
		assertResultError(t, res, err, "quota violation")
	})
}

// ---- object_storage_bucket_recover_policy (pointer-id quirk) ----

func TestOSBucketRecoverPolicy(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newBucketTestCtx(t)

		// Verify the id argument is *string dereferences to "b-rp".
		tc.bucket.EXPECT().RecoverPolicy(gomock.Any(), ptrStr("b-rp")).Return(nil, nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_recover_policy", map[string]any{"id": "b-rp"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().RecoverPolicy(gomock.Any(), gomock.Any()).Return(nil, errors.New("policy locked"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_recover_policy", map[string]any{"id": "b-rp"})
		assertResultError(t, res, err, "policy locked")
	})
}

// ---- object_storage_bucket_delete ----

func TestOSBucketDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().Delete(gomock.Any(), "b-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_delete", map[string]any{"id": "b-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})
}

// ---- object_storage_bucket_create ----

func TestOSBucketCreate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newBucketTestCtx(t)

		var captured *osmodel.BucketRequest
		tc.bucket.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *osmodel.BucketRequest) (*osmodel.Bucket, error) {
				captured = req
				return fakeBucket("b-new"), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_create", map[string]any{
			"name":        "my-bucket",
			"quota":       float64(1_000_000_000),
			"description": "a test bucket",
		})
		text := assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("BucketRequest was not captured")
		}
		if captured.Name != "my-bucket" {
			t.Errorf("Name = %q, want %q", captured.Name, "my-bucket")
		}
		if captured.Quota != 1_000_000_000 {
			t.Errorf("Quota = %d, want 1000000000", captured.Quota)
		}
		if captured.Description == nil || *captured.Description != "a test bucket" {
			t.Errorf("Description = %v, want %q", captured.Description, "a test bucket")
		}

		var b osmodel.Bucket
		assertResultJSON(t, text, &b)
		if b.ID != "b-new" {
			t.Errorf("ID = %q, want %q", b.ID, "b-new")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_create", map[string]any{
			"name": "x", "quota": float64(1),
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- object_storage_bucket_patch ----

func TestOSBucketPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().UpdatePartial(gomock.Any(), "b-patch", gomock.Any()).
			Return(fakeBucket("b-patch"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_patch", map[string]any{
			"id":          "b-patch",
			"description": "updated desc",
		})
		text := assertResultText(t, res, err)

		var b osmodel.Bucket
		assertResultJSON(t, text, &b)
		if b.ID != "b-patch" {
			t.Errorf("ID = %q, want %q", b.ID, "b-patch")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newBucketTestCtx(t)
		tc.bucket.EXPECT().UpdatePartial(gomock.Any(), "b-patch", gomock.Any()).
			Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_bucket_patch", map[string]any{
			"id": "b-patch",
		})
		assertResultError(t, res, err, "patch failed")
	})
}

func convertFloat64(t *testing.T, raw interface{}) int {
	f, ok := raw.(float64)
	if !ok {
		t.Fatalf("users_total_count: expected float64, got %T", raw)
	}
	return int(f)
}

// ---- object_storage_stats ----

func TestObjectStorageRealmStats(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newStatsTestCtx(t)
		tc.client.EXPECT().ObjectStorageRealmStats(gomock.Any()).Return(fakeRealmStats(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_stats", map[string]any{})
		text := assertResultText(t, res, err)

		var stats commonmodel.Statistics
		assertResultJSON(t, text, &stats)
		usersTotalCount, ok := stats["users_total_count"]
		if !ok {
			t.Fatal("users_total_count not found")
		}

		if convertFloat64(t, usersTotalCount) != 2 {
			t.Errorf("users_total_count = %d, want 2", usersTotalCount)
		}

		bucketsTotalCount, ok := stats["buckets_total_count"]
		if !ok {
			t.Fatal("buckets_total_count not found")
		}
		if convertFloat64(t, bucketsTotalCount) != 5 {
			t.Errorf("buckets_total_count = %d, want 5", bucketsTotalCount)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newStatsTestCtx(t)
		tc.client.EXPECT().ObjectStorageRealmStats(gomock.Any()).Return(nil, errors.New("stats unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_stats", map[string]any{})
		assertResultError(t, res, err, "stats unavailable")
	})
}

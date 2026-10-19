package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

func fakeComputeDistrictPage() *api.Page[computemodel.District] {
	return &api.Page[computemodel.District]{
		Count: 2,
		Results: []computemodel.District{
			{ID: "dst-1", RegionID: "eu-1", DataCenter: 1, Slug: "eu-1-a"},
			{ID: "dst-2", RegionID: "eu-1", DataCenter: 2, Slug: "eu-1-b"},
		},
	}
}

func TestDistrictList(t *testing.T) {
	t.Run("HappyPath", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		district := mocks.NewMockDistrictClient(ctrl)

		client.EXPECT().District().Return(district).AnyTimes()
		district.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeComputeDistrictPage(), nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_district_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)

		if parsed["count"] != float64(2) {
			t.Errorf("count = %v, want 2", parsed["count"])
		}
		results, ok := parsed["results"].([]any)
		if !ok || len(results) != 2 {
			t.Errorf("results len = %d, want 2", len(results))
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		district := mocks.NewMockDistrictClient(ctrl)

		client.EXPECT().District().Return(district).AnyTimes()
		district.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("zone unreachable"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_district_list", map[string]any{})
		assertResultError(t, res, err, "zone unreachable")
	})

	t.Run("WithFields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		district := mocks.NewMockDistrictClient(ctrl)

		client.EXPECT().District().Return(district).AnyTimes()
		district.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeComputeDistrictPage(), nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_district_list", map[string]any{"fields": "id"})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)

		results, ok := parsed["results"].([]any)
		if !ok {
			t.Fatal("results not found")
		}
		for i, item := range results {
			obj, ok := item.(map[string]any)
			if !ok {
				t.Fatalf("results[%d] is not a map", i)
			}
			if _, has := obj["slug"]; has {
				t.Errorf("results[%d] should not have 'slug' when fields=id", i)
			}
			if _, has := obj["id"]; !has {
				t.Errorf("results[%d] should have 'id'", i)
			}
		}
	})
}

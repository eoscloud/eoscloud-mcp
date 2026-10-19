package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// districtTestCtx holds the common mocks wired for object storage district handler tests.
type districtTestCtx struct {
	ctrl     *gomock.Controller
	client   *mocks.MockClient
	district *mocks.MockOSDistrictClient
}

func newDistrictTestCtx(t *testing.T) *districtTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	district := mocks.NewMockOSDistrictClient(ctrl)
	client.EXPECT().OSDistrict().Return(district).AnyTimes()
	return &districtTestCtx{ctrl: ctrl, client: client, district: district}
}

func fakeDistrictPage() *api.Page[osmodel.District] {
	return &api.Page[osmodel.District]{
		Count:   1,
		Results: []osmodel.District{{ID: "d-1", Slug: "district-one"}},
	}
}

// ---- object_storage_district_list ----

func TestOSDistrictList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newDistrictTestCtx(t)
		tc.district.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeDistrictPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_district_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newDistrictTestCtx(t)
		tc.district.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("district unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_object_storage_district_list", map[string]any{})
		assertResultError(t, res, err, "district unavailable")
	})
}

package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.uber.org/mock/gomock"
)

func fakeComputeStats() *commonmodel.Statistics {
	return &commonmodel.Statistics{
		"vms_total_count":      5,
		"volumes_total_count":  10,
		"networks_total_count": 8,
	}
}

func TestComputeRealmStats(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		client.EXPECT().ComputeRealmStats(gomock.Any()).Return(fakeComputeStats(), nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_stats", map[string]any{})
		text := assertResultText(t, res, err)

		var stats commonmodel.Statistics
		assertResultJSON(t, text, &stats)
		vmsTotalCount, ok := stats["vms_total_count"]
		if !ok {
			t.Fatal("vms_total_count not found")
		}
		if convertFloat64(t, vmsTotalCount) != 5 {
			t.Errorf("vms_total_count = %d, want 5", vmsTotalCount)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		client.EXPECT().ComputeRealmStats(gomock.Any()).Return(nil, errors.New("stats unavailable"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_stats", map[string]any{})
		assertResultError(t, res, err, "stats unavailable")
	})
}

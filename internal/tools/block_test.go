package tools

import (
	"errors"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

func fakeBlockPage() *api.Page[computemodel.Block] {
	return &api.Page[computemodel.Block]{
		Count:   2,
		Results: []computemodel.Block{{ID: "blk-1", Name: "EU-1"}, {ID: "blk-2", Name: "EU-2"}},
	}
}

func TestBlockList(t *testing.T) {
	t.Run("HappyPath", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		block := mocks.NewMockBlockClient(ctrl)

		client.EXPECT().Block().Return(block).AnyTimes()
		block.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeBlockPage(), nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_block_list", map[string]any{})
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
		block := mocks.NewMockBlockClient(ctrl)

		client.EXPECT().Block().Return(block).AnyTimes()
		block.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("zone unreachable"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_block_list", map[string]any{})
		assertResultError(t, res, err, "zone unreachable")
	})

	t.Run("WithFields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		block := mocks.NewMockBlockClient(ctrl)

		client.EXPECT().Block().Return(block).AnyTimes()
		block.EXPECT().List(gomock.Any(), gomock.Any()).Return(fakeBlockPage(), nil)

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_block_list", map[string]any{"fields": "id"})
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
			if _, has := obj["name"]; has {
				t.Errorf("results[%d] should not have 'name' when fields=id", i)
			}
			if _, has := obj["id"]; !has {
				t.Errorf("results[%d] should have 'id'", i)
			}
		}
	})
}

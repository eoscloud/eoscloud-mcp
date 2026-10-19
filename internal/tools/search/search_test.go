package search

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/testsupport"
	"go.eoscloud.io/go-eoscloud/eoscloud/search"
	"go.uber.org/mock/gomock"
)

func TestSearch(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	searchClient := mocks.NewMockSearchClient(ctrl)

	client.EXPECT().Search().Return(searchClient).AnyTimes()
	searchClient.EXPECT().Search(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ any, q *search.Query) (*search.Response, error) {
			if q.Q != "vm-1" {
				t.Errorf("query = %q, want vm-1", q.Q)
			}
			return &search.Response{Query: q.Q, EstimatedTotalHits: 1}, nil
		},
	)

	s := testsupport.NewServer(t, func(s *server.MCPServer) { RegisterSearchTools(s, client) })
	res, err := testsupport.CallTool(t, s, "eos_search", map[string]any{"q": "vm-1"})
	text := testsupport.AssertResultText(t, res, err)

	var parsed map[string]any
	testsupport.AssertResultJSON(t, text, &parsed)
	if parsed["query"] != "vm-1" {
		t.Errorf("query = %v, want vm-1", parsed["query"])
	}
}

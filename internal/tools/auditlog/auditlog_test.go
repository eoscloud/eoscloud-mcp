package auditlog

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/testsupport"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

func newTestServer(t *testing.T, client *mocks.MockClient) *server.MCPServer {
	return testsupport.NewServer(t, func(s *server.MCPServer) { RegisterAuditlogTools(s, client) })
}

func TestAuditlogList(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	al := mocks.NewMockAuditlogClient(ctrl)

	client.EXPECT().Auditlog().Return(al).AnyTimes()
	al.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[auditlog.Entry]{
		Count:   1,
		Results: []auditlog.Entry{{ID: "log-1", Type: "vm.create"}},
	}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_auditlog_list", map[string]any{})
	text := testsupport.AssertResultText(t, res, err)

	var parsed map[string]any
	testsupport.AssertResultJSON(t, text, &parsed)
	if parsed["count"] != float64(1) {
		t.Errorf("count = %v, want 1", parsed["count"])
	}
}

func TestAuditlogGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	al := mocks.NewMockAuditlogClient(ctrl)

	client.EXPECT().Auditlog().Return(al).AnyTimes()
	al.EXPECT().Get(gomock.Any(), "log-1").Return(&auditlog.Entry{ID: "log-1"}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_auditlog_get", map[string]any{"id": "log-1"})
	testsupport.AssertResultText(t, res, err)
}

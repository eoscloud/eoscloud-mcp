package billing

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/testsupport"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

func newTestServer(t *testing.T, client *mocks.MockClient) *server.MCPServer {
	return testsupport.NewServer(t, func(s *server.MCPServer) {
		RegisterBillingAccountTools(s, client)
		RegisterInvoiceTools(s, client)
		RegisterInvoiceItemTools(s, client)
		RegisterInvoicePositionTools(s, client)
		RegisterCurrencyTools(s, client)
	})
}

func TestBillingAccountGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	acc := mocks.NewMockBillingAccountClient(ctrl)

	client.EXPECT().BillingAccount().Return(acc).AnyTimes()
	acc.EXPECT().Get(gomock.Any(), "acc-1", gomock.Any()).Return(&model.BillingAccountItem{ID: "acc-1"}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_billing_account_get", map[string]any{"id": "acc-1"})
	testsupport.AssertResultText(t, res, err)
}

func TestInvoiceList(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	inv := mocks.NewMockInvoiceClient(ctrl)

	client.EXPECT().Invoice().Return(inv).AnyTimes()
	inv.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.Invoice]{
		Count:   1,
		Results: []model.Invoice{{ID: "inv-1"}},
	}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_invoice_list", map[string]any{})
	text := testsupport.AssertResultText(t, res, err)

	var parsed map[string]any
	testsupport.AssertResultJSON(t, text, &parsed)
	if parsed["count"] != float64(1) {
		t.Errorf("count = %v, want 1", parsed["count"])
	}
}

func TestCurrencyList(t *testing.T) {
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	cur := mocks.NewMockCurrencyClient(ctrl)

	client.EXPECT().Currency().Return(cur).AnyTimes()
	cur.EXPECT().List(gomock.Any(), gomock.Any()).Return(&api.Page[model.Currency]{
		Count:   1,
		Results: []model.Currency{{Currency: "EUR"}},
	}, nil)

	s := newTestServer(t, client)
	res, err := testsupport.CallTool(t, s, "eos_currency_list", map[string]any{})
	testsupport.AssertResultText(t, res, err)
}

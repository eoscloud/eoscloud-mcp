package toolutil

import (
	"net/url"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestParseListValuesSendsUnderscorePagination(t *testing.T) {
	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"filter": "status=active", "page": float64(3), "page_size": float64(10)}

	got := ParseListValues(req)

	want := url.Values{"status": {"active"}, "_page": {"3"}, "_page_size": {"10"}}
	if got.Encode() != want.Encode() {
		t.Fatalf("ParseListValues() = %q; want %q", got.Encode(), want.Encode())
	}
}

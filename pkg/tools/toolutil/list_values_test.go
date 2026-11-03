package toolutil

import (
	"net/url"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestParseListValuesSendsUnderscorePagination(t *testing.T) {
	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"filter": "status=active", "page": float64(3), "page_size": float64(10)}

	got, err := ParseListValues(req)
	if err != nil {
		t.Fatal(err)
	}

	want := url.Values{"status": {"active"}, "_page": {"3"}, "_page_size": {"10"}}
	if got.Encode() != want.Encode() {
		t.Fatalf("ParseListValues() = %q; want %q", got.Encode(), want.Encode())
	}
}

func TestParseListValuesRejectsInvalidKeys(t *testing.T) {
	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"filter": "_page_size=100000"}
	if _, err := ParseListValues(req); err == nil {
		t.Fatal("expected error for key with leading underscore")
	}
}

func TestParseListValuesCapsPageSize(t *testing.T) {
	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"page_size": float64(100000)}
	got, err := ParseListValues(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("_page_size") != "1000" {
		t.Fatalf("_page_size = %q; want 1000", got.Get("_page_size"))
	}
}

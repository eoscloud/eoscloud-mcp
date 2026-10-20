package toolutil

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestParseUint(t *testing.T) {
	req := func(args map[string]any) mcp.CallToolRequest {
		var r mcp.CallToolRequest
		r.Params.Arguments = args
		return r
	}

	if v, err := ParseUint(req(map[string]any{"page": float64(3)}), "page"); err != nil || v != 3 {
		t.Fatalf("ParseUint(3) = %d, %v; want 3, nil", v, err)
	}
	if v, err := ParseUint(req(map[string]any{}), "page"); err != nil || v != 0 {
		t.Fatalf("ParseUint(unset) = %d, %v; want 0, nil", v, err)
	}
	if _, err := ParseUint(req(map[string]any{"page": float64(-1)}), "page"); err == nil {
		t.Fatal("ParseUint(-1) returned no error")
	}
}

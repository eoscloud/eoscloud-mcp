package authtools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

// newTestServer builds a minimal MCP server with the auth tools registered.
// The client parameter is kept so the moved tests compile unchanged; the
// auth tools never use it.
func newTestServer(t *testing.T, _ sdk.Client) *server.MCPServer {
	t.Helper()
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	Register(s)
	return s
}

// callTool looks up a registered handler by name, constructs a CallToolRequest
// with the given args, and invokes it synchronously.
func callTool(t *testing.T, s *server.MCPServer, name string, args map[string]any) (*mcp.CallToolResult, error) {
	t.Helper()
	st := s.GetTool(name)
	if st == nil {
		t.Fatalf("tool %q not registered", name)
	}
	var req mcp.CallToolRequest
	req.Params.Name = name
	req.Params.Arguments = args
	return st.Handler(context.Background(), req)
}

// assertResultText asserts the result is non-nil, not an error, and contains
// a single TextContent item. It returns the text for further assertions.
func assertResultText(t *testing.T, res *mcp.CallToolResult, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("handler returned unexpected error: %v", err)
	}
	if res == nil {
		t.Fatal("handler returned nil result")
	}
	if res.IsError {
		t.Fatalf("expected success result, got error: %v", res.Content)
	}
	if len(res.Content) == 0 {
		t.Fatal("result has no content")
	}
	tc, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

// assertResultError asserts the result is an error result and that the error
// text contains the given substring.
func assertResultError(t *testing.T, res *mcp.CallToolResult, err error, contains string) {
	t.Helper()
	if err != nil {
		t.Fatalf("handler returned unexpected Go error: %v", err)
	}
	if res == nil {
		t.Fatal("handler returned nil result")
	}
	if !res.IsError {
		t.Fatalf("expected error result, got success: %v", res.Content)
	}
	if len(res.Content) == 0 {
		t.Fatal("error result has no content")
	}
	tc, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	if contains != "" && !strings.Contains(tc.Text, contains) {
		t.Errorf("error text %q does not contain %q", tc.Text, contains)
	}
}

// assertResultJSON asserts the text is valid JSON and unmarshals it into v.
func assertResultJSON(t *testing.T, text string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("result is not valid JSON: %v\ntext: %s", err, text)
	}
}

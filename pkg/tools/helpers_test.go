package tools

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

// ---- jsonResult ----

func TestJsonResult(t *testing.T) {
	type tc struct {
		name    string
		input   any
		wantErr bool
		checkFn func(t *testing.T, res *mcp.CallToolResult)
	}

	tests := []tc{
		{
			name:    "simple_map_marshals_to_indented_json",
			input:   map[string]any{"key": "value"},
			wantErr: false,
			checkFn: func(t *testing.T, res *mcp.CallToolResult) {
				require.NotNil(t, res, "expected non-nil result")
				assert.False(t, res.IsError, "expected IsError=false")
				require.NotEmpty(t, res.Content, "expected at least one content item")
				tc, ok := res.Content[0].(mcp.TextContent)
				require.True(t, ok, "expected TextContent, got %T", res.Content[0])
				// Should be valid JSON.
				var parsed map[string]any
				require.NoError(t, json.Unmarshal([]byte(tc.Text), &parsed), "result text is not valid JSON")
				// Should be indented (contains newline).
				assert.Contains(t, tc.Text, "\n", "expected indented JSON (newline)")
				assert.Equal(t, "value", parsed["key"])
			},
		},
		{
			name:    "un_marshalable_input_returns_nil_result_and_error",
			input:   make(chan int),
			wantErr: true,
			checkFn: func(t *testing.T, res *mcp.CallToolResult) {
				assert.Nil(t, res, "expected nil result on error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := jsonResult(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			tt.checkFn(t, res)
		})
	}
}

// ---- errResult ----

func TestErrResult(t *testing.T) {
	type tc struct {
		name string
		err  error
	}

	tests := []tc{
		{
			name: "wraps_error_message_in_error_result",
			err:  errors.New("something went wrong"),
		},
		{
			name: "wraps_error_with_special_chars",
			err:  errors.New("failed: <reason> & more"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := errResult(tt.err)
			// Second return is always nil.
			assert.NoError(t, err, "second return should always be nil")
			require.NotNil(t, res, "expected non-nil result")
			assert.True(t, res.IsError, "expected IsError=true")
			require.NotEmpty(t, res.Content, "expected at least one content item")
			tc, ok := res.Content[0].(mcp.TextContent)
			require.True(t, ok, "expected TextContent, got %T", res.Content[0])
			assert.Contains(t, tc.Text, tt.err.Error())
		})
	}
}

// ---- parseStringSlice ----

func TestParseStringSlice(t *testing.T) {
	type tc struct {
		name string
		args map[string]any
		key  string
		want []string
	}

	tests := []tc{
		{
			name: "key_missing_returns_nil",
			args: map[string]any{},
			key:  "ids",
			want: nil,
		},
		{
			name: "valid_string_slice_returned_in_order",
			args: map[string]any{"ids": []any{"a", "b", "c"}},
			key:  "ids",
			want: []string{"a", "b", "c"},
		},
		{
			name: "mixed_types_drops_non_strings_keeps_strings",
			args: map[string]any{"ids": []any{"a", float64(42), "b", true}},
			key:  "ids",
			want: []string{"a", "b"},
		},
		{
			name: "all_non_strings_dropped_returns_nil",
			args: map[string]any{"ids": []any{float64(1), float64(2)}},
			key:  "ids",
			want: nil,
		},
		{
			name: "empty_slice_returns_nil",
			args: map[string]any{"ids": []any{}},
			key:  "ids",
			want: nil,
		},
		{
			name: "wrong_outer_type_single_string_returns_nil",
			args: map[string]any{"ids": "notaslice"},
			key:  "ids",
			want: nil,
		},
		{
			name: "wrong_outer_type_number_returns_nil",
			args: map[string]any{"ids": float64(123)},
			key:  "ids",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseStringSlice(newReq(tt.args), tt.key)
			// nil and empty []string{} are treated as equal here (function contract).
			if len(tt.want) == 0 && len(got) == 0 {
				return
			}
			assert.Equal(t, tt.want, got, "parseStringSlice(%v, %q)", tt.args, tt.key)
		})
	}
}

func TestParseACLSelector(t *testing.T) {
	tests := []struct {
		in   string
		want model.ACLSelector
	}{
		{"10.0.0.0/24", model.NewACLSelectorIP("10.0.0.0/24")},
		{"@vm-1", model.NewACLSelectorVM("vm-1")},
		{"+g-1", model.NewACLSelectorGroup("g-1")},
	}
	for _, tt := range tests {
		if got := parseACLSelector(tt.in); got.ACLSelector != tt.want {
			t.Errorf("parseACLSelector(%q) = %#v, want %#v", tt.in, got.ACLSelector, tt.want)
		}
	}
}

func TestParsePortForwardTarget(t *testing.T) {
	if got := parsePortForwardTarget(""); got != nil {
		t.Errorf("empty target = %#v, want nil", got)
	}
	if got := parsePortForwardTarget("10.0.0.5"); got.PortForwardTarget != model.NewPortForwardTargetIP("10.0.0.5") {
		t.Errorf("ip target = %#v", got.PortForwardTarget)
	}
	if got := parsePortForwardTarget("@vm-1"); got.PortForwardTarget != model.NewPortForwardTargetVM("vm-1") {
		t.Errorf("vm target = %#v", got.PortForwardTarget)
	}
}

func TestJSONResultTruncatesLargeOutput(t *testing.T) {
	toolutil.SetMaxResponseBytes(100)
	t.Cleanup(func() { toolutil.SetMaxResponseBytes(0) })

	res, err := jsonResult(map[string]string{"k": strings.Repeat("x", 1000)})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].(mcp.TextContent).Text, "output truncated")
}

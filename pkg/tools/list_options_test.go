package tools

import (
	"net/url"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newReq builds a minimal CallToolRequest with the given arguments map.
// Reused across both test files (same package).
func newReq(args map[string]any) mcp.CallToolRequest {
	var req mcp.CallToolRequest
	req.Params.Arguments = args
	return req
}

// ---- withListOptions ----

func TestWithListOptions_Len(t *testing.T) {
	opts := withListOptions()
	assert.Len(t, opts, 4)
}

// ---- parseListValues ----

func TestParseListValues(t *testing.T) {
	type tc struct {
		name string
		args map[string]any
		want url.Values
	}

	tests := []tc{
		{
			name: "empty_request_returns_empty_values",
			args: map[string]any{},
			want: url.Values{},
		},
		{
			name: "single_key_value_filter",
			args: map[string]any{"filter": "name=foo"},
			want: url.Values{"name": {"foo"}},
		},
		{
			name: "multi_pair_filter",
			args: map[string]any{"filter": "name=foo,status=running"},
			want: url.Values{"name": {"foo"}, "status": {"running"}},
		},
		{
			name: "whitespace_around_keys_and_values",
			args: map[string]any{"filter": " name = foo , status = running "},
			want: url.Values{"name": {"foo"}, "status": {"running"}},
		},
		{
			name: "filter_with_empty_parts_skipped",
			args: map[string]any{"filter": "a=1,,b=2"},
			want: url.Values{"a": {"1"}, "b": {"2"}},
		},
		{
			name: "filter_eq_at_position_zero_skipped",
			args: map[string]any{"filter": "=foo"},
			want: url.Values{},
		},
		{
			name: "filter_no_equals_skipped",
			args: map[string]any{"filter": "justakey"},
			want: url.Values{},
		},
		{
			name: "filter_with_empty_value_keeps_empty_string",
			args: map[string]any{"filter": "k="},
			want: url.Values{"k": {""}},
		},
		{
			name: "repeated_key_both_values_present",
			args: map[string]any{"filter": "k=a,k=b"},
			want: url.Values{"k": {"a", "b"}},
		},
		{
			name: "page_and_page_size_positive_emitted",
			args: map[string]any{"page": float64(2), "page_size": float64(25)},
			want: url.Values{"_page": {"2"}, "_page_size": {"25"}},
		},
		{
			name: "page_zero_ignored",
			args: map[string]any{"page": float64(0)},
			want: url.Values{},
		},
		{
			name: "page_size_zero_ignored",
			args: map[string]any{"page_size": float64(0)},
			want: url.Values{},
		},
		{
			name: "negative_page_ignored",
			args: map[string]any{"page": float64(-1)},
			want: url.Values{},
		},
		{
			name: "negative_page_size_ignored",
			args: map[string]any{"page_size": float64(-5)},
			want: url.Values{},
		},
		{
			name: "filter_combined_with_paging",
			args: map[string]any{"filter": "status=active", "page": float64(3), "page_size": float64(10)},
			want: url.Values{"status": {"active"}, "_page": {"3"}, "_page_size": {"10"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseListValues(newReq(tt.args))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseListValuesRejectsInvalidKeys(t *testing.T) {
	for _, filter := range []string{"_page_size=100000", "a=1,_page=2", ".x=1", "a b=1", "a&b=1", "a%26b=1"} {
		t.Run(filter, func(t *testing.T) {
			_, err := parseListValues(newReq(map[string]any{"filter": filter}))
			require.Error(t, err)
		})
	}
}

func TestParseListValuesCapsPageSize(t *testing.T) {
	got, err := parseListValues(newReq(map[string]any{"page_size": float64(100000)}))
	require.NoError(t, err)
	assert.Equal(t, "1000", got.Get("_page_size"))
}

// ---- projectFields ----

func TestProjectFields(t *testing.T) {
	type tc struct {
		name    string
		args    map[string]any
		input   any
		checkFn func(t *testing.T, got any, err error)
	}

	tests := []tc{
		{
			name:  "empty_fields_returns_value_unchanged",
			args:  map[string]any{},
			input: map[string]any{"id": "1", "name": "vm"},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				assert.Equal(t, map[string]any{"id": "1", "name": "vm"}, got)
			},
		},
		{
			name:  "non_object_value_string_returned_unchanged",
			args:  map[string]any{"fields": "id"},
			input: "just a string",
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				assert.Equal(t, "just a string", got)
			},
		},
		{
			name:  "non_object_value_number_returned_unchanged",
			args:  map[string]any{"fields": "id"},
			input: float64(42),
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				assert.Equal(t, float64(42), got)
			},
		},
		{
			name:  "object_without_results_key_returned_as_parsed_map",
			args:  map[string]any{"fields": "id"},
			input: map[string]any{"id": "x", "name": "y"},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m, ok := got.(map[string]any)
				require.True(t, ok, "expected map, got %T", got)
				assert.Contains(t, m, "id")
			},
		},
		{
			name: "results_array_items_reduced_to_keep_set",
			args: map[string]any{"fields": "id,name"},
			input: map[string]any{
				"count": float64(2),
				"results": []any{
					map[string]any{"id": "1", "name": "vm1", "status": "running"},
					map[string]any{"id": "2", "name": "vm2", "status": "stopped"},
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m, ok := got.(map[string]any)
				require.True(t, ok, "expected map, got %T", got)
				results, ok := m["results"].([]any)
				require.True(t, ok, "expected results slice, got %T", m["results"])
				for i, item := range results {
					obj, ok := item.(map[string]any)
					require.True(t, ok, "results[%d] is not map: %T", i, item)
					assert.Contains(t, obj, "id", "results[%d] missing 'id'", i)
					assert.Contains(t, obj, "name", "results[%d] missing 'name'", i)
					assert.NotContains(t, obj, "status", "results[%d] should not have 'status'", i)
				}
			},
		},
		{
			name: "results_mixed_types_non_objects_left_alone",
			args: map[string]any{"fields": "id"},
			input: map[string]any{
				"results": []any{
					map[string]any{"id": "1", "extra": "x"},
					"not-an-object",
					float64(99),
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m := got.(map[string]any)
				results := m["results"].([]any)
				require.Len(t, results, 3)
				// first item should be filtered
				obj := results[0].(map[string]any)
				assert.NotContains(t, obj, "extra", "results[0] should not have 'extra'")
				// second item should be the original string
				assert.Equal(t, "not-an-object", results[1])
				// third item should be float64(99)
				assert.Equal(t, float64(99), results[2])
			},
		},
		{
			name: "fields_with_whitespace_and_empty_entries_handled",
			args: map[string]any{"fields": " name , , id "},
			input: map[string]any{
				"results": []any{
					map[string]any{"id": "1", "name": "vm1", "status": "running"},
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m := got.(map[string]any)
				results := m["results"].([]any)
				obj := results[0].(map[string]any)
				assert.Contains(t, obj, "id")
				assert.Contains(t, obj, "name")
				assert.NotContains(t, obj, "status")
			},
		},
		{
			name: "requested_fields_not_on_items_become_empty_maps",
			args: map[string]any{"fields": "nonexistent"},
			input: map[string]any{
				"results": []any{
					map[string]any{"id": "1", "name": "vm1"},
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m := got.(map[string]any)
				results := m["results"].([]any)
				obj := results[0].(map[string]any)
				assert.Empty(t, obj)
			},
		},
		{
			name: "top_level_metadata_keys_preserved",
			args: map[string]any{"fields": "id"},
			input: map[string]any{
				"count": float64(1),
				"next":  "http://example.com/page/2",
				"results": []any{
					map[string]any{"id": "1", "name": "vm1"},
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m := got.(map[string]any)
				assert.Contains(t, m, "count")
				assert.Contains(t, m, "next")
			},
		},
		{
			name: "input_is_struct_works_via_json_roundtrip",
			args: map[string]any{"fields": "id"},
			input: struct {
				Results []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"results"`
			}{
				Results: []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				}{
					{ID: "1", Name: "vm1"},
				},
			},
			checkFn: func(t *testing.T, got any, err error) {
				require.NoError(t, err)
				m, ok := got.(map[string]any)
				require.True(t, ok, "expected map, got %T", got)
				results, ok := m["results"].([]any)
				require.True(t, ok, "expected results slice, got %T", m["results"])
				obj := results[0].(map[string]any)
				assert.Contains(t, obj, "id")
				assert.NotContains(t, obj, "name")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := projectFields(newReq(tt.args), tt.input)
			tt.checkFn(t, got, err)
		})
	}
}

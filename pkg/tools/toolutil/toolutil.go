// Package toolutil provides helpers shared between the tools package and the
// per-service tool packages (organization, search, auditlog, billing, ...).
package toolutil

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// JSONResult marshals v to JSON and returns a text tool result.
// On marshal error it returns an error result instead.
func JSONResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}
	return mcp.NewToolResultText(string(b)), nil
}

// ErrResult returns an error tool result from an error value.
func ErrResult(err error) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(err.Error()), nil
}

// WithListOptions returns the standard list-options tool params that should be
// applied to every *_list tool.
func WithListOptions() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("filter",
			mcp.Description("Server-side filter as comma-separated key=value pairs (e.g. \"name=foo,status=running\"). "+
				"Each key becomes a query parameter; supported keys depend on the resource."),
		),
		mcp.WithNumber("page",
			mcp.Description("1-based page number (default: server default, typically 1)."),
		),
		mcp.WithNumber("page_size",
			mcp.Description("Number of items per page (default: server default)."),
		),
		mcp.WithString("fields",
			mcp.Description("Optional comma-separated list of top-level fields to keep on each result item "+
				"(applied client-side after the response is fetched). Reduces response size."),
		),
	}
}

// applyFilterValues parses a comma-separated "key=value" filter string and adds
// each pair to v. Malformed or empty parts are silently ignored.
func applyFilterValues(v url.Values, filter string) {
	for _, part := range strings.Split(filter, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		eq := strings.IndexByte(part, '=')
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(part[:eq])
		val := strings.TrimSpace(part[eq+1:])
		if k != "" {
			v.Add(k, val)
		}
	}
}

// ParseListValues extracts filter/page/page_size from the request into url.Values
// suitable for passing to the SDK's List method.
func ParseListValues(req mcp.CallToolRequest) url.Values {
	v := url.Values{}

	if filter := mcp.ParseString(req, "filter", ""); filter != "" {
		applyFilterValues(v, filter)
	}
	if page := mcp.ParseInt(req, "page", 0); page > 0 {
		v.Set("_page", strconv.Itoa(page))
	}
	if pageSize := mcp.ParseInt(req, "page_size", 0); pageSize > 0 {
		v.Set("_page_size", strconv.Itoa(pageSize))
	}
	return v
}

// filterObjectFields removes all keys from obj that are not present in keep.
func filterObjectFields(obj map[string]any, keep map[string]struct{}) {
	for k := range obj {
		if _, keepIt := keep[k]; !keepIt {
			delete(obj, k)
		}
	}
}

// ProjectFields applies the optional "fields" projection to a response value.
// If the response is shaped like an api.Page (has a "results" array of objects),
// each result object is filtered to only the requested top-level keys.
// If no fields are requested, the value is returned unchanged.
func ProjectFields(req mcp.CallToolRequest, value any) (any, error) {
	raw := mcp.ParseString(req, "fields", "")
	if raw == "" {
		return value, nil
	}
	keep := map[string]struct{}{}
	for _, f := range strings.Split(raw, ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			keep[f] = struct{}{}
		}
	}
	if len(keep) == 0 {
		return value, nil
	}

	// Round-trip through JSON so we can work with a generic map regardless of
	// the concrete go type returned by the SDK.
	b, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("project fields: marshal: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		// Not an object — return as-is.
		return value, nil
	}
	if results, ok := m["results"].([]any); ok {
		for i, item := range results {
			obj, ok := item.(map[string]any)
			if !ok {
				continue
			}
			filterObjectFields(obj, keep)
			results[i] = obj
		}
		m["results"] = results
	}
	return m, nil
}

// ParseStringSlice extracts a string array parameter from a CallToolRequest.
// Returns nil if the key is not present.
func ParseStringSlice(req mcp.CallToolRequest, key string) []string {
	v := mcp.ParseArgument(req, key, nil)
	if v == nil {
		return nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			result = append(result, s)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// ParseUint returns the non-negative integer parameter key, or 0 if it is not
// set. A negative value is an error: converting it to uint64 would wrap it to
// a huge number.
func ParseUint(req mcp.CallToolRequest, key string) (uint64, error) {
	v := mcp.ParseInt(req, key, 0)
	if v < 0 {
		return 0, fmt.Errorf("%s must not be negative, got %d", key, v)
	}
	return uint64(v), nil
}

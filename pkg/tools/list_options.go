package tools

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// withListOptions returns the standard list-options tool params that should be
// applied to every *_list tool.
func withListOptions() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("filter",
			mcp.Description("Server-side filter as comma-separated key=value pairs (e.g. \"name=web-1,status=ready\"). "+
				"Each key becomes a query parameter. Values match exactly; for a part of a name use name__contains=web. "+
				"Supported keys depend on the resource, and a key the resource does not support is ignored, so check that the result is filtered."),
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

// parseListValues extracts filter/page/page_size from the request into url.Values
// suitable for passing to the SDK's List method.
func parseListValues(req mcp.CallToolRequest) url.Values {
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

// projectFields applies the optional "fields" projection to a response value.
// If the response is shaped like an api.Page (has a "results" array of objects),
// each result object is filtered to only the requested top-level keys.
// If no fields are requested, the value is returned unchanged.
func projectFields(req mcp.CallToolRequest, value any) (any, error) {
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

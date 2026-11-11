package tools

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// withListOptions returns the standard list-options tool params that should be
// applied to every *_list tool.
func withListOptions() []mcp.ToolOption {
	return withListOptionsFor("")
}

// withListOptionsFor is withListOptions with the filter keys of one resource
// spelled out in the filter parameter, so a model does not have to guess them.
func withListOptionsFor(filterKeys string) []mcp.ToolOption {
	filterDesc := "Server-side filter as comma-separated key=value pairs (e.g. \"name=web-1,status=READY\"). " +
		"Each key becomes a query parameter. Values match exactly; for a part of a name use name__contains=web. " +
		"A value cannot contain a comma. " +
		"A key the resource does not support is ignored, so check that the result is filtered."
	if filterKeys != "" {
		filterDesc += " Keys for this resource: " + filterKeys + "."
	}
	return []mcp.ToolOption{
		mcp.WithString("filter", mcp.Description(filterDesc)),
		mcp.WithNumber("page",
			mcp.Description("1-based page number (default 1). The response has count and next: when count is larger than the items returned, fetch the next page."),
		),
		mcp.WithNumber("page_size",
			mcp.Description("Number of items per page (default 25; the compute API returns at most 250 even if more is asked for)."),
		),
		mcp.WithString("fields",
			mcp.Description("Optional comma-separated list of top-level fields to keep on each result item "+
				"(applied client-side after the response is fetched). Reduces response size, e.g. \"id,name,status\"."),
		),
	}
}

// maxPageSize is the largest page_size a list tool will request.
const maxPageSize = 1000

// filterKeyPattern restricts filter keys to plain field/lookup names. A leading
// underscore is rejected so callers cannot set control parameters such as
// _page_size through the filter.
var filterKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.]*$`)

// applyFilterValues parses a comma-separated "key=value" filter string and adds
// each pair to v. Malformed or empty parts are silently ignored; keys that are
// not plain field names are rejected with an error.
func applyFilterValues(v url.Values, filter string) error {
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
		if k == "" {
			continue
		}
		if !filterKeyPattern.MatchString(k) {
			return fmt.Errorf("invalid filter key %q: keys may contain only letters, digits, '_' and '.', and must not start with '_'", k)
		}
		v.Add(k, val)
	}
	return nil
}

// parseListValues extracts filter/page/page_size from the request into url.Values
// suitable for passing to the SDK's List method. It returns an error when the
// filter contains an invalid key. page_size is capped at maxPageSize.
func parseListValues(req mcp.CallToolRequest) (url.Values, error) {
	v := url.Values{}

	if filter := mcp.ParseString(req, "filter", ""); filter != "" {
		if err := applyFilterValues(v, filter); err != nil {
			return nil, err
		}
	}
	if page := mcp.ParseInt(req, "page", 0); page > 0 {
		v.Set("_page", strconv.Itoa(page))
	}
	if pageSize := mcp.ParseInt(req, "page_size", 0); pageSize > 0 {
		v.Set("_page_size", strconv.Itoa(min(pageSize, maxPageSize)))
	}
	return v, nil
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

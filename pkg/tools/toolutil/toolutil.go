// Package toolutil provides helpers shared between the tools package and the
// per-service tool packages (organization, search, auditlog, billing, ...).
package toolutil

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/mark3labs/mcp-go/mcp"
)

// JSONResult marshals v to JSON and returns a text tool result.
// On marshal error it returns an error result instead.
func JSONResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}
	return mcp.NewToolResultText(LimitText(string(b))), nil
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

// ParseListValues extracts filter/page/page_size from the request into url.Values
// suitable for passing to the SDK's List method. It returns an error when the
// filter contains an invalid key. page_size is capped at maxPageSize.
func ParseListValues(req mcp.CallToolRequest) (url.Values, error) {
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

// DefaultMaxResponseBytes is the default cap on the text of a tool result.
const DefaultMaxResponseBytes = 256 * 1024

// EnvMaxResponseBytes overrides the response size cap in the binary.
const EnvMaxResponseBytes = "EOS_MCP_MAX_RESPONSE_BYTES"

var maxResponseBytes atomic.Int64

func init() { maxResponseBytes.Store(DefaultMaxResponseBytes) }

// SetMaxResponseBytes sets the cap on the text of a tool result. A value of
// zero or less restores the default.
func SetMaxResponseBytes(n int) {
	if n <= 0 {
		n = DefaultMaxResponseBytes
	}
	maxResponseBytes.Store(int64(n))
}

// MaxResponseBytesFromEnv reads EOS_MCP_MAX_RESPONSE_BYTES. It returns the
// default when the variable is unset or not a positive integer.
func MaxResponseBytesFromEnv() int {
	n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(EnvMaxResponseBytes)))
	if err != nil || n <= 0 {
		return DefaultMaxResponseBytes
	}
	return n
}

// LimitText truncates s to the configured response cap, on a UTF-8
// boundary, and appends a note saying how to narrow the request. Text within
// the cap is returned unchanged.
func LimitText(s string) string {
	limit := int(maxResponseBytes.Load())
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s\n\n[output truncated: %d of %d bytes shown (limit %d). "+
		"Narrow the request with filter, fields, page and page_size, or a more specific tool.]",
		s[:cut], cut, len(s), limit)
}

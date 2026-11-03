package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

// jsonResult marshals v to JSON and returns a text tool result.
// On marshal error it returns an error result instead.
func jsonResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}
	return mcp.NewToolResultText(toolutil.LimitText(string(b))), nil
}

// errResult returns an error tool result from an error value.
func errResult(err error) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(err.Error()), nil
}

// parseStringSlice extracts a string array parameter from a CallToolRequest.
// Returns nil if the key is not present.
func parseStringSlice(req mcp.CallToolRequest, key string) []string {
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

// parseStringSlicePtr extracts a string array parameter as a pointer, preserving
// the distinction between "not provided" (nil pointer, field omitted from the
// request) and "explicitly empty" (pointer to an empty slice, clears the field).
func parseStringSlicePtr(req mcp.CallToolRequest, key string) *[]string {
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
	return &result
}

// parseACLSelector converts a tool string into an ACL selector. An "@" prefix
// selects a VM by ID, a "+" prefix selects an ACL group by ID, anything
// else is an IP address or CIDR.
func parseACLSelector(s string) model.ACLSelectorValue {
	switch {
	case strings.HasPrefix(s, "@"):
		return model.NewACLSelector(model.NewACLSelectorVM(strings.TrimPrefix(s, "@")))
	case strings.HasPrefix(s, "+"):
		return model.NewACLSelector(model.NewACLSelectorGroup(strings.TrimPrefix(s, "+")))
	default:
		return model.NewACLSelector(model.NewACLSelectorIP(s))
	}
}

// parseACLSelectorsPtr reads a string array parameter as ACL selectors. Like
// parseStringSlicePtr, nil means "not provided" and an empty slice clears the list.
func parseACLSelectorsPtr(req mcp.CallToolRequest, key string) *[]model.ACLSelectorValue {
	raw := parseStringSlicePtr(req, key)
	if raw == nil {
		return nil
	}
	out := make([]model.ACLSelectorValue, 0, len(*raw))
	for _, s := range *raw {
		out = append(out, parseACLSelector(s))
	}
	return &out
}

// parsePortForwardTarget converts a tool string into a port forward target.
// An "@" prefix selects a VM by ID, anything else is an IP address. An empty
// string means "not provided" and yields nil.
func parsePortForwardTarget(s string) *model.PortForwardTargetValue {
	switch {
	case s == "":
		return nil
	case strings.HasPrefix(s, "@"):
		return model.NewPortForwardTarget(model.NewPortForwardTargetVM(strings.TrimPrefix(s, "@")))
	default:
		return model.NewPortForwardTarget(model.NewPortForwardTargetIP(s))
	}
}

// Name rules of the compute API, appended to the name parameter descriptions.
const (
	descNameRule       = "3 to 255 characters: letters, digits, underscores and hyphens."
	descVMNameRule     = "3 to 45 characters: letters, digits and hyphens, not only digits."
	descVolumeNameRule = "3 to 72 characters: letters, digits, underscores and hyphens."
)

// uuidPattern matches the UUIDs the compute and object storage APIs use as
// resource IDs. It goes into the schema of every ID parameter, so a client
// can reject a name passed as an ID before calling the API.
const uuidPattern = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`

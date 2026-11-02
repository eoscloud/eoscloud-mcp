package tools

import (
	"regexp"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
)

// TestComputeIDParamsRequireUUID checks that every ID parameter of the compute
// and object storage tools carries the UUID pattern, so a client can reject a
// name passed as an ID before calling the API.
func TestComputeIDParamsRequireUUID(t *testing.T) {
	s := server.NewMCPServer("test", "0.0.0", server.WithToolCapabilities(true))
	RegisterAll(s, nil)

	checked := 0
	for name, tool := range s.ListTools() {
		if !strings.HasPrefix(name, "eos_compute_") && !strings.HasPrefix(name, "eos_object_storage_") {
			continue
		}
		for param, raw := range tool.Tool.InputSchema.Properties {
			prop, ok := raw.(map[string]any)
			if !ok || !isIDParam(param) {
				continue
			}
			if strings.HasSuffix(param, "_ids") {
				items, _ := prop["items"].(map[string]any)
				prop = items
			}
			assert.Equal(t, uuidPattern, prop["pattern"], "%s: %s has no UUID pattern", name, param)
			checked++
		}
	}
	assert.Positive(t, checked)
}

// isIDParam reports whether param holds resource IDs.
func isIDParam(param string) bool {
	return param == "id" || strings.HasSuffix(param, "_id") || strings.HasSuffix(param, "_ids")
}

func TestUUIDPattern(t *testing.T) {
	re := regexp.MustCompile(uuidPattern)
	assert.True(t, re.MatchString("01a18b76-a392-75ed-9573-48e7a495361c"))
	assert.True(t, re.MatchString("01A18B76-A392-75ED-9573-48E7A495361C"))
	assert.False(t, re.MatchString("nginx-web-1"))
	assert.False(t, re.MatchString("01a18b76-a392-75ed-9573"))
}

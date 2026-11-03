package toolutil

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLimitText(t *testing.T) {
	SetMaxResponseBytes(10)
	t.Cleanup(func() { SetMaxResponseBytes(0) })

	assert.Equal(t, "short", LimitText("short"))

	got := LimitText(strings.Repeat("a", 50))
	assert.True(t, strings.HasPrefix(got, strings.Repeat("a", 10)+"\n"))
	assert.Contains(t, got, "output truncated")
	assert.Contains(t, got, "page_size")

	got = LimitText(strings.Repeat("é", 20))
	assert.True(t, strings.HasPrefix(got, strings.Repeat("é", 5)+"\n"))
}

func TestJSONResultTruncates(t *testing.T) {
	SetMaxResponseBytes(100)
	t.Cleanup(func() { SetMaxResponseBytes(0) })

	res, err := JSONResult(map[string]string{"k": strings.Repeat("x", 1000)})
	require.NoError(t, err)
	text := res.Content[0].(mcp.TextContent).Text
	assert.Contains(t, text, "output truncated")
	assert.Less(t, len(text), 400)
}

func TestMaxResponseBytesFromEnv(t *testing.T) {
	assert.Equal(t, DefaultMaxResponseBytes, MaxResponseBytesFromEnv())
	t.Setenv(EnvMaxResponseBytes, "1234")
	assert.Equal(t, 1234, MaxResponseBytesFromEnv())
	t.Setenv(EnvMaxResponseBytes, "junk")
	assert.Equal(t, DefaultMaxResponseBytes, MaxResponseBytesFromEnv())
	t.Setenv(EnvMaxResponseBytes, "-5")
	assert.Equal(t, DefaultMaxResponseBytes, MaxResponseBytesFromEnv())
}

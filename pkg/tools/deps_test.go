package tools

import (
	"os/exec"
	"strings"
	"testing"
)

// TestNoHostDependencies keeps the exported tools free of the binary's
// host-side dependencies, so services embedding them do not pull in config
// files or the device-flow login of eoscloud-mcp itself.
func TestNoHostDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "./...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	forbidden := []string{
		"github.com/spf13/viper",
		"go.eoscloud.io/eoscloud-mcp/internal/auth",
		"go.eoscloud.io/eoscloud-mcp/internal/client",
	}
	for _, dep := range strings.Split(string(out), "\n") {
		for _, f := range forbidden {
			if dep == f {
				t.Errorf("pkg/tools depends on %s", f)
			}
		}
	}
}

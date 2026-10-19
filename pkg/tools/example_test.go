package tools_test

import (
	"github.com/mark3labs/mcp-go/server"
	eoscloud "go.eoscloud.io/go-eoscloud/eoscloud"

	"go.eoscloud.io/eoscloud-mcp/pkg/tools"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
)

// The caller builds the go-eoscloud client with whatever identity it needs
// (for example a user's access token) and registers the tools on its own
// server. Use server.WithToolFilter or (*server.MCPServer).DeleteTools to
// expose only a subset.
func ExampleRegisterAll() {
	var client *eoscloud.Client // built by the caller
	s := server.NewMCPServer("my-service", "1.0.0", server.WithToolCapabilities(true))
	tools.RegisterAll(s, sdk.Wrap(client), tools.WithLoadBalancers())
}

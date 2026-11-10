package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/authtools"
	eosclient "go.eoscloud.io/eoscloud-mcp/internal/client"
	"go.eoscloud.io/eoscloud-mcp/internal/toolpolicy"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
)

const serverName = "eoscloud-mcp"

// Version and Revision are set at build time via
// -ldflags "-X main.Version=... -X main.Revision=...".
var (
	Version  = "dev"
	Revision = "unknown"
)

func main() {
	// The MCP stdio transport uses os.Stdout for protocol messages.
	// To prevent any stray output (e.g. from token refresh) from corrupting
	// the protocol, we save the real stdout now and redirect os.Stdout to
	// stderr for the lifetime of the process. The real stdout is passed
	// explicitly to StdioServer.Listen.
	realStdout := os.Stdout
	os.Stdout = os.Stderr

	log.SetOutput(os.Stderr)

	// Load config from the XDG config directories and environment variables.
	eosclient.SetupConfig()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle SIGTERM and SIGINT for graceful shutdown.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigChan
		cancel()
	}()

	// Check authentication state. When EOS_MCP_LOGIN_AT_STARTUP is set this
	// blocks until the device flow completes; otherwise it just prints a hint
	// to stderr if no cached token is found.
	if err := eosclient.CheckAuthOnStartup(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: startup auth failed: %v\n", err)
		os.Exit(1)
	}

	// Initialise the eos cloud client. This verifies that the realm and
	// organization are configured but does NOT trigger any browser flow.
	eosClient, err := eosclient.NewEosClient(ctx, Version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: %v\n", err)
		os.Exit(1)
	}

	// Build the MCP server and register all tools.
	s := server.NewMCPServer(
		serverName,
		Version,
		server.WithToolCapabilities(true),
		server.WithInstructions(tools.Instructions),
	)
	registerTools(s, sdk.Wrap(eosClient))
	toolutil.SetMaxResponseBytes(toolutil.MaxResponseBytesFromEnv())
	if err := toolpolicy.Apply(s, toolpolicy.ConfigFromEnv()); err != nil {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: %v\n", err)
		os.Exit(1)
	}

	// Start the MCP stdio server using the saved real stdout.
	stdioServer := server.NewStdioServer(s)
	if err := stdioServer.Listen(ctx, os.Stdin, realStdout); err != nil {
		fmt.Fprintf(os.Stderr, "eoscloud-mcp: server error: %v\n", err)
		os.Exit(1)
	}
}

// registerTools registers every tool the eoscloud-mcp binary exposes: the
// exported eos cloud tools plus the local authentication tools.
func registerTools(s *server.MCPServer, client sdk.Client) {
	tools.RegisterAll(s, client)
	authtools.Register(s)
}

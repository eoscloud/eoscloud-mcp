package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const maxPushBytes = 1 << 20 // 1 MiB

// shellQuote wraps s in single quotes, escaping any embedded single quotes
// so the result is safe to splice into a POSIX shell command.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// pushStream wraps a local Reader and accumulates server output. It mirrors the
// CLI's pushStream in cmd/compute/vm/push/push.go, routing server output to
// in-memory buffers instead of os.Stdout/Stderr.
type pushStream struct {
	in     io.Reader
	stdout bytes.Buffer
	stderr bytes.Buffer
	done   bool
}

func (s *pushStream) Read(p []byte) (int, error) {
	if s.done {
		return 0, io.EOF
	}
	if len(p) < 2 {
		return 0, io.ErrShortBuffer
	}
	n, err := s.in.Read(p[1:])
	if n > 0 {
		p[0] = 0x00
		return n + 1, nil
	}
	if err != nil {
		s.done = true
		return 0, err
	}
	return 0, nil
}

func (s *pushStream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	switch p[0] {
	case 0x00:
		n, err := s.stdout.Write(p[1:])
		return n + 1, err
	case 0x01:
		n, err := s.stderr.Write(p[1:])
		return n + 1, err
	default:
		n, err := s.stdout.Write(p)
		return n, err
	}
}

func (s *pushStream) Close() error { return nil }

// resolvePushReader resolves the content source from the request into an
// io.Reader and optional cleanup function. It returns a tool-error result when
// the inputs are invalid; the caller must check whether result is non-nil and
// return it immediately.
func resolvePushReader(contentBase64, localPath string) (io.Reader, func(), *mcp.CallToolResult) {
	hasBase64 := contentBase64 != ""
	hasLocal := localPath != ""
	if hasBase64 && hasLocal {
		return nil, nil, mcp.NewToolResultError("provide exactly one of content_base64 or local_path, not both")
	}
	if !hasBase64 && !hasLocal {
		return nil, nil, mcp.NewToolResultError("provide exactly one of content_base64 or local_path")
	}

	if hasBase64 {
		data, err := base64.StdEncoding.DecodeString(contentBase64)
		if err != nil {
			return nil, nil, mcp.NewToolResultError(fmt.Sprintf("base64 decode failed: %s", err))
		}
		if len(data) > maxPushBytes {
			return nil, nil, mcp.NewToolResultError("content exceeds 1 MiB cap")
		}
		return bytes.NewReader(data), func() { /* no resource to release */ }, nil
	}

	info, err := os.Stat(localPath)
	if err != nil {
		return nil, nil, mcp.NewToolResultError(fmt.Sprintf("stat local file: %s", err))
	}
	if !info.Mode().IsRegular() {
		return nil, nil, mcp.NewToolResultError(fmt.Sprintf("%s is not a regular file", localPath))
	}
	if info.Size() > maxPushBytes {
		return nil, nil, mcp.NewToolResultError("content exceeds 1 MiB cap")
	}
	f, err := os.Open(localPath)
	if err != nil {
		return nil, nil, mcp.NewToolResultError(fmt.Sprintf("open local file: %s", err))
	}
	return f, func() { _ = f.Close() }, nil
}

// drainExec waits for the exec session to finish and assembles the combined
// stdout/stderr output into a tool result.
func drainExec(stream *pushStream, readErrChan, writeErrChan <-chan error) *mcp.CallToolResult {
	select {
	case <-readErrChan:
	case <-writeErrChan:
	}
	_ = stream.Close()

	out := stream.stdout.String()
	if errOut := stream.stderr.String(); errOut != "" {
		out += "\n[stderr]\n" + errOut
	}
	return mcp.NewToolResultText(out)
}

func registerVMPushTool(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_push",
			mcp.WithDescription("Push file content into a running virtual machine at the given remote path. "+
				"Provide content either as base64-encoded bytes (content_base64) or as a path on the MCP server's "+
				"filesystem (local_path). The file content is streamed through a non-interactive exec session "+
				"to a remote `cat > <remote_path>`. Maximum size: 1 MiB."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the virtual machine.")),
			mcp.WithString("remote_path", mcp.Required(), mcp.Description("Destination path inside the VM (e.g. /etc/app/config.yaml).")),
			mcp.WithString("content_base64", mcp.Description("Base64-encoded file content. Mutually exclusive with local_path.")),
			mcp.WithString("local_path", mcp.Description("Path on the MCP server's filesystem to read from. Mutually exclusive with content_base64.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			remotePath := mcp.ParseString(req, "remote_path", "")
			contentBase64 := mcp.ParseString(req, "content_base64", "")
			localPath := mcp.ParseString(req, "local_path", "")

			if id == "" {
				return mcp.NewToolResultError("id is required"), nil
			}
			if remotePath == "" {
				return mcp.NewToolResultError("remote_path is required"), nil
			}

			reader, cleanup, toolErr := resolvePushReader(contentBase64, localPath)
			if toolErr != nil {
				return toolErr, nil
			}
			defer cleanup()

			// Server tokenizes Command into argv without a shell, so `>` would be
			// passed to cat as a filename. Wrap in `sh -c '…'` so sh performs the redirect.
			inner := fmt.Sprintf("cat > %s", shellQuote(remotePath))
			execReq := &model.VMExecRequest{
				Command:     "sh -c " + shellQuote(inner),
				Interactive: false,
				Environment: map[string]string{},
			}

			stream := &pushStream{in: reader}
			readErrChan, writeErrChan, err := client.VM().Exec(ctx, &id, execReq, stream, http.Header{})
			if err != nil {
				return errResult(err)
			}
			return drainExec(stream, readErrChan, writeErrChan), nil
		},
	)
}

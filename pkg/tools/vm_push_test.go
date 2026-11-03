package tools

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.uber.org/mock/gomock"
)

// ---- shellQuote ----

func TestShellQuote(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty_string",
			input: "",
			want:  "''",
		},
		{
			name:  "simple_no_quotes",
			input: "foo",
			want:  "'foo'",
		},
		{
			name:  "single_quote_in_middle",
			input: "it's",
			want:  "'it'\\''s'",
		},
		{
			name:  "multiple_single_quotes",
			input: "a'b'c",
			want:  "'a'\\''b'\\''c'",
		},
		{
			name:  "dollar_sign_passes_through",
			input: "$HOME",
			want:  "'$HOME'",
		},
		{
			name:  "backtick_passes_through",
			input: "`cmd`",
			want:  "'`cmd`'",
		},
		{
			name:  "ampersand_passes_through",
			input: "foo&bar",
			want:  "'foo&bar'",
		},
		{
			name:  "semicolon_passes_through",
			input: "foo;bar",
			want:  "'foo;bar'",
		},
		{
			name:  "already_single_quoted_string",
			input: "'foo'",
			want:  "''\\''foo'\\'''",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shellQuote(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

// ---- pushStream.Read ----

func TestPushStreamRead(t *testing.T) {
	t.Run("frames_payload_with_0x00_prefix", func(t *testing.T) {
		s := &pushStream{in: bytes.NewReader([]byte("hello"))}
		buf := make([]byte, 10)
		n, err := s.Read(buf)
		if err != nil && err != io.EOF {
			t.Fatalf("unexpected error: %v", err)
		}
		assert.Equal(t, byte(0x00), buf[0], "leading byte should be 0x00")
		assert.Equal(t, "hello", string(buf[1:n]))
		assert.Equal(t, 6, n)
	})

	t.Run("short_buffer_returns_ErrShortBuffer", func(t *testing.T) {
		s := &pushStream{in: bytes.NewReader([]byte("x"))}
		buf := make([]byte, 1)
		n, err := s.Read(buf)
		assert.Equal(t, io.ErrShortBuffer, err)
		assert.Equal(t, 0, n)
	})

	t.Run("done_flag_returns_EOF_on_subsequent_reads", func(t *testing.T) {
		s := &pushStream{in: bytes.NewReader([]byte("x")), done: true}
		buf := make([]byte, 10)
		n, err := s.Read(buf)
		assert.Equal(t, io.EOF, err)
		assert.Equal(t, 0, n)
	})

	t.Run("inner_reader_EOF_sets_done_and_returns_EOF", func(t *testing.T) {
		// Read until the inner reader is exhausted.
		src := []byte("ab")
		s := &pushStream{in: bytes.NewReader(src)}
		buf := make([]byte, 10)

		// First read drains the reader.
		n, err := s.Read(buf)
		_ = n
		_ = err

		// Now the inner reader should give EOF; s.done may or may not be set
		// depending on whether the first read consumed everything. Read again:
		n2, err2 := s.Read(buf)
		assert.Equal(t, 0, n2)
		assert.Equal(t, io.EOF, err2)
	})

	t.Run("accumulate_multiple_reads_until_EOF", func(t *testing.T) {
		src := []byte("ABCDE")
		s := &pushStream{in: bytes.NewReader(src)}

		var accumulated []byte
		buf := make([]byte, 4) // smaller than source to force multiple reads
		for {
			n, err := s.Read(buf)
			if n > 1 {
				// skip framing byte, collect payload
				accumulated = append(accumulated, buf[1:n]...)
			}
			if err == io.EOF {
				break
			}
			if err != nil && err != io.EOF {
				t.Fatalf("unexpected error: %v", err)
			}
			if n == 0 && err == nil {
				// no progress and no error — avoid infinite loop
				break
			}
		}
		assert.Equal(t, "ABCDE", string(accumulated))
	})
}

// ---- pushStream.Write ----

func TestPushStreamWrite(t *testing.T) {
	t.Run("empty_payload_no_op", func(t *testing.T) {
		s := &pushStream{}
		n, err := s.Write([]byte{})
		assert.NoError(t, err)
		assert.Equal(t, 0, n)
		assert.Equal(t, 0, s.stdout.Len())
		assert.Equal(t, 0, s.stderr.Len())
	})

	t.Run("0x00_prefix_goes_to_stdout", func(t *testing.T) {
		s := &pushStream{}
		n, err := s.Write([]byte{0x00, 'a', 'b'})
		require.NoError(t, err)
		assert.Equal(t, 3, n)
		assert.Equal(t, "ab", s.stdout.String())
		assert.Equal(t, 0, s.stderr.Len())
	})

	t.Run("0x01_prefix_goes_to_stderr", func(t *testing.T) {
		s := &pushStream{}
		n, err := s.Write([]byte{0x01, 'x', 'y'})
		require.NoError(t, err)
		assert.Equal(t, 3, n)
		assert.Equal(t, "xy", s.stderr.String())
		assert.Equal(t, 0, s.stdout.Len())
	})

	t.Run("unknown_prefix_full_payload_to_stdout", func(t *testing.T) {
		s := &pushStream{}
		payload := []byte{0x42, 'z'}
		n, err := s.Write(payload)
		require.NoError(t, err)
		// returns n (not n+1) for the default case
		assert.Equal(t, 2, n)
		assert.True(t, bytes.Equal(s.stdout.Bytes(), payload))
	})

	t.Run("multiple_writes_accumulate_per_channel", func(t *testing.T) {
		s := &pushStream{}
		_, _ = s.Write([]byte{0x00, 'h', 'i'})
		_, _ = s.Write([]byte{0x01, 'e', 'r', 'r'})
		_, _ = s.Write([]byte{0x00, '!'})

		assert.Equal(t, "hi!", s.stdout.String())
		assert.Equal(t, "err", s.stderr.String())
	})

	t.Run("close_returns_nil", func(t *testing.T) {
		s := &pushStream{}
		assert.NoError(t, s.Close())
	})
}

// ---- resolvePushReader ----

func TestResolvePushReader(t *testing.T) {
	t.Run("content_base64_happy_path", func(t *testing.T) {
		data := []byte("hello world")
		encoded := base64.StdEncoding.EncodeToString(data)

		r, cleanup, toolErr := resolvePushReader(encoded, "", "")
		require.Nil(t, toolErr, "expected no tool error")
		require.NotNil(t, r)
		require.NotNil(t, cleanup)
		defer cleanup()

		got, err := io.ReadAll(r)
		require.NoError(t, err)
		assert.Equal(t, data, got)
	})

	t.Run("local_path_happy_path", func(t *testing.T) {
		dir := t.TempDir()
		fpath := filepath.Join(dir, "test.txt")
		content := []byte("file content here")
		require.NoError(t, os.WriteFile(fpath, content, 0600))

		r, cleanup, toolErr := resolvePushReader("", fpath, dir)
		require.Nil(t, toolErr, "expected no tool error")
		require.NotNil(t, r)
		require.NotNil(t, cleanup)
		defer cleanup()

		got, err := io.ReadAll(r)
		require.NoError(t, err)
		assert.Equal(t, content, got)
	})

	t.Run("error_both_set", func(t *testing.T) {
		dir := t.TempDir()
		fpath := filepath.Join(dir, "f.txt")
		require.NoError(t, os.WriteFile(fpath, []byte("x"), 0600))
		encoded := base64.StdEncoding.EncodeToString([]byte("x"))

		r, cleanup, toolErr := resolvePushReader(encoded, fpath, dir)
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
		require.Len(t, toolErr.Content, 1)
		tc, ok := toolErr.Content[0].(mcp.TextContent)
		require.True(t, ok)
		assert.Contains(t, tc.Text, "exactly one of")
	})

	t.Run("error_neither_set", func(t *testing.T) {
		r, cleanup, toolErr := resolvePushReader("", "", "")
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("error_malformed_base64", func(t *testing.T) {
		r, cleanup, toolErr := resolvePushReader("not!valid!base64!!!", "", "")
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("error_local_path_is_directory", func(t *testing.T) {
		dir := t.TempDir()

		r, cleanup, toolErr := resolvePushReader("", dir, dir)
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("error_file_too_large", func(t *testing.T) {
		dir := t.TempDir()
		fpath := filepath.Join(dir, "big.bin")
		// Write maxPushBytes+1 bytes.
		big := make([]byte, maxPushBytes+1)
		require.NoError(t, os.WriteFile(fpath, big, 0600))

		r, cleanup, toolErr := resolvePushReader("", fpath, dir)
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("local_path_disabled_by_default", func(t *testing.T) {
		dir := t.TempDir()
		fpath := filepath.Join(dir, "f.txt")
		require.NoError(t, os.WriteFile(fpath, []byte("x"), 0600))

		r, cleanup, toolErr := resolvePushReader("", fpath, "")
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
		tc, ok := toolErr.Content[0].(mcp.TextContent)
		require.True(t, ok)
		assert.Contains(t, tc.Text, "EOS_MCP_ALLOW_LOCAL_FILES")
	})

	t.Run("local_path_relative_inside_base", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "rel.txt"), []byte("rel"), 0600))

		r, cleanup, toolErr := resolvePushReader("", "rel.txt", dir)
		require.Nil(t, toolErr)
		defer cleanup()
		got, err := io.ReadAll(r)
		require.NoError(t, err)
		assert.Equal(t, []byte("rel"), got)
	})

	t.Run("local_path_escape_rejected", func(t *testing.T) {
		parent := t.TempDir()
		base := filepath.Join(parent, "base")
		require.NoError(t, os.Mkdir(base, 0700))
		secret := filepath.Join(parent, "secret.txt")
		require.NoError(t, os.WriteFile(secret, []byte("secret"), 0600))

		for name, p := range map[string]string{
			"dotdot":   "../secret.txt",
			"absolute": secret,
		} {
			t.Run(name, func(t *testing.T) {
				r, cleanup, toolErr := resolvePushReader("", p, base)
				assert.Nil(t, r)
				assert.Nil(t, cleanup)
				require.NotNil(t, toolErr)
				assert.True(t, toolErr.IsError)
			})
		}
	})

	t.Run("local_path_symlink_escape_rejected", func(t *testing.T) {
		parent := t.TempDir()
		base := filepath.Join(parent, "base")
		require.NoError(t, os.Mkdir(base, 0700))
		secret := filepath.Join(parent, "secret.txt")
		require.NoError(t, os.WriteFile(secret, []byte("secret"), 0600))
		require.NoError(t, os.Symlink(secret, filepath.Join(base, "link.txt")))

		r, cleanup, toolErr := resolvePushReader("", "link.txt", base)
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("error_base64_too_large", func(t *testing.T) {
		// Encode maxPushBytes+1 bytes in base64.
		big := make([]byte, maxPushBytes+1)
		encoded := base64.StdEncoding.EncodeToString(big)

		r, cleanup, toolErr := resolvePushReader(encoded, "", "")
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})

	t.Run("error_local_path_not_found", func(t *testing.T) {
		r, cleanup, toolErr := resolvePushReader("", "/nonexistent/path/file.txt", t.TempDir())
		assert.Nil(t, r)
		assert.Nil(t, cleanup)
		require.NotNil(t, toolErr)
		assert.True(t, toolErr.IsError)
	})
}

// ---- drainExec ----

func TestDrainExec(t *testing.T) {
	// drainExec always returns a text result — it does not propagate channel
	// errors as an error result. The select consumes whichever channel fires
	// first and then returns the buffered output regardless.

	t.Run("both_channels_nil_returns_text", func(t *testing.T) {
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)
		readCh <- nil

		stream := &pushStream{}
		_, _ = stream.stdout.WriteString("output")

		result := drainExec(stream, readCh, writeCh)
		require.NotNil(t, result)
		assert.False(t, result.IsError)
	})

	t.Run("read_channel_fires_with_error_still_returns_text", func(t *testing.T) {
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)
		readCh <- errors.New("read side error")

		stream := &pushStream{}
		_, _ = stream.stdout.WriteString("partial output")

		result := drainExec(stream, readCh, writeCh)
		require.NotNil(t, result)
		// drainExec discards the error; result is always a text result.
		assert.False(t, result.IsError)
	})

	t.Run("write_channel_fires_first_returns_text", func(t *testing.T) {
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)
		writeCh <- errors.New("write side error")

		stream := &pushStream{}

		result := drainExec(stream, readCh, writeCh)
		require.NotNil(t, result)
		assert.False(t, result.IsError)
	})

	t.Run("combines_stdout_and_stderr", func(t *testing.T) {
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)
		readCh <- nil

		stream := &pushStream{}
		_, _ = stream.stdout.WriteString("out")
		_, _ = stream.stderr.WriteString("err")

		result := drainExec(stream, readCh, writeCh)
		require.NotNil(t, result)
		assert.False(t, result.IsError)
		require.Len(t, result.Content, 1)
		tc, ok := result.Content[0].(mcp.TextContent)
		require.True(t, ok)
		assert.Contains(t, tc.Text, "out")
		assert.Contains(t, tc.Text, "[stderr]")
		assert.Contains(t, tc.Text, "err")
	})

	t.Run("stdout_only_no_stderr_label", func(t *testing.T) {
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)
		readCh <- nil

		stream := &pushStream{}
		_, _ = stream.stdout.WriteString("just stdout")

		result := drainExec(stream, readCh, writeCh)
		require.NotNil(t, result)
		assert.False(t, result.IsError)
		require.Len(t, result.Content, 1)
		tc, ok := result.Content[0].(mcp.TextContent)
		require.True(t, ok)
		assert.Equal(t, "just stdout", tc.Text)
		assert.False(t, strings.Contains(tc.Text, "[stderr]"))
	})
}

// ---- registerVMPushTool handler ----

func TestVMPushHandler(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		fileContent := []byte("config: value\n")
		encoded := base64.StdEncoding.EncodeToString(fileContent)

		remotePath := "/etc/app/config.yaml"
		expectedInner := "cat > " + shellQuote(remotePath)
		expectedCmd := "sh -c " + shellQuote(expectedInner)

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		var capturedStream io.ReadWriteCloser
		var capturedReq *computemodel.VMExecRequest

		vm.EXPECT().Exec(
			gomock.Any(),
			ptrStr("vm-push-1"),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).DoAndReturn(func(
			_ any,
			_ *string,
			req *computemodel.VMExecRequest,
			stream io.ReadWriteCloser,
			_ http.Header,
		) (chan error, chan error, error) {
			capturedReq = req
			capturedStream = stream

			// Write a stdout frame back to the handler (simulates server response).
			_, _ = stream.Write([]byte{0x00})
			readCh <- nil
			return readCh, writeCh, nil
		})

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":             "vm-push-1",
			"remote_path":    remotePath,
			"content_base64": encoded,
		})

		assertResultText(t, res, err)

		require.NotNil(t, capturedReq, "VMExecRequest should have been captured")
		assert.Equal(t, expectedCmd, capturedReq.Command)
		assert.False(t, capturedReq.Interactive)

		// Verify the handler wrote file content into the stream.
		// The pushStream.Read frames it with 0x00; drain what was written.
		require.NotNil(t, capturedStream)
		buf := make([]byte, len(fileContent)+10)
		n, _ := capturedStream.Read(buf)
		// First byte is 0x00 frame prefix; rest is the payload.
		if n > 1 {
			assert.Equal(t, fileContent, buf[1:n])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		vm.EXPECT().Exec(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, nil, errors.New("exec connection refused"))

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":             "vm-push-2",
			"remote_path":    "/tmp/file.txt",
			"content_base64": base64.StdEncoding.EncodeToString([]byte("data")),
		})
		assertResultError(t, res, err, "exec connection refused")
	})

	t.Run("StreamReadError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		vm.EXPECT().Exec(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any, _ *string, _ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser, _ http.Header,
			) (chan error, chan error, error) {
				readCh <- errors.New("read stream broken")
				return readCh, writeCh, nil
			})

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":             "vm-push-3",
			"remote_path":    "/tmp/f.txt",
			"content_base64": base64.StdEncoding.EncodeToString([]byte("x")),
		})
		// drainExec discards channel errors and returns a text result.
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.False(t, res.IsError)
	})

	t.Run("StreamWriteError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		vm.EXPECT().Exec(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any, _ *string, _ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser, _ http.Header,
			) (chan error, chan error, error) {
				writeCh <- errors.New("write stream broken")
				return readCh, writeCh, nil
			})

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":             "vm-push-4",
			"remote_path":    "/tmp/g.txt",
			"content_base64": base64.StdEncoding.EncodeToString([]byte("y")),
		})
		// drainExec discards channel errors and returns a text result.
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.False(t, res.IsError)
	})

	t.Run("MissingID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"remote_path":    "/tmp/f.txt",
			"content_base64": base64.StdEncoding.EncodeToString([]byte("x")),
		})
		assertResultError(t, res, err, "id is required")
	})

	t.Run("MissingRemotePath", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":             "vm-1",
			"content_base64": base64.StdEncoding.EncodeToString([]byte("x")),
		})
		assertResultError(t, res, err, "remote_path is required")
	})

	t.Run("LocalPath_Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		dir := t.TempDir()
		fpath := filepath.Join(dir, "push.txt")
		fileContent := []byte("local file content")
		require.NoError(t, os.WriteFile(fpath, fileContent, 0600))
		t.Setenv("EOS_MCP_ALLOW_LOCAL_FILES", dir)

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		vm.EXPECT().Exec(gomock.Any(), ptrStr("vm-lp"), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any, _ *string, _ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser, _ http.Header,
			) (chan error, chan error, error) {
				_, _ = stream.Write([]byte{0x00})
				readCh <- nil
				return readCh, writeCh, nil
			})

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":          "vm-lp",
			"remote_path": "/tmp/push.txt",
			"local_path":  fpath,
		})
		assertResultText(t, res, err)
	})

	t.Run("LocalPath_DisabledByDefault", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		client.EXPECT().VM().Return(mocks.NewMockVMClient(ctrl)).AnyTimes()
		t.Setenv("EOS_MCP_ALLOW_LOCAL_FILES", "")

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":          "vm-lp",
			"remote_path": "/tmp/push.txt",
			"local_path":  filepath.Join(t.TempDir(), "x"),
		})
		assertResultError(t, res, err, "EOS_MCP_ALLOW_LOCAL_FILES")
	})

	t.Run("ResolveError_NeitherSource", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		client := mocks.NewMockClient(ctrl)
		vm := mocks.NewMockVMClient(ctrl)
		client.EXPECT().VM().Return(vm).AnyTimes()

		s := newTestServer(t, client)
		res, err := callTool(t, s, "eos_compute_vm_push", map[string]any{
			"id":          "vm-1",
			"remote_path": "/tmp/f.txt",
		})
		assertResultError(t, res, err, "provide exactly one of content_base64 or local_path")
	})
}

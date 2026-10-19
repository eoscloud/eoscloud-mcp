package tools

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk/mocks"
	computemodel "go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.uber.org/mock/gomock"
)

// vmTestCtx holds the common mocks wired for VM handler tests.
type vmTestCtx struct {
	ctrl   *gomock.Controller
	client *mocks.MockClient
	vm     *mocks.MockVMClient
}

func newVMTestCtx(t *testing.T) *vmTestCtx {
	t.Helper()
	ctrl := gomock.NewController(t)
	client := mocks.NewMockClient(ctrl)
	vm := mocks.NewMockVMClient(ctrl)
	client.EXPECT().VM().Return(vm).AnyTimes()
	return &vmTestCtx{ctrl: ctrl, client: client, vm: vm}
}

// vmDetail is a minimal VMDetail for use in test expectations.
func vmDetail(id, name string) *computemodel.VMDetail {
	return &computemodel.VMDetail{ID: id, Name: name}
}

// vmPage is a minimal Page[ListVM] for list expectations.
func vmPage() *api.Page[computemodel.ListVM] {
	return &api.Page[computemodel.ListVM]{
		Count:   1,
		Results: []computemodel.ListVM{{ID: "vm-1", Name: "my-vm"}},
	}
}

// ptrStringMatcher matches a *string whose dereferenced value equals want.
type ptrStringMatcher struct{ want string }

func ptrStr(want string) gomock.Matcher { return ptrStringMatcher{want: want} }

func (m ptrStringMatcher) Matches(x any) bool {
	p, ok := x.(*string)
	return ok && p != nil && *p == m.want
}
func (m ptrStringMatcher) String() string { return "is *string == " + m.want }

// ---- compute_vm_list ----

func TestVMList(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().List(gomock.Any(), gomock.Any()).Return(vmPage(), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_list", map[string]any{})
		text := assertResultText(t, res, err)

		var parsed map[string]any
		assertResultJSON(t, text, &parsed)
		if parsed["count"] != float64(1) {
			t.Errorf("count = %v, want 1", parsed["count"])
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errors.New("api unavailable"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_list", map[string]any{})
		assertResultError(t, res, err, "api unavailable")
	})
}

// ---- compute_vm_get ----

func TestVMGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Get(gomock.Any(), "vm-abc", gomock.AssignableToTypeOf(url.Values{})).
			Return(vmDetail("vm-abc", "test-vm"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_get", map[string]any{"id": "vm-abc"})
		text := assertResultText(t, res, err)

		var detail computemodel.VMDetail
		assertResultJSON(t, text, &detail)
		if detail.ID != "vm-abc" {
			t.Errorf("ID = %q, want %q", detail.ID, "vm-abc")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Get(gomock.Any(), "bad-id", gomock.Any()).Return(nil, errors.New("not found"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_get", map[string]any{"id": "bad-id"})
		assertResultError(t, res, err, "not found")
	})
}

// ---- compute_vm_create ----

func TestVMCreate(t *testing.T) {
	t.Run("SuccessDiskSizeMB", func(t *testing.T) {
		tc := newVMTestCtx(t)

		// Capture the VMRequest to verify disk_size is passed as MB.
		var captured *computemodel.VMRequest
		tc.vm.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.VMRequest) (*computemodel.VMDetail, error) {
				captured = req
				return vmDetail("vm-new", req.Name), nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_create", map[string]any{
			"name":       "myvm",
			"block_id":   "block-1",
			"product_id": "prod-1",
			"network_id": "net-1",
			"image_id":   "img-1",
			"disk_size":  float64(10240), // 10 GiB in MiB
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("VMRequest was not captured")
		}
		if captured.DiskSize != 10240 {
			t.Errorf("DiskSize = %d, want 10240 (MB)", captured.DiskSize)
		}
		if captured.Name != "myvm" {
			t.Errorf("Name = %q, want %q", captured.Name, "myvm")
		}
	})

	t.Run("CloudInitUserData", func(t *testing.T) {
		tc := newVMTestCtx(t)

		var captured *computemodel.VMRequest
		tc.vm.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ any, req *computemodel.VMRequest) (*computemodel.VMDetail, error) {
				captured = req
				return vmDetail("vm-new", req.Name), nil
			})

		const userData = "#cloud-config\nruncmd:\n  - echo hello\n"

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_create", map[string]any{
			"name":       "myvm",
			"block_id":   "block-1",
			"product_id": "prod-1",
			"network_id": "net-1",
			"image_id":   "img-1",
			"disk_size":  float64(10240),
			"user_data":  userData,
		})
		assertResultText(t, res, err)

		if captured == nil {
			t.Fatal("VMRequest was not captured")
		}
		// The MCP layer passes the raw payload through; the SDK base64-encodes
		// it on marshal.
		if captured.UserData != userData {
			t.Errorf("CloudInitData = %q, want %q", captured.UserData, userData)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, errors.New("quota exceeded"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_create", map[string]any{
			"name": "x", "block_id": "b", "product_id": "p",
			"network_id": "n", "disk_size": float64(10000),
		})
		assertResultError(t, res, err, "quota exceeded")
	})
}

// ---- compute_vm_update ----

func TestVMUpdate(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Update(gomock.Any(), "vm-1", gomock.Any()).Return(vmDetail("vm-1", "updated"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_update", map[string]any{
			"id": "vm-1", "network_id": "net-2",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Update(gomock.Any(), "vm-1", gomock.Any()).Return(nil, errors.New("conflict"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_update", map[string]any{
			"id": "vm-1", "network_id": "net-2",
		})
		assertResultError(t, res, err, "conflict")
	})
}

// ---- compute_vm_patch ----

func TestVMPatch(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().UpdatePartial(gomock.Any(), "vm-2", gomock.Any()).Return(vmDetail("vm-2", "patched"), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_patch", map[string]any{
			"id": "vm-2", "description": "new desc",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().UpdatePartial(gomock.Any(), "vm-2", gomock.Any()).Return(nil, errors.New("patch failed"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_patch", map[string]any{"id": "vm-2"})
		assertResultError(t, res, err, "patch failed")
	})
}

// ---- compute_vm_delete ----

func TestVMDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Delete(gomock.Any(), "vm-del").Return(nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_delete", map[string]any{"id": "vm-del"})
		text := assertResultText(t, res, err)
		if text == "" {
			t.Error("expected non-empty success message")
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Delete(gomock.Any(), "vm-del").Return(errors.New("protected"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_delete", map[string]any{"id": "vm-del"})
		assertResultError(t, res, err, "protected")
	})
}

// ---- power actions: verify id is passed as *string ----

func TestVMPowerOn(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().PowerOn(gomock.Any(), ptrStr("vm-pow"), gomock.Any()).
			Return(vmDetail("vm-pow", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_power_on", map[string]any{"id": "vm-pow"})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().PowerOn(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("already on"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_power_on", map[string]any{"id": "vm-pow"})
		assertResultError(t, res, err, "already on")
	})
}

func TestVMPowerOff(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().PowerOff(gomock.Any(), ptrStr("vm-off"), gomock.Any()).
			Return(vmDetail("vm-off", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_power_off", map[string]any{"id": "vm-off"})
		assertResultText(t, res, err)
	})
}

func TestVMForcePowerOff(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().ForcePowerOff(gomock.Any(), ptrStr("vm-foff"), gomock.Any()).
			Return(vmDetail("vm-foff", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_force_power_off", map[string]any{"id": "vm-foff"})
		assertResultText(t, res, err)
	})
}

func TestVMReboot(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Reboot(gomock.Any(), ptrStr("vm-rb"), gomock.Any()).
			Return(vmDetail("vm-rb", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_reboot", map[string]any{"id": "vm-rb"})
		assertResultText(t, res, err)
	})
}

func TestVMUpscale(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Upscale(gomock.Any(), ptrStr("vm-up"), gomock.Any()).
			Return(vmDetail("vm-up", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_upscale", map[string]any{
			"id": "vm-up", "product_id": "prod-big",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Upscale(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("upscale denied"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_upscale", map[string]any{"id": "vm-up", "product_id": "p"})
		assertResultError(t, res, err, "upscale denied")
	})
}

func TestVMChangeNetwork(t *testing.T) {
	t.Run("PassesIDAsPointer", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().ChangeNetwork(gomock.Any(), ptrStr("vm-net"), gomock.Any()).
			Return(vmDetail("vm-net", ""), nil)

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_change_network", map[string]any{
			"id": "vm-net", "network_id": "net-1",
		})
		assertResultText(t, res, err)
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().ChangeNetwork(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("change network denied"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_change_network", map[string]any{"id": "vm-net", "network_id": "net-1"})
		assertResultError(t, res, err, "change network denied")
	})
}

// ---- compute_vm_exec ----

func TestVMExec(t *testing.T) {
	t.Run("StdoutOnly", func(t *testing.T) {
		tc := newVMTestCtx(t)

		// The handler passes an *execStream to Exec. We DoAndReturn to write
		// stdout bytes into it and then close both error channels.
		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		tc.vm.EXPECT().Exec(gomock.Any(), ptrStr("vm-exec"), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any,
				_ *string,
				_ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser,
				_ http.Header,
			) (chan error, chan error, error) {
				// Write a stdout payload (0x00 prefix + "hello") into the stream.
				_, _ = stream.Write([]byte{0x00, 'h', 'e', 'l', 'l', 'o'})
				readCh <- nil
				return readCh, writeCh, nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_exec", map[string]any{
			"id": "vm-exec", "command": "echo hello",
		})
		text := assertResultText(t, res, err)
		// The handler returns whatever was written to stdout (no stderr suffix).
		if text != "hello" {
			t.Errorf("output = %q, want %q", text, "hello")
		}
	})

	t.Run("StdoutAndStderr", func(t *testing.T) {
		tc := newVMTestCtx(t)

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		tc.vm.EXPECT().Exec(gomock.Any(), ptrStr("vm-exec2"), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any,
				_ *string,
				_ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser,
				_ http.Header,
			) (chan error, chan error, error) {
				_, _ = stream.Write([]byte{0x00, 'o', 'u', 't'})
				_, _ = stream.Write([]byte{0x01, 'e', 'r', 'r'})
				readCh <- nil
				return readCh, writeCh, nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_exec", map[string]any{
			"id": "vm-exec2", "command": "ls",
		})
		text := assertResultText(t, res, err)
		// stderr present → text should contain "\n[stderr]\n" suffix.
		want := "out\n[stderr]\nerr"
		if text != want {
			t.Errorf("output = %q, want %q", text, want)
		}
	})

	t.Run("ExitCode", func(t *testing.T) {
		tc := newVMTestCtx(t)

		readCh := make(chan error, 1)
		writeCh := make(chan error, 1)

		tc.vm.EXPECT().Exec(gomock.Any(), ptrStr("vm-exec3"), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(
				_ any,
				_ *string,
				_ *computemodel.VMExecRequest,
				stream io.ReadWriteCloser,
				_ http.Header,
			) (chan error, chan error, error) {
				_, _ = stream.Write([]byte{0x00, 'f', 'a', 'i', 'l'})
				_, _ = stream.Write(append([]byte{0x02}, []byte(`{"exit-code":1}`)...))
				readCh <- nil
				return readCh, writeCh, nil
			})

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_exec", map[string]any{
			"id": "vm-exec3", "command": "false",
		})
		text := assertResultText(t, res, err)
		want := "fail\n[exit code: 1]"
		if text != want {
			t.Errorf("output = %q, want %q", text, want)
		}
	})

	t.Run("SDKError", func(t *testing.T) {
		tc := newVMTestCtx(t)
		tc.vm.EXPECT().Exec(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, nil, errors.New("exec refused"))

		s := newTestServer(t, tc.client)
		res, err := callTool(t, s, "eos_compute_vm_exec", map[string]any{
			"id": "vm-x", "command": "pwd",
		})
		assertResultError(t, res, err, "exec refused")
	})
}

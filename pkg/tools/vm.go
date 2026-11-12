package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const (
	descVMID           = "ID of the virtual machine."
	descTimeoutSeconds = "Optional timeout in seconds, 5 to 60 (default 10)."
)

// execStream is a non-interactive ReadWriteCloser for VM exec.
// Read sends empty data frames (0x00 prefix) to keep the connection alive.
// Write captures 0x00-prefixed (stdout) and 0x01-prefixed (stderr) payloads,
// and 0x02-prefixed control frames carrying the command's exit code.
type execStream struct {
	stdout bytes.Buffer
	stderr bytes.Buffer

	exitCode chan int
}

func (s *execStream) Read(p []byte) (int, error) {
	if len(p) < 2 {
		return 0, io.ErrShortBuffer
	}
	p[0] = 0x00
	return 1, nil
}

func (s *execStream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	prefix := p[0]
	payload := p[1:]
	switch prefix {
	case 0x00:
		n, err := s.stdout.Write(payload)
		return n + 1, err
	case 0x01:
		n, err := s.stderr.Write(payload)
		return n + 1, err
	case 0x02:
		s.handleControl(payload)
		return len(p), nil
	default:
		return len(p), nil
	}
}

// execExitCode is the JSON payload carried by a 0x02 control frame once the
// executed command has finished.
type execExitCode struct {
	Code int `json:"exit-code"`
}

// handleControl parses an incoming control frame and, if it reports the
// command's exit code, delivers it on s.exitCode.
func (s *execStream) handleControl(payload []byte) {
	var exit execExitCode
	if err := json.Unmarshal(payload, &exit); err != nil {
		return
	}
	select {
	case s.exitCode <- exit.Code:
	default:
	}
}

func (s *execStream) Close() error { return nil }

func registerVMTools(s *server.MCPServer, client sdk.Client) {
	registerVMList(s, client)
	registerVMGet(s, client)
	registerVMCreate(s, client)
	registerVMUpdate(s, client)
	registerVMPatch(s, client)
	registerVMDelete(s, client)
	registerVMPowerOn(s, client)
	registerVMPowerOff(s, client)
	registerVMForcePowerOff(s, client)
	registerVMReboot(s, client)
	registerVMUpscale(s, client)
	registerVMChangeNetwork(s, client)
	registerVMExec(s, client)
}

func registerVMList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List virtual machines in the current organization and realm. Filter instead of listing everything (e.g. filter=status=READY,power_state=stopped). The list omits agent_ready and utilization: use eos_compute_vm_get for those."),
			}, withListOptionsFor(filtersVM)...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.VM().List(ctx, listValues)
			if err != nil {
				return errResult(err)
			}
			projected, err := projectFields(req, page)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(projected)
		},
	)
}

func registerVMGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_get",
			mcp.WithDescription("Get details of a specific virtual machine: status, power_state, agent_ready, ipv4/ipv6 and CPU/memory utilization. Poll this after a create or a power action until status is READY (and power_state is started or stopped)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			vm, err := client.VM().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_create",
			mcp.WithDescription("Create a new virtual machine. It powers on by itself once it is ready, so it needs no eos_compute_vm_power_on afterwards. "+
				"Asynchronous: it returns with status CREATING and no ipv4/ipv6 yet; poll eos_compute_vm_get until status is READY. "+
				"The name, block, image, disk size and user_data cannot be changed later. Fails when the block is out of capacity or the organization VM limit is reached."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the virtual machine. "+descVMNameRule)),
			mcp.WithString("block_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Block (availability zone) ID. Use eos_compute_block_list.")),
			mcp.WithString("product_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("VM product (instance type) ID. It must be active and available in block_id: use eos_compute_vm_product_list with filter=block_ids__id__in=<block_id>,active=true.")),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Network ID. The network must be in the same block as block_id; the VM gets one private IPv4 and IPv6 address from it.")),
			mcp.WithString("image_id", mcp.Pattern(uuidPattern), mcp.Description("VM image ID; the image must be active. Provide either image_id or template_id.")),
			mcp.WithString("template_id", mcp.Pattern(uuidPattern), mcp.Description("VM template ID; the template must be READY and in the same block as block_id. Provide either image_id or template_id.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
			mcp.WithNumber("disk_size", mcp.Required(), mcp.Description("Root disk size in MB (e.g. 10000 for 10 GB). Between 10000 and 100000 unless the operator configured otherwise, and at least the template's disk_size when template_id is used. Fixed after creation.")),
			mcp.WithString("user_data", mcp.Description("Optional cloud-init user data. It must start with #cloud-config and be valid YAML, at most 16384 bytes: a plain shell script is rejected. Sent to the VM on first boot; base64-encoded automatically. Only for images whose cloud_init is true in eos_compute_vm_image_list; a missing cloud_init field means false.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			vmReq := model.VMRequest{
				Name:        mcp.ParseString(req, "name", ""),
				Block:       mcp.ParseString(req, "block_id", ""),
				Product:     mcp.ParseString(req, "product_id", ""),
				Network:     mcp.ParseString(req, "network_id", ""),
				Image:       mcp.ParseString(req, "image_id", ""),
				Template:    mcp.ParseString(req, "template_id", ""),
				Description: mcp.ParseString(req, "description", ""),
				DiskSize:    mcp.ParseInt(req, "disk_size", 0),
				UserData:    mcp.ParseString(req, "user_data", ""),
			}
			vm, err := client.VM().Create(ctx, &vmReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMUpdate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_update",
			mcp.WithDescription("Update a virtual machine's description, the only field that can be changed. For the network use eos_compute_vm_change_network, for the size eos_compute_vm_upscale."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVMRequest{
				Description: mcp.ParseString(req, "description", ""),
			}
			vm, err := client.VM().Update(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_patch",
			mcp.WithDescription("Partially update a virtual machine (only provided fields are changed). Only the description is mutable."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := model.PatchedVMRequest{
				Description: mcp.ParseString(req, "description", ""),
			}
			vm, err := client.VM().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_delete",
			mcp.WithDescription("Delete a virtual machine together with its root volume. Irreversible. The VM must be stopped (power_state=stopped) and have no snapshots and no public IP attached, otherwise the call fails with 422: stop it, delete the snapshots and detach the IPs first. Asynchronous: status becomes DESTROYING, then the VM disappears."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the virtual machine to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.VM().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Virtual machine deleted successfully."), nil
		},
	)
}

func registerVMPowerOn(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_power_on",
			mcp.WithDescription("Power on a virtual machine. It must be stopped and READY. Returns at once with power_state=starting; poll eos_compute_vm_get until it is started."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithNumber("timeout", mcp.Description(descTimeoutSeconds)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			actionReq := model.VMPowerActionRequest{
				Timeout: mcp.ParseInt(req, "timeout", 0),
			}
			vm, err := client.VM().PowerOn(ctx, &id, &actionReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMPowerOff(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_power_off",
			mcp.WithDescription("Gracefully power off a started virtual machine through its guest agent. Refused with 409 during the first 30 seconds after start while agent_ready is false; use eos_compute_vm_force_power_off then. Returns at once with power_state=stopping."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithNumber("timeout", mcp.Description(descTimeoutSeconds)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			actionReq := model.VMPowerActionRequest{
				Timeout: mcp.ParseInt(req, "timeout", 0),
			}
			vm, err := client.VM().PowerOff(ctx, &id, &actionReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMForcePowerOff(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_force_power_off",
			mcp.WithDescription("Forcefully power off a virtual machine (hard stop, unsaved guest data is lost). Works from started, starting, stopping and rebooting: use it when a graceful power-off or reboot is refused or hangs."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithNumber("timeout", mcp.Description(descTimeoutSeconds)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			actionReq := model.VMPowerActionRequest{
				Timeout: mcp.ParseInt(req, "timeout", 0),
			}
			vm, err := client.VM().ForcePowerOff(ctx, &id, &actionReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMReboot(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_reboot",
			mcp.WithDescription("Reboot a started virtual machine. Like a graceful power-off it is refused with 409 for 30 seconds after start while agent_ready is false."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithNumber("timeout", mcp.Description(descTimeoutSeconds)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			actionReq := model.VMPowerActionRequest{
				Timeout: mcp.ParseInt(req, "timeout", 0),
			}
			vm, err := client.VM().Reboot(ctx, &id, &actionReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMUpscale(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_upscale",
			mcp.WithDescription("Upscale a stopped virtual machine to a larger product (instance type). The product must have a greater weight than the current one (eos_compute_vm_product_list is ordered by weight): there is no downscale. The disk size does not change. Billing restarts at the new price. Refused with 409 when the block is short of CPU, memory or storage."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithString("product_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Target VM product (instance type) ID. Use eos_compute_vm_product_list to discover available products.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			upscaleReq := model.VMUpscaleRequest{
				ProductID: mcp.ParseString(req, "product_id", ""),
			}
			vm, err := client.VM().Upscale(ctx, &id, &upscaleReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

func registerVMChangeNetwork(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_change_network",
			mcp.WithDescription("Move a stopped virtual machine to another network of the same block. The VM gets new private addresses. Rejected while it has public IPs attached, is the target of a port forward or is a member of a load balancer target group: remove those first."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithString("network_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("Target network ID.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			changeNetworkReq := model.VMChangeNetworkRequest{
				NetworkID: mcp.ParseString(req, "network_id", ""),
			}
			vm, err := client.VM().ChangeNetwork(ctx, &id, &changeNetworkReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(vm)
		},
	)
}

//nolint:gocognit // existing complexity, also flagged by SonarQube (go:S3776); refactor separately
func registerVMExec(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_compute_vm_exec",
			mcp.WithDescription("Execute a command inside a virtual machine and return its output, followed by its exit code. "+
				"The command runs without a shell: to use a pipe, &&, a redirect or a variable, pass it as bash -c '...'. "+
				"The VM must be started and its agent_ready must be true; after a create, the agent needs a moment longer than the VM."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descVMID)),
			mcp.WithString("command", mcp.Required(), mcp.Description("Command to execute inside the VM.")),
			mcp.WithString("environment", mcp.Description(`Optional environment variables as a JSON object, e.g. {"KEY":"value"}.`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			command := mcp.ParseString(req, "command", "")
			envJSON := mcp.ParseString(req, "environment", "")

			execReq := model.VMExecRequest{
				Command:     command,
				Interactive: false,
				Environment: map[string]string{"TERM": "xterm-256color"},
			}
			if envJSON != "" {
				var envMap map[string]string
				if err := json.Unmarshal([]byte(envJSON), &envMap); err != nil {
					return mcp.NewToolResultError(fmt.Sprintf("invalid environment JSON: %s", err)), nil
				}
				for k, v := range envMap {
					execReq.Environment[k] = v
				}
			}

			stream := &execStream{exitCode: make(chan int, 1)}
			readErrChan, writeErrChan, err := client.VM().Exec(ctx, &id, &execReq, stream, http.Header{})
			if err != nil {
				return errResult(err)
			}
			select {
			case <-readErrChan: //nolint:errcheck // only waiting for the session to end
			case <-writeErrChan: //nolint:errcheck // only waiting for the session to end
			}
			_ = stream.Close()

			out := toolutil.LimitText(stream.stdout.String())
			errOut := toolutil.LimitText(stream.stderr.String())
			if errOut != "" {
				out += "\n[stderr]\n" + errOut
			}
			select {
			case code := <-stream.exitCode:
				out += fmt.Sprintf("\n[exit code: %d]", code)
			default:
			}
			return mcp.NewToolResultText(out), nil
		},
	)
}

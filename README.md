# eoscloud-mcp

[![CI](https://github.com/eoscloud/eoscloud-mcp/actions/workflows/ci.yaml/badge.svg)](https://github.com/eoscloud/eoscloud-mcp/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/v/release/eoscloud/eoscloud-mcp)](https://github.com/eoscloud/eoscloud-mcp/releases/latest)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [eos cloud](https://eoscloud.io). It exposes eos cloud resources as MCP tools, enabling AI assistants such as [Claude](https://claude.ai) to manage virtual machines, networks, volumes, object storage, and more on your behalf.

## Features

The server exposes MCP tools for all major eos cloud resources, plus first-class authentication so you can log in without needing `eosctl` installed.

### Compute

| Resource                         | Operations |
|----------------------------------|---|
| **Blocks** (availability zones)  | list |
| **VM Products** (instance types) | list, get |
| **Volume Products**              | list, get (each product reports its `storage_type`) |
| **Public IP Products**           | list, get |
| **Load Balancer Products**       | list, get |
| **VM Images**                    | list |
| **Networks**                     | list, get, create, update, patch, delete |
| **Peering Groups**               | list, get, create, update, patch, delete, add network, remove network |
| **ACLs**                         | list, get, create, patch, delete |
| **ACL Rules**                    | list, get, create, patch, delete |
| **Public IPs**                   | list, get, create, delete, attach to VM, detach from VM |
| **Port Forwarding**              | list, get, create, update, patch, delete |
| **Virtual Machines**             | list, get, create, update, patch, delete, power-on, power-off, force-power-off, reboot, upscale, exec, push |
| **Volumes**                      | list, get, create (optional `storage_type`: `standard`, `local`), update, patch, delete, attach to VM, detach from VM |
| **VM Snapshots**                 | list, get, create, restore, delete |
| **VM Templates**                 | list, get, create, delete |
| **VM Groups**                    | list, get, create, update, patch, delete |
| **Load Balancers**               | list, get, create, update, patch, delete |
| **Actions**                      | list available server-side actions for any compute resource |

### Object storage

| Resource | Operations |
|---|---|
| **Users** (accounts) | list, get, create, patch, delete |
| **Buckets** | list, get, create, patch, delete, grow, recover-policy |
| **Districts** | list |
| **Realm statistics** | get |

### Authentication

| Tool | Purpose |
|---|---|
| `eos_login_start` | Begin a device-flow login; returns a verification URL and user code. The eos cloud instance is not selectable here: set the domain in the configuration before starting the server (see [Pointing at a non-default instance](#pointing-at-a-non-default-instance)). |
| `eos_login_complete` | Complete the device-flow login started by `eos_login_start` and persist the token. |
| `eos_logout` | Clear locally stored tokens. |
| `eos_whoami` | Show information about the currently authenticated identity. |

### List parameters

The server also sends MCP instructions on connect: IDs and discovery order, the asynchronous `status` model, and which dependencies block a delete. Each compute `*_list` tool names the filter keys its resource supports.

Every `*_list` tool accepts these optional parameters:

- `filter` — server-side filter as comma-separated `key=value` pairs (e.g. `name=web-1,status=ready`). Values match exactly; use `name__contains=web` for a part of a name. A key the resource does not support is ignored.
- `page`, `page_size` — pagination (25 items per page by default; the compute API returns at most 250).
- `fields` — client-side projection: comma-separated list of top-level keys to keep on each result item, to reduce response size.

## Installation

### Homebrew (macOS)

```sh
brew install --cask eoscloud/tap/eoscloud-mcp
```

### Debian and Ubuntu

```sh
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://apt.eoscloud.io/eos.asc | sudo gpg --dearmor -o /etc/apt/keyrings/eoscloud.gpg
echo "deb [signed-by=/etc/apt/keyrings/eoscloud.gpg] https://apt.eoscloud.io/eoscloud-mcp trixie main" \
  | sudo tee /etc/apt/sources.list.d/eoscloud-mcp.list
sudo apt update && sudo apt install eoscloud-mcp
```

### Other platforms

Every [release](https://github.com/eoscloud/eoscloud-mcp/releases) has
archives for Linux, macOS and Windows (amd64 and arm64) and `.rpm` and `.apk`
packages. `SHA256SUMS` lists their checksums, `SHA256SUMS.sig` is its
signature.

### From source

With Go 1.27 or later:

```sh
go install go.eoscloud.io/eoscloud-mcp@latest
```

The binary is self-contained, with no runtime dependencies.

## Authentication

The MCP server supports two OAuth2 flows:

- **Device flow** (default, interactive). The user opens a URL in a browser and enters a code; the server obtains a token and persists it to the system keyring (with a file fallback).
- **Client-credentials flow** (non-interactive, for service accounts). Configured via `clientid` + `clientsecret`.

You have three ways to obtain a device-flow token:

1. **Through the MCP server itself** — call `eos_login_start` from Claude, follow the URL it returns, then call `eos_login_complete`. The token is persisted; subsequent tool calls (and server restarts) reuse it.
2. **Via `eosctl login` out-of-band** — the MCP server reads the same keyring slot, so an existing CLI session is picked up automatically.
3. **Synchronously at server startup** — set `EOS_MCP_LOGIN_AT_STARTUP=1`. The server attempts to open the verification URL in your browser and blocks until you authorize. Useful when launching the server in a terminal; not useful when launched by Claude Desktop / Claude Code, where stderr is not user-visible.

The access token is refreshed transparently using the stored refresh token. If the refresh token expires, the next tool call fails with a clear error pointing you back at `eos_login_start`.

## Configuration

The MCP server follows the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir-spec/latest/) on **all** platforms, including macOS and Windows: `$XDG_CONFIG_HOME` is honoured wherever the server runs, and a relative value is ignored as the spec requires. This matches `eosctl`, so both tools resolve to the same directories.

| Path | Purpose |
|---|---|
| `$XDG_CONFIG_HOME/eoscloud-mcp/config.yaml` | Server configuration — the only file the server writes |
| `$XDG_CONFIG_HOME/eosctl/config.yaml` | `eosctl`'s configuration, read as a fallback |
| `$XDG_CONFIG_DIRS/*/{eoscloud-mcp,eosctl}/config.yaml` | Read-only system-wide defaults |
| `$XDG_CONFIG_HOME/eosctl/tokens` | Cached tokens, when the OS keyring is unavailable |

`$XDG_CONFIG_HOME` defaults to `~/.config` and `$XDG_CONFIG_DIRS` to `/etc/xdg`.

Only device-flow tokens are cached. Client-credentials tokens are kept in memory and requested again when they expire. The token file must be a regular file (not a symlink) owned by you with mode `0600`, in a directory that is not group- or world-writable; otherwise the server refuses to use it.

The server keeps its own config file so it can be configured independently of `eosctl`, but falls back to reading `eosctl`'s so existing CLI users work out of the box. The configuration file is resolved in this order, first match winning:

1. `$XDG_CONFIG_HOME/eoscloud-mcp/config.yaml`
2. `$XDG_CONFIG_HOME/eosctl/config.yaml`
3. `eoscloud-mcp/config.yaml` then `eosctl/config.yaml` under each `$XDG_CONFIG_DIRS` entry, in order

User directories come before the system ones, so a system-wide default never shadows something you set yourself. All writes go to `$XDG_CONFIG_HOME/eoscloud-mcp/config.yaml` — `eosctl`'s file and the read-only system directories are never modified.

The token cache is deliberately *not* separate: it lives under `eosctl/`, because both tools already share the `eosctl-*` keyring service names. A login through either one is picked up by the other.

Individual `EOS_*` environment variables override whatever the resolved file contains.

There is no per-file override. Set `XDG_CONFIG_HOME` to relocate the configuration directory, which moves both `config.yaml` and the token cache together. `EOS_MCP_CONFIG` is no longer supported; the server warns if it is still set.

Nothing is created until there is something to persist: a fresh install that only runs read-only tools writes no files at all. `eos_login_complete` creates the directory (`0700`) and file (`0600`) on demand.

No configuration is required to get started: realm and organization are extracted from the access token after login, and the server defaults to the public eos cloud instance at `eoscloud.io`.

### Migration from earlier versions

On startup the server moves anything it finds at the pre-XDG locations, once, and reports what it did on stderr:

| Legacy path | Moved to |
|---|---|
| `~/.eoscloud-mcp/config.yaml` | `$XDG_CONFIG_HOME/eoscloud-mcp/config.yaml` |
| `~/.eosctl/tokens`, `<user config dir>/{eosctl,.eosctl}/tokens` | `$XDG_CONFIG_HOME/eosctl/tokens` |

If the target already exists the legacy path is left untouched and a warning names both, so nothing is overwritten silently. The token cache is shared, so whichever of `eosctl` and `eoscloud-mcp` runs first performs that move.

### Optional settings

| Config key | Environment variable | Default | Description |
|---|---|---|---|
| `basedomain` | `EOS_BASE_DOMAIN` | `eoscloud.io` | eos cloud domain. The service base URL is derived as `https://{service}.<basedomain>`. |
| `servicebaseurl` | `EOS_SERVICE_BASE_URL` | derived from `basedomain` | Full service base URL pattern (advanced override). Must use `https`; `http` is accepted only for loopback hosts (`localhost`, `127.0.0.0/8`, `::1`). |
| `clientid` | `EOS_CLIENT_ID` | built-in device-flow client | OAuth2 client ID. |
| `clientsecret` | `EOS_CLIENT_SECRET` | unset | Set this together with a non-default `clientid` to use the client-credentials flow. |
| `tokenstore` | `EOS_TOKEN_STORE_DIR` | `$XDG_CONFIG_HOME/eosctl/tokens` | File fallback when the system keyring is unavailable. Required when neither `$HOME` nor `$XDG_CONFIG_HOME` is set. |

The deprecated `EOSCTL_*` spellings of these variables are still honoured, with a warning, when the `EOS_*` name is unset — `eosctl` accepts them too, so one shell environment configures both tools.

`eos_login_start` takes no `domain` parameter: the domain is fixed by configuration, so a model cannot redirect the login to another host.

### Security settings

| Environment variable | Default | Description |
|---|---|---|
| `EOS_MCP_READ_ONLY` | unset | `1`, `true` or `yes` removes every tool that is not read-only. The local auth tools stay. |
| `EOS_MCP_ENABLED_TOOLS` | unset | Comma-separated tool names or globs (e.g. `eos_compute_vm_*`). When set, only matching tools are exposed. |
| `EOS_MCP_DISABLED_TOOLS` | unset | Comma-separated tool names or globs to remove. Applied after `EOS_MCP_ENABLED_TOOLS`. |
| `EOS_MCP_MAX_RESPONSE_BYTES` | `262144` | Cap on the text of a tool result; longer output is truncated with a note. |
| `EOS_MCP_ALLOW_LOCAL_FILES` | unset | Directory that `eos_compute_vm_push` may read `local_path` files from. See below. |

See [Security: destructive tools and prompt injection](#security-destructive-tools-and-prompt-injection).

### Pointing at a non-default instance

To use a different eos cloud installation (e.g. a staging environment), set the base domain, before the server starts, via either of:

- `EOS_BASE_DOMAIN=staging.example.com` env var before starting the server.
- `basedomain: staging.example.com` in `$XDG_CONFIG_HOME/eoscloud-mcp/config.yaml`.

## Security: destructive tools and prompt injection

The server acts with your credentials, and a model drives it. Treat every tool call as something that may be wrong or manipulated.

**Tool annotations.** Every tool carries the MCP annotations `readOnlyHint`, `destructiveHint` and `idempotentHint`, from one explicit classification in the source (a test fails when a tool is not classified). Clients can use them to decide which calls need confirmation.

**Read-only mode.** Set `EOS_MCP_READ_ONLY=1` to expose only read-only tools (list, get, stats, search, ...). The local authentication tools (`eos_login_start`, `eos_login_complete`, `eos_whoami`, `eos_logout`) stay available. This is the recommended setting when you only need to inspect resources. Otherwise, make your MCP client ask for confirmation on every non-read-only tool call.

**Selecting tools.** `EOS_MCP_ENABLED_TOOLS` keeps only the listed tools, `EOS_MCP_DISABLED_TOOLS` removes tools, both as comma-separated names or `path.Match` globs, for example `EOS_MCP_DISABLED_TOOLS="eos_compute_vm_exec,eos_compute_vm_push,eos_*_delete"`. The number of removed tools is logged to stderr at startup.

**Destructive and privileged tools.** These are annotated `destructiveHint=true`:

- every `*_delete`, `*_patch` and `*_update` tool (patch and update overwrite existing settings);
- `eos_compute_vm_exec` and `eos_compute_vm_push`: run commands in, and write files to, a virtual machine;
- `eos_compute_vm_power_off`, `eos_compute_vm_force_power_off`, `eos_compute_vm_reboot`, `eos_compute_vm_change_network`, `eos_compute_vm_snapshot_restore`;
- `eos_compute_public_ip_detach`, `eos_compute_volume_detach`, `eos_compute_vm_group_remove_member`, `eos_compute_peering_group_remove_member`;
- `eos_object_storage_user_reset` (rotates keys), `eos_object_storage_bucket_recover_policy`;
- `eos_realm_suspend`, `eos_logout`.

Creating tools are annotated as mutating but not destructive. Some are privileged all the same, so confirm them too: `eos_client_credential_create` (issues credentials), `eos_member_create` and `eos_invitation_create` (grant access), `eos_compute_acl_rule_create` and `eos_compute_port_forward_create` (open network access), `eos_compute_vm_create` and `eos_compute_vm_upscale` (cost money).

**Local files.** `eos_compute_vm_push` reads a `local_path` only when `EOS_MCP_ALLOW_LOCAL_FILES=<directory>` is set; it is off by default. Paths are confined to that directory, with symlinks resolved. Without it, pass `content`.

**Prompt injection.** Tool output contains data from the eos cloud API, such as resource names, descriptions, audit log entries and VM command output. Anyone who can write such a field, or the output of a command, can put text in it that tries to instruct the model. The server does not wrap or alter this data, so JSON stays parseable. Do not let a model with write tools process data you do not trust without confirmation, and prefer read-only mode for that.

**Response size.** Tool results are capped at 256 KiB (`EOS_MCP_MAX_RESPONSE_BYTES` to change). Longer output is truncated with a note that says to narrow the request with `filter`, `fields`, `page` and `page_size`.

## Using the tools as a Go library

The tools are exported in `go.eoscloud.io/eoscloud-mcp/pkg/tools`, so a Go
service can register them on its own [mcp-go](https://github.com/mark3labs/mcp-go)
server:

```go
s := server.NewMCPServer("my-service", "1.0.0", server.WithToolCapabilities(true))
tools.RegisterAll(s, sdk.Wrap(eosClient))
```

- Every tool calls the eos cloud API through `eosClient`, a
  `go.eoscloud.io/go-eoscloud` client the caller builds with the identity it
  needs (for example a user's access token).
- `RegisterAll` reads no configuration files or environment variables.
  `tools.WithLoadBalancers()` and `tools.WithPeeringGroups()` are deprecated
  no-ops: load balancer and peering group tools are always registered.
- The authentication tools (`eos_login_*`, `eos_logout`, `eos_whoami`) are not
  part of the package; only the `eoscloud-mcp` binary registers them.
- To expose a subset of tools, use `server.WithToolFilter` or
  `(*server.MCPServer).DeleteTools`. Annotations, the read-only mode and the
  `EOS_MCP_*` tool filters are applied by the binary only; a library user sets
  them on their own. `toolutil.SetMaxResponseBytes` sets the response cap.

## Usage with Claude

### Claude Desktop

Add the following to your Claude Desktop MCP configuration file:

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "eoscloud": {
      "command": "/path/to/eoscloud-mcp",
      "args": []
    }
  }
}
```

Restart Claude Desktop after editing the configuration file.

### Claude Code (CLI)

```bash
claude mcp add eoscloud /path/to/eoscloud-mcp
```

### Verifying the connection

Once the server is configured, Claude will list the available tools. You can verify with a prompt such as:

> List my eos cloud virtual machines.

If the connection is working, Claude will call the `eos_compute_vm_list` tool and display the results. If you have not logged in yet, Claude will be told to call `eos_login_start` first.

## How it works

The MCP server runs as a subprocess of your MCP client (Claude Desktop, Claude Code, etc.) and communicates over the MCP stdio transport: the client sends requests on `stdin` and reads responses from `stdout`. All other output (errors, log messages, the device-flow verification URL when run with `EOS_MCP_LOGIN_AT_STARTUP=1`) goes to `stderr`.

The server redirects its own `os.Stdout` to `os.Stderr` early in startup so that stray prints from any library cannot corrupt the MCP protocol stream. The real stdout is preserved for the protocol writer only.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for building, testing and the
commit conventions.

## Contributing

Bug reports, feature requests and pull requests are welcome, see
[CONTRIBUTING.md](CONTRIBUTING.md). Please report security issues privately as
described in [SECURITY.md](SECURITY.md).

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).

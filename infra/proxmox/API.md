# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/proxmox`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 25 tipo(s), 1 função(ões), 34 método(s), 0 constante(s), 5 variável(is)

## Pacote `proxmox`

```go
import "github.com/promovaweb/go-sdk/infra/proxmox"
```

Package proxmox provides a pure standard-library REST API client for
Proxmox Virtual Environment (Proxmox VE `/api2/json`).

It covers cluster and node inspection, UPID task polling ([Client.WaitTask]),
QEMU virtual machines (lifecycle, cloning, disk resize, Cloud-Init), LXC
containers, VM snapshots, `vzdump` backups, storage inspection, and node or
cluster firewall rules.

Authentication uses Proxmox API tokens (`Authorization: PVEAPIToken=<TokenID>=<TokenSecret>`).
The client automatically redacts [Config.TokenSecret] from [*APIError] values,
transport errors, and optional diagnostic log callbacks so secrets never leak
into error returns or logs, even on HTTP 401 or 500 failures.

All dynamic URL path segments (`node`, `storage`, `snapname`) are strictly
validated against path traversal and control characters before requests are
dispatched.

### Variáveis e Erros

- `ErrInvalidConfig`: ErrInvalidConfig indicates missing or malformed client configuration (BaseURL, TokenID, or TokenSecret).
- `ErrInvalidIdentifier`: ErrInvalidIdentifier indicates an empty or unsafe path segment (node, storage, or snapshot name).
- `ErrInvalidUPID`: ErrInvalidUPID indicates an empty or unsafe Proxmox task UPID.
- `ErrInvalidVMID`: ErrInvalidVMID indicates a VM or LXC numeric identifier outside the valid Proxmox range (>= 100 or >= 1).
- `ErrTaskFailed`: ErrTaskFailed indicates a Proxmox background task stopped with a non-OK exitstatus.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int               `json:"status_code"`
	Status     string            `json:"status"`
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	Message    string            `json:"message,omitempty"`
	Errors     map[string]string `json:"errors,omitempty"`
	Body       string            `json:"body,omitempty"`
}
```

APIError represents a non-2xx HTTP response returned by the Proxmox VE REST API.
All fields are sanitized so TokenSecret never appears in Message, Body, or Error().

**Campos:**

- `StatusCode` (`int`) — tag ``json:"status_code"``
- `Status` (`string`) — tag ``json:"status"``
- `Method` (`string`) — tag ``json:"method"``
- `Path` (`string`) — tag ``json:"path"``
- `Message` (`string`) — tag ``json:"message,omitempty"``
- `Errors` (`map[string]string`) — tag ``json:"errors,omitempty"``
- `Body` (`string`) — tag ``json:"body,omitempty"``

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error formats the Proxmox API error into a concise, secret-redacted diagnostic message.

#### `type BackupRequest` (struct)

```go
type BackupRequest struct {
	VMID             int
	Storage          string
	Mode             string // "snapshot", "suspend", or "stop"
	Compress         string // "zstd", "gzip", "lzo", or "0"
	NotesTemplate    string
	Protected        bool
	RemoveOld        *bool
	MailTo           string
	MailNotification string
}
```

BackupRequest configures a `vzdump` backup task via POST /nodes/{node}/vzdump.

**Campos:**

- `VMID` (`int`)
- `Storage` (`string`)
- `Mode` (`string`): "snapshot", "suspend", or "stop"
- `Compress` (`string`): "zstd", "gzip", "lzo", or "0"
- `NotesTemplate` (`string`)
- `Protected` (`bool`)
- `RemoveOld` (`*bool`)
- `MailTo` (`string`)
- `MailNotification` (`string`)

#### `type CPUInfo` (struct)

```go
type CPUInfo struct {
	Cores   int    `json:"cores,omitempty"`
	CPUs    int    `json:"cpus,omitempty"`
	Sockets int    `json:"sockets,omitempty"`
	Model   string `json:"model,omitempty"`
	MHz     string `json:"mhz,omitempty"`
	HVM     string `json:"hvm,omitempty"`
}
```

CPUInfo describes host processor topology on a Proxmox node.

**Campos:**

- `Cores` (`int`) — tag ``json:"cores,omitempty"``
- `CPUs` (`int`) — tag ``json:"cpus,omitempty"``
- `Sockets` (`int`) — tag ``json:"sockets,omitempty"``
- `Model` (`string`) — tag ``json:"model,omitempty"``
- `MHz` (`string`) — tag ``json:"mhz,omitempty"``
- `HVM` (`string`) — tag ``json:"hvm,omitempty"``

#### `type Client` (struct)

```go
type Client struct {
	apiBaseURL   string
	tokenID      string
	tokenSecret  string
	authHeader   string
	httpClient   *http.Client
	pollInterval time.Duration
	logger       func(msg string)
}
```

Client is a thread-safe REST API client for Proxmox VE (`/api2/json`).

**Construtores:**

```go
func NewClient(cfg Config) (*Client, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Client`, `error`

NewClient validates cfg and creates a ready-to-use Proxmox VE REST [Client].

**Métodos:**

```go
func (c *Client) AddFirewallRule(ctx context.Context, node string, rule FirewallRule) error
```

- **Parâmetros:** `ctx context.Context`, `node string`, `rule FirewallRule`
- **Retornos:** `error`

AddFirewallRule appends or inserts a firewall rule on node via POST /nodes/{node}/firewall/rules.

```go
func (c *Client) CloneVM(ctx context.Context, node string, vmid int, req CloneVMRequest) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `req CloneVMRequest`
- **Retornos:** `string`, `error`

CloneVM clones source VM vmid into req.NewID via POST /nodes/{node}/qemu/{vmid}/clone and returns the UPID.

```go
func (c *Client) ClusterStatus(ctx context.Context) ([]ClusterStatusEntry, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ClusterStatusEntry`, `error`

ClusterStatus queries cluster membership and quorum status via GET /cluster/status.

```go
func (c *Client) CreateBackup(ctx context.Context, node string, req BackupRequest) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `req BackupRequest`
- **Retornos:** `string`, `error`

CreateBackup starts a `vzdump` backup task via POST /nodes/{node}/vzdump and returns the UPID.

```go
func (c *Client) CreateSnapshot(ctx context.Context, node string, vmid int, req CreateSnapshotRequest) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `req CreateSnapshotRequest`
- **Retornos:** `string`, `error`

CreateSnapshot creates a new QEMU VM snapshot via POST /nodes/{node}/qemu/{vmid}/snapshot and returns the UPID.

```go
func (c *Client) DeleteFirewallRule(ctx context.Context, node string, pos int) error
```

- **Parâmetros:** `ctx context.Context`, `node string`, `pos int`
- **Retornos:** `error`

DeleteFirewallRule removes rule at position pos (>= 0) on node via DELETE /nodes/{node}/firewall/rules/{pos}.

```go
func (c *Client) DeleteSnapshot(ctx context.Context, node string, vmid int, snapname string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `snapname string`
- **Retornos:** `string`, `error`

DeleteSnapshot deletes snapshot snapname from QEMU VM vmid via DELETE /nodes/{node}/qemu/{vmid}/snapshot/{snapname}.

```go
func (c *Client) GetTaskStatus(ctx context.Context, node, upid string) (*TaskStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `upid string`
- **Retornos:** `*TaskStatus`, `error`

GetTaskStatus retrieves the current state of a UPID background task via GET /nodes/{node}/tasks/{upid}/status.

```go
func (c *Client) GetVMStatus(ctx context.Context, node string, vmid int) (*VMStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `*VMStatus`, `error`

GetVMStatus retrieves live runtime status of a QEMU VM via GET /nodes/{node}/qemu/{vmid}/status/current.

```go
func (c *Client) ListFirewallRules(ctx context.Context, node string) ([]FirewallRule, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`
- **Retornos:** `[]FirewallRule`, `error`

ListFirewallRules lists node firewall rules via GET /nodes/{node}/firewall/rules.

```go
func (c *Client) ListLXCs(ctx context.Context, node string) ([]LXCSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`
- **Retornos:** `[]LXCSummary`, `error`

ListLXCs lists all LXC containers on node via GET /nodes/{node}/lxc.

```go
func (c *Client) ListNodes(ctx context.Context) ([]NodeSummary, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]NodeSummary`, `error`

ListNodes returns all nodes in the Proxmox cluster via GET /nodes.

```go
func (c *Client) ListSnapshots(ctx context.Context, node string, vmid int) ([]SnapshotSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `[]SnapshotSummary`, `error`

ListSnapshots lists all snapshots of QEMU VM vmid via GET /nodes/{node}/qemu/{vmid}/snapshot.

```go
func (c *Client) ListStorageContent(ctx context.Context, node, storage, contentType string) ([]StorageContentItem, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `storage string`, `contentType string`
- **Retornos:** `[]StorageContentItem`, `error`

ListStorageContent lists volumes, ISOs, templates, or backups inside storage on node
via GET /nodes/{node}/storage/{storage}/content. An optional contentType (e.g. "backup", "iso", "images")
filters the result when non-empty.

```go
func (c *Client) ListStorages(ctx context.Context, node string) ([]StorageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`
- **Retornos:** `[]StorageSummary`, `error`

ListStorages returns all storage pools available on node via GET /nodes/{node}/storage.

```go
func (c *Client) ListTasks(ctx context.Context, node string, opts *TaskListOptions) ([]TaskSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `opts *TaskListOptions`
- **Retornos:** `[]TaskSummary`, `error`

ListTasks lists recent or active background tasks on node via GET /nodes/{node}/tasks.

```go
func (c *Client) ListVMs(ctx context.Context, node string) ([]VMSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`
- **Retornos:** `[]VMSummary`, `error`

ListVMs returns all QEMU virtual machines hosted on node via GET /nodes/{node}/qemu.

```go
func (c *Client) NodeStatus(ctx context.Context, node string) (*NodeStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`
- **Retornos:** `*NodeStatus`, `error`

NodeStatus inspects detailed CPU, memory, rootfs, and kernel metrics for node via GET /nodes/{node}/status.

```go
func (c *Client) RebootVM(ctx context.Context, node string, vmid int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `string`, `error`

RebootVM dispatches POST /nodes/{node}/qemu/{vmid}/status/reboot and returns the UPID.

```go
func (c *Client) Redact(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Redact scrubs the client's TokenSecret (raw and URL-encoded forms) from s.

```go
func (c *Client) ResizeDisk(ctx context.Context, node string, vmid int, disk, size string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `disk string`, `size string`
- **Retornos:** `string`, `error`

ResizeDisk resizes disk (e.g. "scsi0", "virtio0") by size (e.g. "+20G" or "50G")
via PUT /nodes/{node}/qemu/{vmid}/resize. Some Proxmox versions complete synchronously
while others return a UPID; ResizeDisk returns any UPID emitted by the server.

```go
func (c *Client) RollbackSnapshot(ctx context.Context, node string, vmid int, snapname string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `snapname string`
- **Retornos:** `string`, `error`

RollbackSnapshot rolls QEMU VM vmid back to snapname via POST /nodes/{node}/qemu/{vmid}/snapshot/{snapname}/rollback.

```go
func (c *Client) SetCloudInit(ctx context.Context, node string, vmid int, cfg CloudInitConfig) error
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `cfg CloudInitConfig`
- **Retornos:** `error`

SetCloudInit updates Cloud-Init parameters on a QEMU VM via PUT /nodes/{node}/qemu/{vmid}/config.
Per Proxmox VE convention, `sshkeys` is percent-encoded prior to form encoding.

```go
func (c *Client) ShutdownVM(ctx context.Context, node string, vmid int, opts *ShutdownOptions) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`, `opts *ShutdownOptions`
- **Retornos:** `string`, `error`

ShutdownVM sends a graceful ACPI/Guest-Agent shutdown via POST /nodes/{node}/qemu/{vmid}/status/shutdown and returns the UPID.

```go
func (c *Client) StartLXC(ctx context.Context, node string, vmid int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `string`, `error`

StartLXC starts LXC container vmid via POST /nodes/{node}/lxc/{vmid}/status/start and returns the UPID.

```go
func (c *Client) StartVM(ctx context.Context, node string, vmid int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `string`, `error`

StartVM dispatches POST /nodes/{node}/qemu/{vmid}/status/start and returns the Proxmox UPID.

```go
func (c *Client) StopLXC(ctx context.Context, node string, vmid int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `string`, `error`

StopLXC stops LXC container vmid via POST /nodes/{node}/lxc/{vmid}/status/stop and returns the UPID.

```go
func (c *Client) StopVM(ctx context.Context, node string, vmid int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `vmid int`
- **Retornos:** `string`, `error`

StopVM performs an immediate power-off via POST /nodes/{node}/qemu/{vmid}/status/stop and returns the UPID.

```go
func (c *Client) String() string
```

- **Retornos:** `string`

String returns a safe diagnostic summary of Client without exposing TokenSecret.

```go
func (c *Client) WaitTask(ctx context.Context, node, upid string) (*TaskStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `node string`, `upid string`
- **Retornos:** `*TaskStatus`, `error`

WaitTask polls [Client.GetTaskStatus] until the Proxmox task reaches `status == "stopped"`
or ctx is cancelled. If the task stops with `exitstatus == "OK"`, the final [*TaskStatus]
is returned with a nil error; otherwise a [*TaskError] wrapping [ErrTaskFailed] is returned.

#### `type CloneVMRequest` (struct)

```go
type CloneVMRequest struct {
	NewID       int
	Name        string
	Description string
	TargetNode  string
	Storage     string
	Format      string
	Pool        string
	SnapName    string
	Full        bool
}
```

CloneVMRequest configures POST /nodes/{node}/qemu/{vmid}/clone.

**Campos:**

- `NewID` (`int`)
- `Name` (`string`)
- `Description` (`string`)
- `TargetNode` (`string`)
- `Storage` (`string`)
- `Format` (`string`)
- `Pool` (`string`)
- `SnapName` (`string`)
- `Full` (`bool`)

#### `type CloudInitConfig` (struct)

```go
type CloudInitConfig struct {
	CIUser       string
	CIPassword   string
	CIType       string
	CIUpgrade    *bool
	SSHKeys      string
	IPConfig0    string
	IPConfig1    string
	Nameserver   string
	SearchDomain string
	CICustom     string
}
```

CloudInitConfig configures Cloud-Init drive settings via PUT /nodes/{node}/qemu/{vmid}/config.

**Campos:**

- `CIUser` (`string`)
- `CIPassword` (`string`)
- `CIType` (`string`)
- `CIUpgrade` (`*bool`)
- `SSHKeys` (`string`)
- `IPConfig0` (`string`)
- `IPConfig1` (`string`)
- `Nameserver` (`string`)
- `SearchDomain` (`string`)
- `CICustom` (`string`)

#### `type ClusterStatusEntry` (struct)

```go
type ClusterStatusEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	IP      string `json:"ip,omitempty"`
	NodeID  int    `json:"nodeid,omitempty"`
	Online  int    `json:"online,omitempty"`
	Local   int    `json:"local,omitempty"`
	Quorate int    `json:"quorate,omitempty"`
	Nodes   int    `json:"nodes,omitempty"`
	Version int    `json:"version,omitempty"`
	Level   string `json:"level,omitempty"`
}
```

ClusterStatusEntry represents an item returned by GET /cluster/status (cluster metadata or node entry).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name"``
- `Type` (`string`) — tag ``json:"type"``
- `IP` (`string`) — tag ``json:"ip,omitempty"``
- `NodeID` (`int`) — tag ``json:"nodeid,omitempty"``
- `Online` (`int`) — tag ``json:"online,omitempty"``
- `Local` (`int`) — tag ``json:"local,omitempty"``
- `Quorate` (`int`) — tag ``json:"quorate,omitempty"``
- `Nodes` (`int`) — tag ``json:"nodes,omitempty"``
- `Version` (`int`) — tag ``json:"version,omitempty"``
- `Level` (`string`) — tag ``json:"level,omitempty"``

#### `type Config` (struct)

```go
type Config struct {
	// BaseURL is the root URL of the Proxmox VE node or cluster (e.g. "https://pve.example.com:8006").
	// Both root URLs and URLs ending with "/api2/json" are accepted.
	BaseURL string

	// TokenID is the Proxmox API Token identifier in "<user>@<realm>!<tokenid>" format
	// (e.g. "automation@pam!gosdk").
	TokenID string

	// TokenSecret is the UUID/secret value paired with TokenID.
	// It is automatically redacted from all errors and logs produced by Client.
	TokenSecret string

	// TLSConfig optionally configures TLS verification (e.g. custom RootCAs for internal Proxmox clusters).
	// When HTTPClient is nil, Client clones TLSConfig onto a dedicated http.Transport.
	TLSConfig *tls.Config

	// HTTPClient optionally overrides the underlying HTTP client.
	// If nil, a dedicated http.Client with a 30s timeout and cloned transport is created.
	HTTPClient *http.Client

	// PollInterval sets the polling cadence used by WaitTask when waiting for background UPIDs.
	// Defaults to 500ms if zero or negative.
	PollInterval time.Duration

	// Logger is an optional diagnostic callback receiving pre-redacted request/response summaries.
	Logger func(msg string)
}
```

Config configures a Proxmox VE REST API [Client].

**Campos:**

- `BaseURL` (`string`): BaseURL is the root URL of the Proxmox VE node or cluster (e.g. "https://pve.example.com:8006").
- `TokenID` (`string`): TokenID is the Proxmox API Token identifier in "<user>@<realm>!<tokenid>" format
- `TokenSecret` (`string`): TokenSecret is the UUID/secret value paired with TokenID.
- `TLSConfig` (`*tls.Config`): TLSConfig optionally configures TLS verification (e.g. custom RootCAs for internal Proxmox clusters).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.
- `PollInterval` (`time.Duration`): PollInterval sets the polling cadence used by WaitTask when waiting for background UPIDs.
- `Logger` (`func(msg string)`): Logger is an optional diagnostic callback receiving pre-redacted request/response summaries.

**Métodos:**

```go
func (c Config) String() string
```

- **Retornos:** `string`

String returns a safe textual representation of Config with TokenSecret redacted.

#### `type CreateSnapshotRequest` (struct)

```go
type CreateSnapshotRequest struct {
	Name        string
	Description string
	VMState     bool
}
```

CreateSnapshotRequest configures POST /nodes/{node}/qemu/{vmid}/snapshot.

**Campos:**

- `Name` (`string`)
- `Description` (`string`)
- `VMState` (`bool`)

#### `type FirewallRule` (struct)

```go
type FirewallRule struct {
	Pos       int    `json:"pos"`
	Type      string `json:"type"`   // "in", "out", or "group"
	Action    string `json:"action"` // "ACCEPT", "DROP", "REJECT", or security group name
	Enable    int    `json:"enable"`
	Proto     string `json:"proto,omitempty"`
	Source    string `json:"source,omitempty"`
	Dest      string `json:"dest,omitempty"`
	Sport     string `json:"sport,omitempty"`
	Dport     string `json:"dport,omitempty"`
	IFace     string `json:"iface,omitempty"`
	Macro     string `json:"macro,omitempty"`
	Log       string `json:"log,omitempty"`
	Comment   string `json:"comment,omitempty"`
	IPVersion int    `json:"ipversion,omitempty"`
	Digest    string `json:"digest,omitempty"`
}
```

FirewallRule represents a Proxmox VE firewall rule on a node (/nodes/{node}/firewall/rules).

**Campos:**

- `Pos` (`int`) — tag ``json:"pos"``
- `Type` (`string`) — tag ``json:"type"``: "in", "out", or "group"
- `Action` (`string`) — tag ``json:"action"``: "ACCEPT", "DROP", "REJECT", or security group name
- `Enable` (`int`) — tag ``json:"enable"``
- `Proto` (`string`) — tag ``json:"proto,omitempty"``
- `Source` (`string`) — tag ``json:"source,omitempty"``
- `Dest` (`string`) — tag ``json:"dest,omitempty"``
- `Sport` (`string`) — tag ``json:"sport,omitempty"``
- `Dport` (`string`) — tag ``json:"dport,omitempty"``
- `IFace` (`string`) — tag ``json:"iface,omitempty"``
- `Macro` (`string`) — tag ``json:"macro,omitempty"``
- `Log` (`string`) — tag ``json:"log,omitempty"``
- `Comment` (`string`) — tag ``json:"comment,omitempty"``
- `IPVersion` (`int`) — tag ``json:"ipversion,omitempty"``
- `Digest` (`string`) — tag ``json:"digest,omitempty"``

#### `type LXCSummary` (struct)

```go
type LXCSummary struct {
	VMID     int     `json:"vmid"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	Type     string  `json:"type,omitempty"`
	CPU      float64 `json:"cpu,omitempty"`
	CPUs     int     `json:"cpus,omitempty"`
	Mem      int64   `json:"mem,omitempty"`
	MaxMem   int64   `json:"maxmem,omitempty"`
	Swap     int64   `json:"swap,omitempty"`
	MaxSwap  int64   `json:"maxswap,omitempty"`
	Disk     int64   `json:"disk,omitempty"`
	MaxDisk  int64   `json:"maxdisk,omitempty"`
	Uptime   int64   `json:"uptime,omitempty"`
	Tags     string  `json:"tags,omitempty"`
	Template int     `json:"template,omitempty"`
	Lock     string  `json:"lock,omitempty"`
}
```

LXCSummary represents an LXC container entry returned by GET /nodes/{node}/lxc.

**Campos:**

- `VMID` (`int`) — tag ``json:"vmid"``
- `Name` (`string`) — tag ``json:"name"``
- `Status` (`string`) — tag ``json:"status"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `CPU` (`float64`) — tag ``json:"cpu,omitempty"``
- `CPUs` (`int`) — tag ``json:"cpus,omitempty"``
- `Mem` (`int64`) — tag ``json:"mem,omitempty"``
- `MaxMem` (`int64`) — tag ``json:"maxmem,omitempty"``
- `Swap` (`int64`) — tag ``json:"swap,omitempty"``
- `MaxSwap` (`int64`) — tag ``json:"maxswap,omitempty"``
- `Disk` (`int64`) — tag ``json:"disk,omitempty"``
- `MaxDisk` (`int64`) — tag ``json:"maxdisk,omitempty"``
- `Uptime` (`int64`) — tag ``json:"uptime,omitempty"``
- `Tags` (`string`) — tag ``json:"tags,omitempty"``
- `Template` (`int`) — tag ``json:"template,omitempty"``
- `Lock` (`string`) — tag ``json:"lock,omitempty"``

#### `type MemoryUsage` (struct)

```go
type MemoryUsage struct {
	Total int64 `json:"total"`
	Used  int64 `json:"used"`
	Free  int64 `json:"free"`
}
```

MemoryUsage holds memory metrics reported by Proxmox node status endpoints.

**Campos:**

- `Total` (`int64`) — tag ``json:"total"``
- `Used` (`int64`) — tag ``json:"used"``
- `Free` (`int64`) — tag ``json:"free"``

#### `type NodeStatus` (struct)

```go
type NodeStatus struct {
	CPU        float64     `json:"cpu"`
	Uptime     int64       `json:"uptime"`
	PVEVersion string      `json:"pveversion,omitempty"`
	KVersion   string      `json:"kversion,omitempty"`
	LoadAvg    []string    `json:"loadavg,omitempty"`
	Memory     MemoryUsage `json:"memory"`
	Swap       MemoryUsage `json:"swap,omitempty"`
	RootFS     RootFSUsage `json:"rootfs,omitempty"`
	CPUInfo    CPUInfo     `json:"cpuinfo,omitempty"`
	Wait       float64     `json:"wait,omitempty"`
}
```

NodeStatus represents detailed host telemetry returned by GET /nodes/{node}/status.

**Campos:**

- `CPU` (`float64`) — tag ``json:"cpu"``
- `Uptime` (`int64`) — tag ``json:"uptime"``
- `PVEVersion` (`string`) — tag ``json:"pveversion,omitempty"``
- `KVersion` (`string`) — tag ``json:"kversion,omitempty"``
- `LoadAvg` (`[]string`) — tag ``json:"loadavg,omitempty"``
- `Memory` (`MemoryUsage`) — tag ``json:"memory"``
- `Swap` (`MemoryUsage`) — tag ``json:"swap,omitempty"``
- `RootFS` (`RootFSUsage`) — tag ``json:"rootfs,omitempty"``
- `CPUInfo` (`CPUInfo`) — tag ``json:"cpuinfo,omitempty"``
- `Wait` (`float64`) — tag ``json:"wait,omitempty"``

#### `type NodeSummary` (struct)

```go
type NodeSummary struct {
	Node           string  `json:"node"`
	Status         string  `json:"status"`
	ID             string  `json:"id,omitempty"`
	Type           string  `json:"type,omitempty"`
	Level          string  `json:"level,omitempty"`
	CPU            float64 `json:"cpu,omitempty"`
	MaxCPU         int     `json:"maxcpu,omitempty"`
	Mem            int64   `json:"mem,omitempty"`
	MaxMem         int64   `json:"maxmem,omitempty"`
	Disk           int64   `json:"disk,omitempty"`
	MaxDisk        int64   `json:"maxdisk,omitempty"`
	Uptime         int64   `json:"uptime,omitempty"`
	SSLFingerprint string  `json:"ssl_fingerprint,omitempty"`
}
```

NodeSummary represents a Proxmox node entry returned by GET /nodes.

**Campos:**

- `Node` (`string`) — tag ``json:"node"``
- `Status` (`string`) — tag ``json:"status"``
- `ID` (`string`) — tag ``json:"id,omitempty"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Level` (`string`) — tag ``json:"level,omitempty"``
- `CPU` (`float64`) — tag ``json:"cpu,omitempty"``
- `MaxCPU` (`int`) — tag ``json:"maxcpu,omitempty"``
- `Mem` (`int64`) — tag ``json:"mem,omitempty"``
- `MaxMem` (`int64`) — tag ``json:"maxmem,omitempty"``
- `Disk` (`int64`) — tag ``json:"disk,omitempty"``
- `MaxDisk` (`int64`) — tag ``json:"maxdisk,omitempty"``
- `Uptime` (`int64`) — tag ``json:"uptime,omitempty"``
- `SSLFingerprint` (`string`) — tag ``json:"ssl_fingerprint,omitempty"``

#### `type RootFSUsage` (struct)

```go
type RootFSUsage struct {
	Total int64 `json:"total"`
	Used  int64 `json:"used"`
	Free  int64 `json:"free"`
	Avail int64 `json:"avail,omitempty"`
}
```

RootFSUsage holds root filesystem usage reported by Proxmox node status endpoints.

**Campos:**

- `Total` (`int64`) — tag ``json:"total"``
- `Used` (`int64`) — tag ``json:"used"``
- `Free` (`int64`) — tag ``json:"free"``
- `Avail` (`int64`) — tag ``json:"avail,omitempty"``

#### `type ShutdownOptions` (struct)

```go
type ShutdownOptions struct {
	TimeoutSeconds int
	ForceStop      bool
	KeepActive     bool
	SkipLock       bool
}
```

ShutdownOptions configures graceful VM shutdown parameters.

**Campos:**

- `TimeoutSeconds` (`int`)
- `ForceStop` (`bool`)
- `KeepActive` (`bool`)
- `SkipLock` (`bool`)

#### `type SnapshotSummary` (struct)

```go
type SnapshotSummary struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parent      string `json:"parent,omitempty"`
	SnapTime    int64  `json:"snaptime,omitempty"`
	VMState     int    `json:"vmstate,omitempty"`
}
```

SnapshotSummary represents a QEMU VM snapshot returned by GET /nodes/{node}/qemu/{vmid}/snapshot.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Parent` (`string`) — tag ``json:"parent,omitempty"``
- `SnapTime` (`int64`) — tag ``json:"snaptime,omitempty"``
- `VMState` (`int`) — tag ``json:"vmstate,omitempty"``

#### `type StorageContentItem` (struct)

```go
type StorageContentItem struct {
	VolID     string `json:"volid"`
	Content   string `json:"content"`
	Format    string `json:"format,omitempty"`
	Size      int64  `json:"size,omitempty"`
	Used      int64  `json:"used,omitempty"`
	VMID      int    `json:"vmid,omitempty"`
	CTime     int64  `json:"ctime,omitempty"`
	Notes     string `json:"notes,omitempty"`
	Protected int    `json:"protected,omitempty"`
	Parent    string `json:"parent,omitempty"`
}
```

StorageContentItem represents a volume, ISO, template, or backup inside GET /nodes/{node}/storage/{storage}/content.

**Campos:**

- `VolID` (`string`) — tag ``json:"volid"``
- `Content` (`string`) — tag ``json:"content"``
- `Format` (`string`) — tag ``json:"format,omitempty"``
- `Size` (`int64`) — tag ``json:"size,omitempty"``
- `Used` (`int64`) — tag ``json:"used,omitempty"``
- `VMID` (`int`) — tag ``json:"vmid,omitempty"``
- `CTime` (`int64`) — tag ``json:"ctime,omitempty"``
- `Notes` (`string`) — tag ``json:"notes,omitempty"``
- `Protected` (`int`) — tag ``json:"protected,omitempty"``
- `Parent` (`string`) — tag ``json:"parent,omitempty"``

#### `type StorageSummary` (struct)

```go
type StorageSummary struct {
	Storage      string  `json:"storage"`
	Type         string  `json:"type"`
	Content      string  `json:"content,omitempty"`
	Active       int     `json:"active,omitempty"`
	Enabled      int     `json:"enabled,omitempty"`
	Shared       int     `json:"shared,omitempty"`
	Used         int64   `json:"used,omitempty"`
	Avail        int64   `json:"avail,omitempty"`
	Total        int64   `json:"total,omitempty"`
	UsedFraction float64 `json:"used_fraction,omitempty"`
}
```

StorageSummary represents a storage pool returned by GET /nodes/{node}/storage.

**Campos:**

- `Storage` (`string`) — tag ``json:"storage"``
- `Type` (`string`) — tag ``json:"type"``
- `Content` (`string`) — tag ``json:"content,omitempty"``
- `Active` (`int`) — tag ``json:"active,omitempty"``
- `Enabled` (`int`) — tag ``json:"enabled,omitempty"``
- `Shared` (`int`) — tag ``json:"shared,omitempty"``
- `Used` (`int64`) — tag ``json:"used,omitempty"``
- `Avail` (`int64`) — tag ``json:"avail,omitempty"``
- `Total` (`int64`) — tag ``json:"total,omitempty"``
- `UsedFraction` (`float64`) — tag ``json:"used_fraction,omitempty"``

#### `type TaskError` (struct)

```go
type TaskError struct {
	Node       string
	UPID       string
	ExitStatus string
}
```

TaskError is returned by [Client.WaitTask] when a background task completes with an exitstatus other than "OK".

**Campos:**

- `Node` (`string`)
- `UPID` (`string`)
- `ExitStatus` (`string`)

**Métodos:**

```go
func (e *TaskError) Error() string
```

- **Retornos:** `string`

Error formats the failed Proxmox UPID task details.

```go
func (e *TaskError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns [ErrTaskFailed] so callers can match with errors.Is(err, ErrTaskFailed).

#### `type TaskListOptions` (struct)

```go
type TaskListOptions struct {
	Start      int
	Limit      int
	VMID       int
	ErrorsOnly bool
	Source     string
	TypeFilter string
	Status     string
}
```

TaskListOptions filters background tasks in [Client.ListTasks].

**Campos:**

- `Start` (`int`)
- `Limit` (`int`)
- `VMID` (`int`)
- `ErrorsOnly` (`bool`)
- `Source` (`string`)
- `TypeFilter` (`string`)
- `Status` (`string`)

#### `type TaskStatus` (struct)

```go
type TaskStatus struct {
	UPID       string `json:"upid"`
	Node       string `json:"node"`
	PID        int    `json:"pid,omitempty"`
	PStart     int64  `json:"pstart,omitempty"`
	StartTime  int64  `json:"starttime,omitempty"`
	Type       string `json:"type,omitempty"`
	ID         string `json:"id,omitempty"`
	User       string `json:"user,omitempty"`
	Status     string `json:"status"`
	ExitStatus string `json:"exitstatus,omitempty"`
}
```

TaskStatus represents the live or final status returned by GET /nodes/{node}/tasks/{upid}/status.

**Campos:**

- `UPID` (`string`) — tag ``json:"upid"``
- `Node` (`string`) — tag ``json:"node"``
- `PID` (`int`) — tag ``json:"pid,omitempty"``
- `PStart` (`int64`) — tag ``json:"pstart,omitempty"``
- `StartTime` (`int64`) — tag ``json:"starttime,omitempty"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `ID` (`string`) — tag ``json:"id,omitempty"``
- `User` (`string`) — tag ``json:"user,omitempty"``
- `Status` (`string`) — tag ``json:"status"``
- `ExitStatus` (`string`) — tag ``json:"exitstatus,omitempty"``

#### `type TaskSummary` (struct)

```go
type TaskSummary struct {
	UPID       string `json:"upid"`
	Node       string `json:"node"`
	PID        int    `json:"pid,omitempty"`
	PStart     int64  `json:"pstart,omitempty"`
	StartTime  int64  `json:"starttime,omitempty"`
	EndTime    int64  `json:"endtime,omitempty"`
	Type       string `json:"type,omitempty"`
	ID         string `json:"id,omitempty"`
	User       string `json:"user,omitempty"`
	Status     string `json:"status,omitempty"`
	ExitStatus string `json:"exitstatus,omitempty"`
}
```

TaskSummary represents a Proxmox task record in GET /nodes/{node}/tasks.

**Campos:**

- `UPID` (`string`) — tag ``json:"upid"``
- `Node` (`string`) — tag ``json:"node"``
- `PID` (`int`) — tag ``json:"pid,omitempty"``
- `PStart` (`int64`) — tag ``json:"pstart,omitempty"``
- `StartTime` (`int64`) — tag ``json:"starttime,omitempty"``
- `EndTime` (`int64`) — tag ``json:"endtime,omitempty"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `ID` (`string`) — tag ``json:"id,omitempty"``
- `User` (`string`) — tag ``json:"user,omitempty"``
- `Status` (`string`) — tag ``json:"status,omitempty"``
- `ExitStatus` (`string`) — tag ``json:"exitstatus,omitempty"``

#### `type VMStatus` (struct)

```go
type VMStatus struct {
	VMID       int     `json:"vmid"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	QMPStatus  string  `json:"qmpstatus,omitempty"`
	CPU        float64 `json:"cpu,omitempty"`
	CPUs       int     `json:"cpus,omitempty"`
	Mem        int64   `json:"mem,omitempty"`
	MaxMem     int64   `json:"maxmem,omitempty"`
	Disk       int64   `json:"disk,omitempty"`
	MaxDisk    int64   `json:"maxdisk,omitempty"`
	Uptime     int64   `json:"uptime,omitempty"`
	PID        int     `json:"pid,omitempty"`
	Agent      int     `json:"agent,omitempty"`
	NetIn      int64   `json:"netin,omitempty"`
	NetOut     int64   `json:"netout,omitempty"`
	Tags       string  `json:"tags,omitempty"`
	Lock       string  `json:"lock,omitempty"`
	RunningCPU string  `json:"running-cpu,omitempty"`
}
```

VMStatus represents live runtime state returned by GET /nodes/{node}/qemu/{vmid}/status/current.

**Campos:**

- `VMID` (`int`) — tag ``json:"vmid"``
- `Name` (`string`) — tag ``json:"name"``
- `Status` (`string`) — tag ``json:"status"``
- `QMPStatus` (`string`) — tag ``json:"qmpstatus,omitempty"``
- `CPU` (`float64`) — tag ``json:"cpu,omitempty"``
- `CPUs` (`int`) — tag ``json:"cpus,omitempty"``
- `Mem` (`int64`) — tag ``json:"mem,omitempty"``
- `MaxMem` (`int64`) — tag ``json:"maxmem,omitempty"``
- `Disk` (`int64`) — tag ``json:"disk,omitempty"``
- `MaxDisk` (`int64`) — tag ``json:"maxdisk,omitempty"``
- `Uptime` (`int64`) — tag ``json:"uptime,omitempty"``
- `PID` (`int`) — tag ``json:"pid,omitempty"``
- `Agent` (`int`) — tag ``json:"agent,omitempty"``
- `NetIn` (`int64`) — tag ``json:"netin,omitempty"``
- `NetOut` (`int64`) — tag ``json:"netout,omitempty"``
- `Tags` (`string`) — tag ``json:"tags,omitempty"``
- `Lock` (`string`) — tag ``json:"lock,omitempty"``
- `RunningCPU` (`string`) — tag ``json:"running-cpu,omitempty"``

#### `type VMSummary` (struct)

```go
type VMSummary struct {
	VMID      int     `json:"vmid"`
	Name      string  `json:"name"`
	Status    string  `json:"status"`
	CPU       float64 `json:"cpu,omitempty"`
	CPUs      int     `json:"cpus,omitempty"`
	Mem       int64   `json:"mem,omitempty"`
	MaxMem    int64   `json:"maxmem,omitempty"`
	Disk      int64   `json:"disk,omitempty"`
	MaxDisk   int64   `json:"maxdisk,omitempty"`
	Uptime    int64   `json:"uptime,omitempty"`
	PID       int     `json:"pid,omitempty"`
	NetIn     int64   `json:"netin,omitempty"`
	NetOut    int64   `json:"netout,omitempty"`
	DiskRead  int64   `json:"diskread,omitempty"`
	DiskWrite int64   `json:"diskwrite,omitempty"`
	Tags      string  `json:"tags,omitempty"`
	Template  int     `json:"template,omitempty"`
	Lock      string  `json:"lock,omitempty"`
}
```

VMSummary represents a QEMU virtual machine in GET /nodes/{node}/qemu.

**Campos:**

- `VMID` (`int`) — tag ``json:"vmid"``
- `Name` (`string`) — tag ``json:"name"``
- `Status` (`string`) — tag ``json:"status"``
- `CPU` (`float64`) — tag ``json:"cpu,omitempty"``
- `CPUs` (`int`) — tag ``json:"cpus,omitempty"``
- `Mem` (`int64`) — tag ``json:"mem,omitempty"``
- `MaxMem` (`int64`) — tag ``json:"maxmem,omitempty"``
- `Disk` (`int64`) — tag ``json:"disk,omitempty"``
- `MaxDisk` (`int64`) — tag ``json:"maxdisk,omitempty"``
- `Uptime` (`int64`) — tag ``json:"uptime,omitempty"``
- `PID` (`int`) — tag ``json:"pid,omitempty"``
- `NetIn` (`int64`) — tag ``json:"netin,omitempty"``
- `NetOut` (`int64`) — tag ``json:"netout,omitempty"``
- `DiskRead` (`int64`) — tag ``json:"diskread,omitempty"``
- `DiskWrite` (`int64`) — tag ``json:"diskwrite,omitempty"``
- `Tags` (`string`) — tag ``json:"tags,omitempty"``
- `Template` (`int`) — tag ``json:"template,omitempty"``
- `Lock` (`string`) — tag ``json:"lock,omitempty"``


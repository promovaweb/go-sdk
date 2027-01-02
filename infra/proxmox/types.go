package proxmox

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Sentinel errors returned by the Proxmox VE client.
var (
	// ErrInvalidConfig indicates missing or malformed client configuration (BaseURL, TokenID, or TokenSecret).
	ErrInvalidConfig = errors.New("proxmox: invalid client configuration")
	// ErrInvalidIdentifier indicates an empty or unsafe path segment (node, storage, or snapshot name).
	ErrInvalidIdentifier = errors.New("proxmox: invalid identifier")
	// ErrInvalidVMID indicates a VM or LXC numeric identifier outside the valid Proxmox range (>= 100 or >= 1).
	ErrInvalidVMID = errors.New("proxmox: invalid vmid")
	// ErrInvalidUPID indicates an empty or unsafe Proxmox task UPID.
	ErrInvalidUPID = errors.New("proxmox: invalid task upid")
	// ErrTaskFailed indicates a Proxmox background task stopped with a non-OK exitstatus.
	ErrTaskFailed = errors.New("proxmox: background task failed")
)

// Config configures a Proxmox VE REST API [Client].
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

// String returns a safe textual representation of Config with TokenSecret redacted.
func (c Config) String() string {
	secret := ""
	if c.TokenSecret != "" {
		secret = "[REDACTED]"
	}
	return fmt.Sprintf("proxmox.Config{BaseURL:%q, TokenID:%q, TokenSecret:%q}", c.BaseURL, c.TokenID, secret)
}

// APIError represents a non-2xx HTTP response returned by the Proxmox VE REST API.
// All fields are sanitized so TokenSecret never appears in Message, Body, or Error().
type APIError struct {
	StatusCode int               `json:"status_code"`
	Status     string            `json:"status"`
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	Message    string            `json:"message,omitempty"`
	Errors     map[string]string `json:"errors,omitempty"`
	Body       string            `json:"body,omitempty"`
}

// Error formats the Proxmox API error into a concise, secret-redacted diagnostic message.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var details []string
	if e.Message != "" {
		details = append(details, e.Message)
	}
	if len(e.Errors) > 0 {
		keys := make([]string, 0, len(e.Errors))
		for k := range e.Errors {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			details = append(details, fmt.Sprintf("%s=%s", k, e.Errors[k]))
		}
	}
	if len(details) == 0 && e.Body != "" {
		details = append(details, e.Body)
	}
	if len(details) > 0 {
		return fmt.Sprintf("proxmox: %s %s returned HTTP %d: %s", e.Method, e.Path, e.StatusCode, strings.Join(details, "; "))
	}
	return fmt.Sprintf("proxmox: %s %s returned HTTP %d (%s)", e.Method, e.Path, e.StatusCode, e.Status)
}

// TaskError is returned by [Client.WaitTask] when a background task completes with an exitstatus other than "OK".
type TaskError struct {
	Node       string
	UPID       string
	ExitStatus string
}

// Error formats the failed Proxmox UPID task details.
func (e *TaskError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("proxmox: task %s on node %s failed with exitstatus %q", e.UPID, e.Node, e.ExitStatus)
}

// Unwrap returns [ErrTaskFailed] so callers can match with errors.Is(err, ErrTaskFailed).
func (e *TaskError) Unwrap() error {
	return ErrTaskFailed
}

// ClusterStatusEntry represents an item returned by GET /cluster/status (cluster metadata or node entry).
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

// NodeSummary represents a Proxmox node entry returned by GET /nodes.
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

// MemoryUsage holds memory metrics reported by Proxmox node status endpoints.
type MemoryUsage struct {
	Total int64 `json:"total"`
	Used  int64 `json:"used"`
	Free  int64 `json:"free"`
}

// RootFSUsage holds root filesystem usage reported by Proxmox node status endpoints.
type RootFSUsage struct {
	Total int64 `json:"total"`
	Used  int64 `json:"used"`
	Free  int64 `json:"free"`
	Avail int64 `json:"avail,omitempty"`
}

// CPUInfo describes host processor topology on a Proxmox node.
type CPUInfo struct {
	Cores   int    `json:"cores,omitempty"`
	CPUs    int    `json:"cpus,omitempty"`
	Sockets int    `json:"sockets,omitempty"`
	Model   string `json:"model,omitempty"`
	MHz     string `json:"mhz,omitempty"`
	HVM     string `json:"hvm,omitempty"`
}

// NodeStatus represents detailed host telemetry returned by GET /nodes/{node}/status.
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

// TaskListOptions filters background tasks in [Client.ListTasks].
type TaskListOptions struct {
	Start      int
	Limit      int
	VMID       int
	ErrorsOnly bool
	Source     string
	TypeFilter string
	Status     string
}

// TaskSummary represents a Proxmox task record in GET /nodes/{node}/tasks.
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

// TaskStatus represents the live or final status returned by GET /nodes/{node}/tasks/{upid}/status.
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

// VMSummary represents a QEMU virtual machine in GET /nodes/{node}/qemu.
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

// VMStatus represents live runtime state returned by GET /nodes/{node}/qemu/{vmid}/status/current.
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

// ShutdownOptions configures graceful VM shutdown parameters.
type ShutdownOptions struct {
	TimeoutSeconds int
	ForceStop      bool
	KeepActive     bool
	SkipLock       bool
}

// CloneVMRequest configures POST /nodes/{node}/qemu/{vmid}/clone.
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

// CloudInitConfig configures Cloud-Init drive settings via PUT /nodes/{node}/qemu/{vmid}/config.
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

// LXCSummary represents an LXC container entry returned by GET /nodes/{node}/lxc.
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

// SnapshotSummary represents a QEMU VM snapshot returned by GET /nodes/{node}/qemu/{vmid}/snapshot.
type SnapshotSummary struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parent      string `json:"parent,omitempty"`
	SnapTime    int64  `json:"snaptime,omitempty"`
	VMState     int    `json:"vmstate,omitempty"`
}

// CreateSnapshotRequest configures POST /nodes/{node}/qemu/{vmid}/snapshot.
type CreateSnapshotRequest struct {
	Name        string
	Description string
	VMState     bool
}

// BackupRequest configures a `vzdump` backup task via POST /nodes/{node}/vzdump.
type BackupRequest struct {
	VMID           int
	Storage        string
	Mode           string // "snapshot", "suspend", or "stop"
	Compress       string // "zstd", "gzip", "lzo", or "0"
	NotesTemplate  string
	Protected      bool
	RemoveOld      *bool
	MailTo         string
	MailNotification string
}

// StorageSummary represents a storage pool returned by GET /nodes/{node}/storage.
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

// StorageContentItem represents a volume, ISO, template, or backup inside GET /nodes/{node}/storage/{storage}/content.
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

// FirewallRule represents a Proxmox VE firewall rule on a node (/nodes/{node}/firewall/rules).
type FirewallRule struct {
	Pos      int    `json:"pos"`
	Type     string `json:"type"`   // "in", "out", or "group"
	Action   string `json:"action"` // "ACCEPT", "DROP", "REJECT", or security group name
	Enable   int    `json:"enable"`
	Proto    string `json:"proto,omitempty"`
	Source   string `json:"source,omitempty"`
	Dest     string `json:"dest,omitempty"`
	Sport    string `json:"sport,omitempty"`
	Dport    string `json:"dport,omitempty"`
	IFace    string `json:"iface,omitempty"`
	Macro    string `json:"macro,omitempty"`
	Log      string `json:"log,omitempty"`
	Comment  string `json:"comment,omitempty"`
	IPVersion int   `json:"ipversion,omitempty"`
	Digest   string `json:"digest,omitempty"`
}

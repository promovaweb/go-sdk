package docker

import (
	"errors"
	"fmt"
	"time"
)

const (
	// DefaultUnixSocket is the standard Unix domain socket path for Docker Engine.
	DefaultUnixSocket = "/var/run/docker.sock"

	// DefaultAPIVersion is the default Docker Engine REST API version prefix.
	DefaultAPIVersion = "v1.45"

	// StreamStdin identifies stdin frames (0) in Docker's multiplexed stream.
	StreamStdin StreamType = 0
	// StreamStdout identifies stdout frames (1) in Docker's multiplexed stream.
	StreamStdout StreamType = 1
	// StreamStderr identifies stderr frames (2) in Docker's multiplexed stream.
	StreamStderr StreamType = 2
	// StreamSystemErr identifies system error frames (3) in Docker's multiplexed stream.
	StreamSystemErr StreamType = 3
)

// Sentinel errors returned by Client validation helpers.
var (
	ErrEmptyID        = errors.New("docker: resource id or name is required")
	ErrInvalidBaseURL = errors.New("docker: invalid base URL")
	ErrGlobalService  = errors.New("docker: cannot scale a global mode swarm service")
)

// StreamType represents the 1-byte stream selector in Docker's 8-byte log header.
type StreamType byte

// String returns a human-readable stream name ("stdin", "stdout", "stderr", "systemerr").
func (s StreamType) String() string {
	switch s {
	case StreamStdin:
		return "stdin"
	case StreamStdout:
		return "stdout"
	case StreamStderr:
		return "stderr"
	case StreamSystemErr:
		return "systemerr"
	default:
		return fmt.Sprintf("unknown(%d)", byte(s))
	}
}

// APIError represents a non-2xx HTTP response returned by the Docker Engine API.
type APIError struct {
	StatusCode int
	Message    string
	Endpoint   string
}

// Error formats the HTTP status code, endpoint, and daemon error message.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message != "" {
		return fmt.Sprintf("docker api error (status %d on %s): %s", e.StatusCode, e.Endpoint, e.Message)
	}
	return fmt.Sprintf("docker api error (status %d on %s)", e.StatusCode, e.Endpoint)
}

// IsNotFound reports whether err is a Docker APIError with HTTP 404 Not Found.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 404
}

// IsConflict reports whether err is a Docker APIError with HTTP 409 Conflict.
func IsConflict(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 409
}

// PingResponse holds metadata returned by GET /_ping.
type PingResponse struct {
	Status       string
	APIVersion   string
	OSType       string
	Experimental bool
	Builder      string
	Swarm        string
}

// SystemInfo describes the Docker Engine host and daemon state from GET /info.
type SystemInfo struct {
	ID                string      `json:"ID"`
	Name              string      `json:"Name"`
	ServerVersion     string      `json:"ServerVersion"`
	OperatingSystem   string      `json:"OperatingSystem"`
	OSType            string      `json:"OSType"`
	Architecture      string      `json:"Architecture"`
	KernelVersion     string      `json:"KernelVersion"`
	NCPU              int         `json:"NCPU"`
	MemTotal          int64       `json:"MemTotal"`
	Containers        int         `json:"Containers"`
	ContainersRunning int         `json:"ContainersRunning"`
	ContainersPaused  int         `json:"ContainersPaused"`
	ContainersStopped int         `json:"ContainersStopped"`
	Images            int         `json:"Images"`
	Driver            string      `json:"Driver"`
	DockerRootDir     string      `json:"DockerRootDir"`
	Labels            []string    `json:"Labels,omitempty"`
	Swarm             SwarmStatus `json:"Swarm"`
}

// SwarmStatus summarizes local Swarm participation inside SystemInfo.
type SwarmStatus struct {
	NodeID           string     `json:"NodeID"`
	NodeAddr         string     `json:"NodeAddr"`
	LocalNodeState   string     `json:"LocalNodeState"`
	ControlAvailable bool       `json:"ControlAvailable"`
	Error            string     `json:"Error"`
	Nodes            int        `json:"Nodes"`
	Managers         int        `json:"Managers"`
	Cluster          *SwarmInfo `json:"Cluster,omitempty"`
}

// ListContainersOptions configures GET /containers/json.
type ListContainersOptions struct {
	All     bool
	Limit   int
	Size    bool
	Filters map[string][]string
}

// PortSummary describes an exposed/published port on a listed container.
type PortSummary struct {
	IP          string `json:"IP,omitempty"`
	PrivatePort uint16 `json:"PrivatePort"`
	PublicPort  uint16 `json:"PublicPort,omitempty"`
	Type        string `json:"Type"`
}

// ContainerSummary represents a single entry returned by ListContainers.
type ContainerSummary struct {
	ID      string            `json:"Id"`
	Names   []string          `json:"Names"`
	Image   string            `json:"Image"`
	ImageID string            `json:"ImageID"`
	Command string            `json:"Command"`
	Created int64             `json:"Created"`
	Ports   []PortSummary     `json:"Ports,omitempty"`
	SizeRw  int64             `json:"SizeRw,omitempty"`
	SizeFs  int64             `json:"SizeRootFs,omitempty"`
	Labels  map[string]string `json:"Labels,omitempty"`
	State   string            `json:"State"`
	Status  string            `json:"Status"`
}

// ContainerState holds runtime state fields inside ContainerDetail.
type ContainerState struct {
	Status     string `json:"Status"`
	Running    bool   `json:"Running"`
	Paused     bool   `json:"Paused"`
	Restarting bool   `json:"Restarting"`
	OOMKilled  bool   `json:"OOMKilled"`
	Dead       bool   `json:"Dead"`
	Pid        int    `json:"Pid"`
	ExitCode   int    `json:"ExitCode"`
	Error      string `json:"Error"`
	StartedAt  string `json:"StartedAt"`
	FinishedAt string `json:"FinishedAt"`
}

// PortBinding maps a host IP and port to a container port.
type PortBinding struct {
	HostIP   string `json:"HostIp,omitempty"`
	HostPort string `json:"HostPort,omitempty"`
}

// RestartPolicy configures automatic container restarts.
type RestartPolicy struct {
	Name              string `json:"Name,omitempty"`
	MaximumRetryCount int    `json:"MaximumRetryCount,omitempty"`
}

// HostConfig specifies host-level settings for container creation and inspection.
type HostConfig struct {
	Binds         []string                 `json:"Binds,omitempty"`
	NetworkMode   string                   `json:"NetworkMode,omitempty"`
	PortBindings  map[string][]PortBinding `json:"PortBindings,omitempty"`
	RestartPolicy RestartPolicy            `json:"RestartPolicy,omitempty"`
	AutoRemove    bool                     `json:"AutoRemove,omitempty"`
	Privileged    bool                     `json:"Privileged,omitempty"`
	Memory        int64                    `json:"Memory,omitempty"`
	NanoCPUs      int64                    `json:"NanoCPUs,omitempty"`
}

// ContainerConfig holds container process and image configuration.
type ContainerConfig struct {
	Hostname     string              `json:"Hostname,omitempty"`
	Domainname   string              `json:"Domainname,omitempty"`
	User         string              `json:"User,omitempty"`
	AttachStdin  bool                `json:"AttachStdin,omitempty"`
	AttachStdout bool                `json:"AttachStdout,omitempty"`
	AttachStderr bool                `json:"AttachStderr,omitempty"`
	ExposedPorts map[string]struct{} `json:"ExposedPorts,omitempty"`
	Tty          bool                `json:"Tty,omitempty"`
	OpenStdin    bool                `json:"OpenStdin,omitempty"`
	Env          []string            `json:"Env,omitempty"`
	Cmd          []string            `json:"Cmd,omitempty"`
	Entrypoint   []string            `json:"Entrypoint,omitempty"`
	Image        string              `json:"Image"`
	WorkingDir   string              `json:"WorkingDir,omitempty"`
	Labels       map[string]string   `json:"Labels,omitempty"`
	StopSignal   string              `json:"StopSignal,omitempty"`
}

// EndpointSettings describes container attachment to a single Docker network.
type EndpointSettings struct {
	NetworkID           string   `json:"NetworkID,omitempty"`
	EndpointID          string   `json:"EndpointID,omitempty"`
	Gateway             string   `json:"Gateway,omitempty"`
	IPAddress           string   `json:"IPAddress,omitempty"`
	IPPrefixLen         int      `json:"IPPrefixLen,omitempty"`
	MacAddress          string   `json:"MacAddress,omitempty"`
	Aliases             []string `json:"Aliases,omitempty"`
	GlobalIPv6Address   string   `json:"GlobalIPv6Address,omitempty"`
	GlobalIPv6PrefixLen int      `json:"GlobalIPv6PrefixLen,omitempty"`
}

// NetworkingConfig configures initial network attachments during CreateContainer.
type NetworkingConfig struct {
	EndpointsConfig map[string]*EndpointSettings `json:"EndpointsConfig,omitempty"`
}

// NetworkSettings reports network state inside ContainerDetail.
type NetworkSettings struct {
	Bridge    string                       `json:"Bridge,omitempty"`
	Gateway   string                       `json:"Gateway,omitempty"`
	IPAddress string                       `json:"IPAddress,omitempty"`
	Ports     map[string][]PortBinding     `json:"Ports,omitempty"`
	Networks  map[string]*EndpointSettings `json:"Networks,omitempty"`
}

// ContainerDetail represents the full inspection payload from GET /containers/{id}/json.
type ContainerDetail struct {
	ID              string          `json:"Id"`
	Created         string          `json:"Created"`
	Path            string          `json:"Path"`
	Args            []string        `json:"Args"`
	State           ContainerState  `json:"State"`
	Image           string          `json:"Image"`
	Name            string          `json:"Name"`
	RestartCount    int             `json:"RestartCount"`
	Driver          string          `json:"Driver"`
	Platform        string          `json:"Platform"`
	Config          ContainerConfig `json:"Config"`
	HostConfig      HostConfig      `json:"HostConfig"`
	NetworkSettings NetworkSettings `json:"NetworkSettings"`
}

// CreateContainerRequest defines the payload and query parameters for POST /containers/create.
type CreateContainerRequest struct {
	Name             string
	Platform         string
	Config           ContainerConfig
	HostConfig       *HostConfig
	NetworkingConfig *NetworkingConfig
}

// CreateContainerResponse holds the created container ID and daemon warnings.
type CreateContainerResponse struct {
	ID       string   `json:"Id"`
	Warnings []string `json:"Warnings"`
}

// StopContainerOptions configures POST /containers/{id}/stop and /restart.
type StopContainerOptions struct {
	// TimeoutSeconds is the number of seconds to wait before killing the container.
	// When nil, the daemon default timeout is used.
	TimeoutSeconds *int
	// Signal overrides the stop signal when supported by the daemon.
	Signal string
}

// RemoveContainerOptions configures DELETE /containers/{id}.
type RemoveContainerOptions struct {
	Force         bool
	RemoveVolumes bool
	RemoveLinks   bool
}

// LogOptions configures container and service log queries.
// When both ShowStdout and ShowStderr are false, both streams are requested automatically.
type LogOptions struct {
	ShowStdout bool
	ShowStderr bool
	Since      string
	Until      string
	Timestamps bool
	Tail       string
	Details    bool
	// TTY indicates that the container was created with Config.Tty = true,
	// meaning the response body is raw unmultiplexed output rather than 8-byte frames.
	TTY bool
}

// LogEntry represents a single demultiplexed log frame or raw TTY payload.
type LogEntry struct {
	Stream  StreamType
	Payload []byte
}

// Text returns the log payload as a string.
func (e LogEntry) Text() string {
	return string(e.Payload)
}

// ListImagesOptions configures GET /images/json.
type ListImagesOptions struct {
	All     bool
	Digests bool
	Filters map[string][]string
}

// ImageSummary represents a Docker image returned by ListImages.
type ImageSummary struct {
	ID          string            `json:"Id"`
	ParentID    string            `json:"ParentId"`
	RepoTags    []string          `json:"RepoTags"`
	RepoDigests []string          `json:"RepoDigests"`
	Created     int64             `json:"Created"`
	Size        int64             `json:"Size"`
	SharedSize  int64             `json:"SharedSize"`
	Labels      map[string]string `json:"Labels"`
	Containers  int64             `json:"Containers"`
}

// ListNetworksOptions configures GET /networks.
type ListNetworksOptions struct {
	Filters map[string][]string
}

// IPAMConfig describes a subnet/gateway block inside IPAM.
type IPAMConfig struct {
	Subnet  string `json:"Subnet,omitempty"`
	Gateway string `json:"Gateway,omitempty"`
}

// IPAM holds IP Address Management configuration for a Docker network.
type IPAM struct {
	Driver  string            `json:"Driver,omitempty"`
	Options map[string]string `json:"Options,omitempty"`
	Config  []IPAMConfig      `json:"Config,omitempty"`
}

// NetworkSummary represents a Docker network returned by ListNetworks.
type NetworkSummary struct {
	Name       string            `json:"Name"`
	ID         string            `json:"Id"`
	Created    string            `json:"Created"`
	Scope      string            `json:"Scope"`
	Driver     string            `json:"Driver"`
	EnableIPv6 bool              `json:"EnableIPv6"`
	IPAM       IPAM              `json:"IPAM"`
	Internal   bool              `json:"Internal"`
	Attachable bool              `json:"Attachable"`
	Ingress    bool              `json:"Ingress"`
	Options    map[string]string `json:"Options,omitempty"`
	Labels     map[string]string `json:"Labels,omitempty"`
}

// ListVolumesOptions configures GET /volumes.
type ListVolumesOptions struct {
	Filters map[string][]string
}

// VolumeSummary represents a Docker volume returned by ListVolumes.
type VolumeSummary struct {
	Name       string            `json:"Name"`
	Driver     string            `json:"Driver"`
	Mountpoint string            `json:"Mountpoint"`
	CreatedAt  string            `json:"CreatedAt,omitempty"`
	Status     map[string]any    `json:"Status,omitempty"`
	Labels     map[string]string `json:"Labels,omitempty"`
	Scope      string            `json:"Scope"`
	Options    map[string]string `json:"Options,omitempty"`
}

// VolumeListResponse wraps the GET /volumes response envelope.
type VolumeListResponse struct {
	Volumes  []VolumeSummary `json:"Volumes"`
	Warnings []string        `json:"Warnings"`
}

// ObjectVersion carries optimistic-concurrency version index for Swarm objects.
type ObjectVersion struct {
	Index uint64 `json:"Index"`
}

// SwarmSpec holds cluster-wide Swarm configuration inside SwarmInfo.
type SwarmSpec struct {
	Name   string            `json:"Name,omitempty"`
	Labels map[string]string `json:"Labels,omitempty"`
}

// JoinTokens contains worker and manager join tokens when returned by GET /swarm.
type JoinTokens struct {
	Worker  string `json:"Worker,omitempty"`
	Manager string `json:"Manager,omitempty"`
}

// SwarmInfo describes the Swarm cluster state returned by GET /swarm.
type SwarmInfo struct {
	ID        string        `json:"ID"`
	Version   ObjectVersion `json:"Version"`
	CreatedAt time.Time     `json:"CreatedAt"`
	UpdatedAt time.Time     `json:"UpdatedAt"`
	Spec      SwarmSpec     `json:"Spec"`
	JoinTokens JoinTokens   `json:"JoinTokens,omitempty"`
}

// ListNodesOptions configures GET /nodes.
type ListNodesOptions struct {
	Filters map[string][]string
}

// NodeSpec defines mutable Swarm node attributes.
type NodeSpec struct {
	Name         string            `json:"Name,omitempty"`
	Labels       map[string]string `json:"Labels,omitempty"`
	Role         string            `json:"Role,omitempty"`
	Availability string            `json:"Availability,omitempty"`
}

// NodePlatform identifies OS and CPU architecture of a Swarm node.
type NodePlatform struct {
	Architecture string `json:"Architecture,omitempty"`
	OS           string `json:"OS,omitempty"`
}

// NodeResources reports CPU and memory capacity of a Swarm node.
type NodeResources struct {
	NanoCPUs    int64 `json:"NanoCPUs,omitempty"`
	MemoryBytes int64 `json:"MemoryBytes,omitempty"`
}

// NodeEngineInfo reports the Docker Engine version on a Swarm node.
type NodeEngineInfo struct {
	EngineVersion string `json:"EngineVersion,omitempty"`
}

// NodeDescription contains hardware and platform details for a Swarm node.
type NodeDescription struct {
	Hostname  string         `json:"Hostname,omitempty"`
	Platform  NodePlatform   `json:"Platform,omitempty"`
	Resources NodeResources  `json:"Resources,omitempty"`
	Engine    NodeEngineInfo `json:"Engine,omitempty"`
}

// NodeStatus reports health and IP address of a Swarm node.
type NodeStatus struct {
	State   string `json:"State,omitempty"`
	Message string `json:"Message,omitempty"`
	Addr    string `json:"Addr,omitempty"`
}

// ManagerStatus reports Raft reachability for manager Swarm nodes.
type ManagerStatus struct {
	Leader       bool   `json:"Leader,omitempty"`
	Reachability string `json:"Reachability,omitempty"`
	Addr         string `json:"Addr,omitempty"`
}

// SwarmNode represents a cluster node returned by GET /nodes.
type SwarmNode struct {
	ID            string          `json:"ID"`
	Version       ObjectVersion   `json:"Version"`
	CreatedAt     time.Time       `json:"CreatedAt"`
	UpdatedAt     time.Time       `json:"UpdatedAt"`
	Spec          NodeSpec        `json:"Spec"`
	Description   NodeDescription `json:"Description"`
	Status        NodeStatus      `json:"Status"`
	ManagerStatus *ManagerStatus  `json:"ManagerStatus,omitempty"`
}

// ListServicesOptions configures GET /services.
type ListServicesOptions struct {
	Status  bool
	Filters map[string][]string
}

// ReplicatedService holds the desired replica count for a replicated Swarm service.
type ReplicatedService struct {
	Replicas *uint64 `json:"Replicas,omitempty"`
}

// ServiceMode selects either Replicated or Global scheduling for a Swarm service.
type ServiceMode struct {
	Replicated *ReplicatedService `json:"Replicated,omitempty"`
	Global     *struct{}          `json:"Global,omitempty"`
}

// SwarmContainerSpec describes the container image and command inside a Swarm TaskTemplate.
type SwarmContainerSpec struct {
	Image   string            `json:"Image,omitempty"`
	Labels  map[string]string `json:"Labels,omitempty"`
	Command []string          `json:"Command,omitempty"`
	Args    []string          `json:"Args,omitempty"`
	Env     []string          `json:"Env,omitempty"`
	Dir     string            `json:"Dir,omitempty"`
	User    string            `json:"User,omitempty"`
}

// TaskTemplate holds the task specification inside a Swarm ServiceSpec,
// preserving any unknown fields via RawExtras when scaling services.
type TaskTemplate struct {
	ContainerSpec *SwarmContainerSpec `json:"ContainerSpec,omitempty"`
	ForceUpdate   uint64              `json:"ForceUpdate,omitempty"`
	Runtime       string              `json:"Runtime,omitempty"`
}

// EndpointPortConfig describes an exposed/published port on a Swarm service.
type EndpointPortConfig struct {
	Name          string `json:"Name,omitempty"`
	Protocol      string `json:"Protocol,omitempty"`
	TargetPort    uint32 `json:"TargetPort,omitempty"`
	PublishedPort uint32 `json:"PublishedPort,omitempty"`
	PublishMode   string `json:"PublishMode,omitempty"`
}

// EndpointSpec configures service port publishing.
type EndpointSpec struct {
	Mode  string               `json:"Mode,omitempty"`
	Ports []EndpointPortConfig `json:"Ports,omitempty"`
}

// ServiceSpec represents a Swarm service specification.
type ServiceSpec struct {
	Name         string            `json:"Name,omitempty"`
	Labels       map[string]string `json:"Labels,omitempty"`
	TaskTemplate map[string]any    `json:"TaskTemplate,omitempty"`
	Mode         ServiceMode       `json:"Mode,omitempty"`
	UpdateConfig map[string]any    `json:"UpdateConfig,omitempty"`
	RollbackConf map[string]any    `json:"RollbackConfig,omitempty"`
	Networks     []map[string]any  `json:"Networks,omitempty"`
	EndpointSpec *EndpointSpec     `json:"EndpointSpec,omitempty"`
}

// ServiceStatus reports running vs desired task counts when Status=true is requested.
type ServiceStatus struct {
	RunningTasks   uint64 `json:"RunningTasks"`
	DesiredTasks   uint64 `json:"DesiredTasks"`
	CompletedTasks uint64 `json:"CompletedTasks"`
}

// ServiceUpdateStatus tracks rolling update progress on a Swarm service.
type ServiceUpdateStatus struct {
	State       string    `json:"State,omitempty"`
	StartedAt   time.Time `json:"StartedAt,omitempty"`
	CompletedAt time.Time `json:"CompletedAt,omitempty"`
	Message     string    `json:"Message,omitempty"`
}

// ServiceUpdateResponse holds daemon warnings returned by POST /services/{id}/update.
type ServiceUpdateResponse struct {
	Warnings []string `json:"Warnings"`
}

// SwarmService represents a Docker Swarm service returned by GET /services or GET /services/{id}.
type SwarmService struct {
	ID           string               `json:"ID"`
	Version      ObjectVersion        `json:"Version"`
	CreatedAt    time.Time            `json:"CreatedAt"`
	UpdatedAt    time.Time            `json:"UpdatedAt"`
	Spec         ServiceSpec          `json:"Spec"`
	Endpoint     map[string]any       `json:"Endpoint,omitempty"`
	UpdateStatus *ServiceUpdateStatus `json:"UpdateStatus,omitempty"`
	ServiceStatus *ServiceStatus      `json:"ServiceStatus,omitempty"`
}

// Image returns the container image configured inside Spec.TaskTemplate.ContainerSpec, if present.
func (s SwarmService) Image() string {
	if s.Spec.TaskTemplate == nil {
		return ""
	}
	cs, ok := s.Spec.TaskTemplate["ContainerSpec"].(map[string]any)
	if !ok {
		return ""
	}
	img, _ := cs["Image"].(string)
	return img
}

// Replicas returns the configured replica count for a replicated service, or 0 for global services.
func (s SwarmService) Replicas() uint64 {
	if s.Spec.Mode.Replicated == nil || s.Spec.Mode.Replicated.Replicas == nil {
		return 0
	}
	return *s.Spec.Mode.Replicated.Replicas
}

// TaskFilter filters GET /tasks by stack, service, node, desired state, or custom labels.
type TaskFilter struct {
	ID           string
	Name         string
	Service      string
	Node         string
	Stack        string
	DesiredState string
	Labels       map[string]string
}

// TaskContainerStatus identifies the underlying container for a running Swarm task.
type TaskContainerStatus struct {
	ContainerID string `json:"ContainerID,omitempty"`
	PID         int    `json:"PID,omitempty"`
	ExitCode    int    `json:"ExitCode,omitempty"`
}

// TaskStatus describes the current execution state of a Swarm task.
type TaskStatus struct {
	Timestamp       time.Time           `json:"Timestamp"`
	State           string              `json:"State"`
	Message         string              `json:"Message,omitempty"`
	Err             string              `json:"Err,omitempty"`
	ContainerStatus TaskContainerStatus `json:"ContainerStatus,omitempty"`
}

// SwarmTask represents an individual Swarm task returned by GET /tasks.
type SwarmTask struct {
	ID           string            `json:"ID"`
	Version      ObjectVersion     `json:"Version"`
	CreatedAt    time.Time         `json:"CreatedAt"`
	UpdatedAt    time.Time         `json:"UpdatedAt"`
	Name         string            `json:"Name,omitempty"`
	Labels       map[string]string `json:"Labels,omitempty"`
	ServiceID    string            `json:"ServiceID"`
	Slot         int               `json:"Slot,omitempty"`
	NodeID       string            `json:"NodeID,omitempty"`
	Status       TaskStatus        `json:"Status"`
	DesiredState string            `json:"DesiredState"`
}

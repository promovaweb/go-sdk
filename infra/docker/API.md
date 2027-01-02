# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/docker`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 63 tipo(s), 10 função(ões), 28 método(s), 0 constante(s), 3 variável(is)

## Pacote `docker`

```go
import "github.com/promovaweb/go-sdk/infra/docker"
```

Package docker provides a pure standard-library client for the Docker Engine
and Docker Swarm REST API over Unix domain sockets (/var/run/docker.sock) or
HTTP/TLS endpoints.

Use [NewUnixClient] to connect to a local Docker daemon socket or
[NewHTTPClient] to communicate over TCP or mutual TLS with negotiable API
versions (defaulting to [DefaultAPIVersion], "v1.45").

The package covers container lifecycle operations ([Client.ListContainers],
[Client.CreateContainer], [Client.StartContainer], [Client.StopContainer],
[Client.RestartContainer], [Client.RemoveContainer], [Client.InspectContainer]),
8-byte multiplexed log frame demultiplexing ([Client.ContainerLogs],
[Client.ServiceLogs], [DemuxLogs]), host resources ([Client.ListImages],
[Client.ListNetworks], [Client.ListVolumes], [Client.SystemInfo]), and Docker
Swarm orchestration ([Client.SwarmInfo], [Client.ListNodes],
[Client.ListServices], [Client.InspectService], [Client.ScaleService],
[Client.ListTasks]).

### Variáveis e Erros

- `ErrEmptyID`: Sentinel errors returned by Client validation helpers.
- `ErrGlobalService`: Sentinel errors returned by Client validation helpers.
- `ErrInvalidBaseURL`: Sentinel errors returned by Client validation helpers.

### Funções

```go
func IsConflict(err error) bool
```

- **Parâmetros:** `err error`
- **Retornos:** `bool`

IsConflict reports whether err is a Docker APIError with HTTP 409 Conflict.

```go
func IsNotFound(err error) bool
```

- **Parâmetros:** `err error`
- **Retornos:** `bool`

IsNotFound reports whether err is a Docker APIError with HTTP 404 Not Found.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Message    string
	Endpoint   string
}
```

APIError represents a non-2xx HTTP response returned by the Docker Engine API.

**Campos:**

- `StatusCode` (`int`)
- `Message` (`string`)
- `Endpoint` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error formats the HTTP status code, endpoint, and daemon error message.

#### `type Client` (struct)

```go
type Client struct {
	baseURL    string
	apiVersion string
	socketPath string
	httpClient *http.Client
	userAgent  string
	tlsConfig  *tls.Config
}
```

Client communicates with a Docker Engine and Docker Swarm REST API endpoint.
A Client is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func NewHTTPClient(baseURL string, opts ...Option) (*Client, error)
```

- **Parâmetros:** `baseURL string`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewHTTPClient creates a Client that connects to Docker Engine over HTTP or HTTPS/TLS.
Supported schemes include "http://", "https://", "tcp://", and "unix://".

```go
func NewUnixClient(socketPath string, opts ...Option) *Client
```

- **Parâmetros:** `socketPath string`, `opts ...Option`
- **Retornos:** `*Client`

NewUnixClient creates a Client that connects to Docker Engine over a Unix
domain socket. When socketPath is empty, [DefaultUnixSocket] ("/var/run/docker.sock")
is used. An optional "unix://" prefix is stripped automatically.

**Métodos:**

```go
func (c *Client) APIVersion() string
```

- **Retornos:** `string`

APIVersion returns the configured Docker Engine API version (for example "v1.45").

```go
func (c *Client) BaseURL() string
```

- **Retornos:** `string`

BaseURL returns the normalized base URL used for HTTP requests.

```go
func (c *Client) ContainerLogs(ctx context.Context, id string, opts LogOptions) ([]LogEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts LogOptions`
- **Retornos:** `[]LogEntry`, `error`

ContainerLogs fetches container stdout/stderr logs via GET /containers/{id}/logs
and demultiplexes Docker's 8-byte stream frames (unless opts.TTY is true).

```go
func (c *Client) CreateContainer(ctx context.Context, req CreateContainerRequest) (CreateContainerResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateContainerRequest`
- **Retornos:** `CreateContainerResponse`, `error`

CreateContainer creates a new container via POST /containers/create.

```go
func (c *Client) InspectContainer(ctx context.Context, id string) (ContainerDetail, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ContainerDetail`, `error`

InspectContainer retrieves detailed configuration and state for a container
via GET /containers/{id}/json.

```go
func (c *Client) InspectService(ctx context.Context, serviceID string) (SwarmService, error)
```

- **Parâmetros:** `ctx context.Context`, `serviceID string`
- **Retornos:** `SwarmService`, `error`

InspectService inspects a single Swarm service via GET /services/{id}.

```go
func (c *Client) ListContainers(ctx context.Context, opts ListContainersOptions) ([]ContainerSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListContainersOptions`
- **Retornos:** `[]ContainerSummary`, `error`

ListContainers lists containers on the Docker host via GET /containers/json.

```go
func (c *Client) ListImages(ctx context.Context, opts ListImagesOptions) ([]ImageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListImagesOptions`
- **Retornos:** `[]ImageSummary`, `error`

ListImages lists container images stored on the Docker host via GET /images/json.

```go
func (c *Client) ListNetworks(ctx context.Context, opts ListNetworksOptions) ([]NetworkSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListNetworksOptions`
- **Retornos:** `[]NetworkSummary`, `error`

ListNetworks lists Docker networks on the host or Swarm cluster via GET /networks.

```go
func (c *Client) ListNodes(ctx context.Context, opts ListNodesOptions) ([]SwarmNode, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListNodesOptions`
- **Retornos:** `[]SwarmNode`, `error`

ListNodes lists all nodes in the Docker Swarm cluster via GET /nodes.

```go
func (c *Client) ListServices(ctx context.Context, opts ListServicesOptions) ([]SwarmService, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListServicesOptions`
- **Retornos:** `[]SwarmService`, `error`

ListServices lists Swarm services in the cluster via GET /services.

```go
func (c *Client) ListTasks(ctx context.Context, filter TaskFilter) ([]SwarmTask, error)
```

- **Parâmetros:** `ctx context.Context`, `filter TaskFilter`
- **Retornos:** `[]SwarmTask`, `error`

ListTasks lists Swarm tasks filtered by stack, service, node, desired state,
or custom labels via GET /tasks.

```go
func (c *Client) ListVolumes(ctx context.Context, opts ListVolumesOptions) (VolumeListResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListVolumesOptions`
- **Retornos:** `VolumeListResponse`, `error`

ListVolumes lists Docker volumes on the host via GET /volumes.

```go
func (c *Client) Ping(ctx context.Context) (PingResponse, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `PingResponse`, `error`

Ping checks connectivity to the Docker Engine daemon via GET /_ping.

```go
func (c *Client) RemoveContainer(ctx context.Context, id string, opts RemoveContainerOptions) error
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts RemoveContainerOptions`
- **Retornos:** `error`

RemoveContainer deletes a container via DELETE /containers/{id}.

```go
func (c *Client) RestartContainer(ctx context.Context, id string, opts StopContainerOptions) error
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts StopContainerOptions`
- **Retornos:** `error`

RestartContainer restarts a container via POST /containers/{id}/restart.

```go
func (c *Client) ScaleService(ctx context.Context, serviceID string, replicas uint64) (ServiceUpdateResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `serviceID string`, `replicas uint64`
- **Retornos:** `ServiceUpdateResponse`, `error`

ScaleService updates the desired replica count of a replicated Swarm service.
It inspects the current service to capture Version.Index and the full Spec,
rejects Global mode services with [ErrGlobalService], mutates
Spec.Mode.Replicated.Replicas, and submits POST /services/{id}/update?version={index}.

```go
func (c *Client) ServiceLogs(ctx context.Context, serviceID string, opts LogOptions) ([]LogEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `serviceID string`, `opts LogOptions`
- **Retornos:** `[]LogEntry`, `error`

ServiceLogs fetches multiplexed logs from all tasks of a Swarm service
via GET /services/{id}/logs and demultiplexes the 8-byte stream frames.

```go
func (c *Client) SocketPath() string
```

- **Retornos:** `string`

SocketPath returns the configured Unix socket path, or empty string for TCP/HTTP clients.

```go
func (c *Client) StartContainer(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

StartContainer starts a created or stopped container via POST /containers/{id}/start.

```go
func (c *Client) StopContainer(ctx context.Context, id string, opts StopContainerOptions) error
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts StopContainerOptions`
- **Retornos:** `error`

StopContainer stops a running container via POST /containers/{id}/stop.

```go
func (c *Client) SwarmInfo(ctx context.Context) (SwarmInfo, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SwarmInfo`, `error`

SwarmInfo inspects the Docker Swarm cluster state via GET /swarm.

```go
func (c *Client) SystemInfo(ctx context.Context) (SystemInfo, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SystemInfo`, `error`

SystemInfo retrieves host and daemon metadata via GET /info.

#### `type ContainerConfig` (struct)

```go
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
```

ContainerConfig holds container process and image configuration.

**Campos:**

- `Hostname` (`string`) — tag ``json:"Hostname,omitempty"``
- `Domainname` (`string`) — tag ``json:"Domainname,omitempty"``
- `User` (`string`) — tag ``json:"User,omitempty"``
- `AttachStdin` (`bool`) — tag ``json:"AttachStdin,omitempty"``
- `AttachStdout` (`bool`) — tag ``json:"AttachStdout,omitempty"``
- `AttachStderr` (`bool`) — tag ``json:"AttachStderr,omitempty"``
- `ExposedPorts` (`map[string]struct{}`) — tag ``json:"ExposedPorts,omitempty"``
- `Tty` (`bool`) — tag ``json:"Tty,omitempty"``
- `OpenStdin` (`bool`) — tag ``json:"OpenStdin,omitempty"``
- `Env` (`[]string`) — tag ``json:"Env,omitempty"``
- `Cmd` (`[]string`) — tag ``json:"Cmd,omitempty"``
- `Entrypoint` (`[]string`) — tag ``json:"Entrypoint,omitempty"``
- `Image` (`string`) — tag ``json:"Image"``
- `WorkingDir` (`string`) — tag ``json:"WorkingDir,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `StopSignal` (`string`) — tag ``json:"StopSignal,omitempty"``

#### `type ContainerDetail` (struct)

```go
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
```

ContainerDetail represents the full inspection payload from GET /containers/{id}/json.

**Campos:**

- `ID` (`string`) — tag ``json:"Id"``
- `Created` (`string`) — tag ``json:"Created"``
- `Path` (`string`) — tag ``json:"Path"``
- `Args` (`[]string`) — tag ``json:"Args"``
- `State` (`ContainerState`) — tag ``json:"State"``
- `Image` (`string`) — tag ``json:"Image"``
- `Name` (`string`) — tag ``json:"Name"``
- `RestartCount` (`int`) — tag ``json:"RestartCount"``
- `Driver` (`string`) — tag ``json:"Driver"``
- `Platform` (`string`) — tag ``json:"Platform"``
- `Config` (`ContainerConfig`) — tag ``json:"Config"``
- `HostConfig` (`HostConfig`) — tag ``json:"HostConfig"``
- `NetworkSettings` (`NetworkSettings`) — tag ``json:"NetworkSettings"``

#### `type ContainerState` (struct)

```go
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
```

ContainerState holds runtime state fields inside ContainerDetail.

**Campos:**

- `Status` (`string`) — tag ``json:"Status"``
- `Running` (`bool`) — tag ``json:"Running"``
- `Paused` (`bool`) — tag ``json:"Paused"``
- `Restarting` (`bool`) — tag ``json:"Restarting"``
- `OOMKilled` (`bool`) — tag ``json:"OOMKilled"``
- `Dead` (`bool`) — tag ``json:"Dead"``
- `Pid` (`int`) — tag ``json:"Pid"``
- `ExitCode` (`int`) — tag ``json:"ExitCode"``
- `Error` (`string`) — tag ``json:"Error"``
- `StartedAt` (`string`) — tag ``json:"StartedAt"``
- `FinishedAt` (`string`) — tag ``json:"FinishedAt"``

#### `type ContainerSummary` (struct)

```go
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
```

ContainerSummary represents a single entry returned by ListContainers.

**Campos:**

- `ID` (`string`) — tag ``json:"Id"``
- `Names` (`[]string`) — tag ``json:"Names"``
- `Image` (`string`) — tag ``json:"Image"``
- `ImageID` (`string`) — tag ``json:"ImageID"``
- `Command` (`string`) — tag ``json:"Command"``
- `Created` (`int64`) — tag ``json:"Created"``
- `Ports` (`[]PortSummary`) — tag ``json:"Ports,omitempty"``
- `SizeRw` (`int64`) — tag ``json:"SizeRw,omitempty"``
- `SizeFs` (`int64`) — tag ``json:"SizeRootFs,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `State` (`string`) — tag ``json:"State"``
- `Status` (`string`) — tag ``json:"Status"``

#### `type CreateContainerRequest` (struct)

```go
type CreateContainerRequest struct {
	Name             string
	Platform         string
	Config           ContainerConfig
	HostConfig       *HostConfig
	NetworkingConfig *NetworkingConfig
}
```

CreateContainerRequest defines the payload and query parameters for POST /containers/create.

**Campos:**

- `Name` (`string`)
- `Platform` (`string`)
- `Config` (`ContainerConfig`)
- `HostConfig` (`*HostConfig`)
- `NetworkingConfig` (`*NetworkingConfig`)

#### `type CreateContainerResponse` (struct)

```go
type CreateContainerResponse struct {
	ID       string   `json:"Id"`
	Warnings []string `json:"Warnings"`
}
```

CreateContainerResponse holds the created container ID and daemon warnings.

**Campos:**

- `ID` (`string`) — tag ``json:"Id"``
- `Warnings` (`[]string`) — tag ``json:"Warnings"``

#### `type EndpointPortConfig` (struct)

```go
type EndpointPortConfig struct {
	Name          string `json:"Name,omitempty"`
	Protocol      string `json:"Protocol,omitempty"`
	TargetPort    uint32 `json:"TargetPort,omitempty"`
	PublishedPort uint32 `json:"PublishedPort,omitempty"`
	PublishMode   string `json:"PublishMode,omitempty"`
}
```

EndpointPortConfig describes an exposed/published port on a Swarm service.

**Campos:**

- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `Protocol` (`string`) — tag ``json:"Protocol,omitempty"``
- `TargetPort` (`uint32`) — tag ``json:"TargetPort,omitempty"``
- `PublishedPort` (`uint32`) — tag ``json:"PublishedPort,omitempty"``
- `PublishMode` (`string`) — tag ``json:"PublishMode,omitempty"``

#### `type EndpointSettings` (struct)

```go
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
```

EndpointSettings describes container attachment to a single Docker network.

**Campos:**

- `NetworkID` (`string`) — tag ``json:"NetworkID,omitempty"``
- `EndpointID` (`string`) — tag ``json:"EndpointID,omitempty"``
- `Gateway` (`string`) — tag ``json:"Gateway,omitempty"``
- `IPAddress` (`string`) — tag ``json:"IPAddress,omitempty"``
- `IPPrefixLen` (`int`) — tag ``json:"IPPrefixLen,omitempty"``
- `MacAddress` (`string`) — tag ``json:"MacAddress,omitempty"``
- `Aliases` (`[]string`) — tag ``json:"Aliases,omitempty"``
- `GlobalIPv6Address` (`string`) — tag ``json:"GlobalIPv6Address,omitempty"``
- `GlobalIPv6PrefixLen` (`int`) — tag ``json:"GlobalIPv6PrefixLen,omitempty"``

#### `type EndpointSpec` (struct)

```go
type EndpointSpec struct {
	Mode  string               `json:"Mode,omitempty"`
	Ports []EndpointPortConfig `json:"Ports,omitempty"`
}
```

EndpointSpec configures service port publishing.

**Campos:**

- `Mode` (`string`) — tag ``json:"Mode,omitempty"``
- `Ports` (`[]EndpointPortConfig`) — tag ``json:"Ports,omitempty"``

#### `type HostConfig` (struct)

```go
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
```

HostConfig specifies host-level settings for container creation and inspection.

**Campos:**

- `Binds` (`[]string`) — tag ``json:"Binds,omitempty"``
- `NetworkMode` (`string`) — tag ``json:"NetworkMode,omitempty"``
- `PortBindings` (`map[string][]PortBinding`) — tag ``json:"PortBindings,omitempty"``
- `RestartPolicy` (`RestartPolicy`) — tag ``json:"RestartPolicy,omitempty"``
- `AutoRemove` (`bool`) — tag ``json:"AutoRemove,omitempty"``
- `Privileged` (`bool`) — tag ``json:"Privileged,omitempty"``
- `Memory` (`int64`) — tag ``json:"Memory,omitempty"``
- `NanoCPUs` (`int64`) — tag ``json:"NanoCPUs,omitempty"``

#### `type IPAM` (struct)

```go
type IPAM struct {
	Driver  string            `json:"Driver,omitempty"`
	Options map[string]string `json:"Options,omitempty"`
	Config  []IPAMConfig      `json:"Config,omitempty"`
}
```

IPAM holds IP Address Management configuration for a Docker network.

**Campos:**

- `Driver` (`string`) — tag ``json:"Driver,omitempty"``
- `Options` (`map[string]string`) — tag ``json:"Options,omitempty"``
- `Config` (`[]IPAMConfig`) — tag ``json:"Config,omitempty"``

#### `type IPAMConfig` (struct)

```go
type IPAMConfig struct {
	Subnet  string `json:"Subnet,omitempty"`
	Gateway string `json:"Gateway,omitempty"`
}
```

IPAMConfig describes a subnet/gateway block inside IPAM.

**Campos:**

- `Subnet` (`string`) — tag ``json:"Subnet,omitempty"``
- `Gateway` (`string`) — tag ``json:"Gateway,omitempty"``

#### `type ImageSummary` (struct)

```go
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
```

ImageSummary represents a Docker image returned by ListImages.

**Campos:**

- `ID` (`string`) — tag ``json:"Id"``
- `ParentID` (`string`) — tag ``json:"ParentId"``
- `RepoTags` (`[]string`) — tag ``json:"RepoTags"``
- `RepoDigests` (`[]string`) — tag ``json:"RepoDigests"``
- `Created` (`int64`) — tag ``json:"Created"``
- `Size` (`int64`) — tag ``json:"Size"``
- `SharedSize` (`int64`) — tag ``json:"SharedSize"``
- `Labels` (`map[string]string`) — tag ``json:"Labels"``
- `Containers` (`int64`) — tag ``json:"Containers"``

#### `type JoinTokens` (struct)

```go
type JoinTokens struct {
	Worker  string `json:"Worker,omitempty"`
	Manager string `json:"Manager,omitempty"`
}
```

JoinTokens contains worker and manager join tokens when returned by GET /swarm.

**Campos:**

- `Worker` (`string`) — tag ``json:"Worker,omitempty"``
- `Manager` (`string`) — tag ``json:"Manager,omitempty"``

#### `type ListContainersOptions` (struct)

```go
type ListContainersOptions struct {
	All     bool
	Limit   int
	Size    bool
	Filters map[string][]string
}
```

ListContainersOptions configures GET /containers/json.

**Campos:**

- `All` (`bool`)
- `Limit` (`int`)
- `Size` (`bool`)
- `Filters` (`map[string][]string`)

#### `type ListImagesOptions` (struct)

```go
type ListImagesOptions struct {
	All     bool
	Digests bool
	Filters map[string][]string
}
```

ListImagesOptions configures GET /images/json.

**Campos:**

- `All` (`bool`)
- `Digests` (`bool`)
- `Filters` (`map[string][]string`)

#### `type ListNetworksOptions` (struct)

```go
type ListNetworksOptions struct {
	Filters map[string][]string
}
```

ListNetworksOptions configures GET /networks.

**Campos:**

- `Filters` (`map[string][]string`)

#### `type ListNodesOptions` (struct)

```go
type ListNodesOptions struct {
	Filters map[string][]string
}
```

ListNodesOptions configures GET /nodes.

**Campos:**

- `Filters` (`map[string][]string`)

#### `type ListServicesOptions` (struct)

```go
type ListServicesOptions struct {
	Status  bool
	Filters map[string][]string
}
```

ListServicesOptions configures GET /services.

**Campos:**

- `Status` (`bool`)
- `Filters` (`map[string][]string`)

#### `type ListVolumesOptions` (struct)

```go
type ListVolumesOptions struct {
	Filters map[string][]string
}
```

ListVolumesOptions configures GET /volumes.

**Campos:**

- `Filters` (`map[string][]string`)

#### `type LogEntry` (struct)

```go
type LogEntry struct {
	Stream  StreamType
	Payload []byte
}
```

LogEntry represents a single demultiplexed log frame or raw TTY payload.

**Campos:**

- `Stream` (`StreamType`)
- `Payload` (`[]byte`)

**Construtores:**

```go
func DemuxLogs(r io.Reader) ([]LogEntry, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `[]LogEntry`, `error`

DemuxLogs parses Docker Engine's 8-byte multiplexed log stream format:

	header := [8]byte{streamType, 0, 0, 0, size1, size2, size3, size4}

where streamType is 0 (stdin), 1 (stdout), 2 (stderr), or 3 (systemerr),
bytes 1..3 are zero padding, and bytes 4..7 hold the big-endian uint32
payload length in bytes.

**Métodos:**

```go
func (e LogEntry) Text() string
```

- **Retornos:** `string`

Text returns the log payload as a string.

#### `type LogOptions` (struct)

```go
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
```

LogOptions configures container and service log queries.
When both ShowStdout and ShowStderr are false, both streams are requested automatically.

**Campos:**

- `ShowStdout` (`bool`)
- `ShowStderr` (`bool`)
- `Since` (`string`)
- `Until` (`string`)
- `Timestamps` (`bool`)
- `Tail` (`string`)
- `Details` (`bool`)
- `TTY` (`bool`): TTY indicates that the container was created with Config.Tty = true,

#### `type ManagerStatus` (struct)

```go
type ManagerStatus struct {
	Leader       bool   `json:"Leader,omitempty"`
	Reachability string `json:"Reachability,omitempty"`
	Addr         string `json:"Addr,omitempty"`
}
```

ManagerStatus reports Raft reachability for manager Swarm nodes.

**Campos:**

- `Leader` (`bool`) — tag ``json:"Leader,omitempty"``
- `Reachability` (`string`) — tag ``json:"Reachability,omitempty"``
- `Addr` (`string`) — tag ``json:"Addr,omitempty"``

#### `type NetworkSettings` (struct)

```go
type NetworkSettings struct {
	Bridge    string                       `json:"Bridge,omitempty"`
	Gateway   string                       `json:"Gateway,omitempty"`
	IPAddress string                       `json:"IPAddress,omitempty"`
	Ports     map[string][]PortBinding     `json:"Ports,omitempty"`
	Networks  map[string]*EndpointSettings `json:"Networks,omitempty"`
}
```

NetworkSettings reports network state inside ContainerDetail.

**Campos:**

- `Bridge` (`string`) — tag ``json:"Bridge,omitempty"``
- `Gateway` (`string`) — tag ``json:"Gateway,omitempty"``
- `IPAddress` (`string`) — tag ``json:"IPAddress,omitempty"``
- `Ports` (`map[string][]PortBinding`) — tag ``json:"Ports,omitempty"``
- `Networks` (`map[string]*EndpointSettings`) — tag ``json:"Networks,omitempty"``

#### `type NetworkSummary` (struct)

```go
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
```

NetworkSummary represents a Docker network returned by ListNetworks.

**Campos:**

- `Name` (`string`) — tag ``json:"Name"``
- `ID` (`string`) — tag ``json:"Id"``
- `Created` (`string`) — tag ``json:"Created"``
- `Scope` (`string`) — tag ``json:"Scope"``
- `Driver` (`string`) — tag ``json:"Driver"``
- `EnableIPv6` (`bool`) — tag ``json:"EnableIPv6"``
- `IPAM` (`IPAM`) — tag ``json:"IPAM"``
- `Internal` (`bool`) — tag ``json:"Internal"``
- `Attachable` (`bool`) — tag ``json:"Attachable"``
- `Ingress` (`bool`) — tag ``json:"Ingress"``
- `Options` (`map[string]string`) — tag ``json:"Options,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``

#### `type NetworkingConfig` (struct)

```go
type NetworkingConfig struct {
	EndpointsConfig map[string]*EndpointSettings `json:"EndpointsConfig,omitempty"`
}
```

NetworkingConfig configures initial network attachments during CreateContainer.

**Campos:**

- `EndpointsConfig` (`map[string]*EndpointSettings`) — tag ``json:"EndpointsConfig,omitempty"``

#### `type NodeDescription` (struct)

```go
type NodeDescription struct {
	Hostname  string         `json:"Hostname,omitempty"`
	Platform  NodePlatform   `json:"Platform,omitempty"`
	Resources NodeResources  `json:"Resources,omitempty"`
	Engine    NodeEngineInfo `json:"Engine,omitempty"`
}
```

NodeDescription contains hardware and platform details for a Swarm node.

**Campos:**

- `Hostname` (`string`) — tag ``json:"Hostname,omitempty"``
- `Platform` (`NodePlatform`) — tag ``json:"Platform,omitempty"``
- `Resources` (`NodeResources`) — tag ``json:"Resources,omitempty"``
- `Engine` (`NodeEngineInfo`) — tag ``json:"Engine,omitempty"``

#### `type NodeEngineInfo` (struct)

```go
type NodeEngineInfo struct {
	EngineVersion string `json:"EngineVersion,omitempty"`
}
```

NodeEngineInfo reports the Docker Engine version on a Swarm node.

**Campos:**

- `EngineVersion` (`string`) — tag ``json:"EngineVersion,omitempty"``

#### `type NodePlatform` (struct)

```go
type NodePlatform struct {
	Architecture string `json:"Architecture,omitempty"`
	OS           string `json:"OS,omitempty"`
}
```

NodePlatform identifies OS and CPU architecture of a Swarm node.

**Campos:**

- `Architecture` (`string`) — tag ``json:"Architecture,omitempty"``
- `OS` (`string`) — tag ``json:"OS,omitempty"``

#### `type NodeResources` (struct)

```go
type NodeResources struct {
	NanoCPUs    int64 `json:"NanoCPUs,omitempty"`
	MemoryBytes int64 `json:"MemoryBytes,omitempty"`
}
```

NodeResources reports CPU and memory capacity of a Swarm node.

**Campos:**

- `NanoCPUs` (`int64`) — tag ``json:"NanoCPUs,omitempty"``
- `MemoryBytes` (`int64`) — tag ``json:"MemoryBytes,omitempty"``

#### `type NodeSpec` (struct)

```go
type NodeSpec struct {
	Name         string            `json:"Name,omitempty"`
	Labels       map[string]string `json:"Labels,omitempty"`
	Role         string            `json:"Role,omitempty"`
	Availability string            `json:"Availability,omitempty"`
}
```

NodeSpec defines mutable Swarm node attributes.

**Campos:**

- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `Role` (`string`) — tag ``json:"Role,omitempty"``
- `Availability` (`string`) — tag ``json:"Availability,omitempty"``

#### `type NodeStatus` (struct)

```go
type NodeStatus struct {
	State   string `json:"State,omitempty"`
	Message string `json:"Message,omitempty"`
	Addr    string `json:"Addr,omitempty"`
}
```

NodeStatus reports health and IP address of a Swarm node.

**Campos:**

- `State` (`string`) — tag ``json:"State,omitempty"``
- `Message` (`string`) — tag ``json:"Message,omitempty"``
- `Addr` (`string`) — tag ``json:"Addr,omitempty"``

#### `type ObjectVersion` (struct)

```go
type ObjectVersion struct {
	Index uint64 `json:"Index"`
}
```

ObjectVersion carries optimistic-concurrency version index for Swarm objects.

**Campos:**

- `Index` (`uint64`) — tag ``json:"Index"``

#### `type Option` (named)

```go
type Option func(*Client)
```

Option configures a Client during construction.

**Construtores:**

```go
func WithAPIVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithAPIVersion sets the Docker Engine API version prefix (for example "v1.45").
Passing an empty string disables the version prefix in request paths.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the underlying *http.Client used for API requests.
For Unix socket clients created via NewUnixClient, if client.Transport is nil,
a Unix domain socket transport is automatically attached to a cloned client.

```go
func WithTLSConfig(cfg *tls.Config) Option
```

- **Parâmetros:** `cfg *tls.Config`
- **Retornos:** `Option`

WithTLSConfig configures TLS for HTTP/HTTPS Docker Engine connections.
If the base URL uses "http://" or "tcp://", it is upgraded to "https://".

```go
func WithUnversionedAPI() Option
```

- **Retornos:** `Option`

WithUnversionedAPI disables the /v1.XX URL path prefix when talking to proxies
or mock servers that expose unprefixed endpoints.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent sets a custom User-Agent header sent on every Docker API call.

#### `type PingResponse` (struct)

```go
type PingResponse struct {
	Status       string
	APIVersion   string
	OSType       string
	Experimental bool
	Builder      string
	Swarm        string
}
```

PingResponse holds metadata returned by GET /_ping.

**Campos:**

- `Status` (`string`)
- `APIVersion` (`string`)
- `OSType` (`string`)
- `Experimental` (`bool`)
- `Builder` (`string`)
- `Swarm` (`string`)

#### `type PortBinding` (struct)

```go
type PortBinding struct {
	HostIP   string `json:"HostIp,omitempty"`
	HostPort string `json:"HostPort,omitempty"`
}
```

PortBinding maps a host IP and port to a container port.

**Campos:**

- `HostIP` (`string`) — tag ``json:"HostIp,omitempty"``
- `HostPort` (`string`) — tag ``json:"HostPort,omitempty"``

#### `type PortSummary` (struct)

```go
type PortSummary struct {
	IP          string `json:"IP,omitempty"`
	PrivatePort uint16 `json:"PrivatePort"`
	PublicPort  uint16 `json:"PublicPort,omitempty"`
	Type        string `json:"Type"`
}
```

PortSummary describes an exposed/published port on a listed container.

**Campos:**

- `IP` (`string`) — tag ``json:"IP,omitempty"``
- `PrivatePort` (`uint16`) — tag ``json:"PrivatePort"``
- `PublicPort` (`uint16`) — tag ``json:"PublicPort,omitempty"``
- `Type` (`string`) — tag ``json:"Type"``

#### `type RemoveContainerOptions` (struct)

```go
type RemoveContainerOptions struct {
	Force         bool
	RemoveVolumes bool
	RemoveLinks   bool
}
```

RemoveContainerOptions configures DELETE /containers/{id}.

**Campos:**

- `Force` (`bool`)
- `RemoveVolumes` (`bool`)
- `RemoveLinks` (`bool`)

#### `type ReplicatedService` (struct)

```go
type ReplicatedService struct {
	Replicas *uint64 `json:"Replicas,omitempty"`
}
```

ReplicatedService holds the desired replica count for a replicated Swarm service.

**Campos:**

- `Replicas` (`*uint64`) — tag ``json:"Replicas,omitempty"``

#### `type RestartPolicy` (struct)

```go
type RestartPolicy struct {
	Name              string `json:"Name,omitempty"`
	MaximumRetryCount int    `json:"MaximumRetryCount,omitempty"`
}
```

RestartPolicy configures automatic container restarts.

**Campos:**

- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `MaximumRetryCount` (`int`) — tag ``json:"MaximumRetryCount,omitempty"``

#### `type ServiceMode` (struct)

```go
type ServiceMode struct {
	Replicated *ReplicatedService `json:"Replicated,omitempty"`
	Global     *struct{}          `json:"Global,omitempty"`
}
```

ServiceMode selects either Replicated or Global scheduling for a Swarm service.

**Campos:**

- `Replicated` (`*ReplicatedService`) — tag ``json:"Replicated,omitempty"``
- `Global` (`*struct{}`) — tag ``json:"Global,omitempty"``

#### `type ServiceSpec` (struct)

```go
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
```

ServiceSpec represents a Swarm service specification.

**Campos:**

- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `TaskTemplate` (`map[string]any`) — tag ``json:"TaskTemplate,omitempty"``
- `Mode` (`ServiceMode`) — tag ``json:"Mode,omitempty"``
- `UpdateConfig` (`map[string]any`) — tag ``json:"UpdateConfig,omitempty"``
- `RollbackConf` (`map[string]any`) — tag ``json:"RollbackConfig,omitempty"``
- `Networks` (`[]map[string]any`) — tag ``json:"Networks,omitempty"``
- `EndpointSpec` (`*EndpointSpec`) — tag ``json:"EndpointSpec,omitempty"``

#### `type ServiceStatus` (struct)

```go
type ServiceStatus struct {
	RunningTasks   uint64 `json:"RunningTasks"`
	DesiredTasks   uint64 `json:"DesiredTasks"`
	CompletedTasks uint64 `json:"CompletedTasks"`
}
```

ServiceStatus reports running vs desired task counts when Status=true is requested.

**Campos:**

- `RunningTasks` (`uint64`) — tag ``json:"RunningTasks"``
- `DesiredTasks` (`uint64`) — tag ``json:"DesiredTasks"``
- `CompletedTasks` (`uint64`) — tag ``json:"CompletedTasks"``

#### `type ServiceUpdateResponse` (struct)

```go
type ServiceUpdateResponse struct {
	Warnings []string `json:"Warnings"`
}
```

ServiceUpdateResponse holds daemon warnings returned by POST /services/{id}/update.

**Campos:**

- `Warnings` (`[]string`) — tag ``json:"Warnings"``

#### `type ServiceUpdateStatus` (struct)

```go
type ServiceUpdateStatus struct {
	State       string    `json:"State,omitempty"`
	StartedAt   time.Time `json:"StartedAt,omitempty"`
	CompletedAt time.Time `json:"CompletedAt,omitempty"`
	Message     string    `json:"Message,omitempty"`
}
```

ServiceUpdateStatus tracks rolling update progress on a Swarm service.

**Campos:**

- `State` (`string`) — tag ``json:"State,omitempty"``
- `StartedAt` (`time.Time`) — tag ``json:"StartedAt,omitempty"``
- `CompletedAt` (`time.Time`) — tag ``json:"CompletedAt,omitempty"``
- `Message` (`string`) — tag ``json:"Message,omitempty"``

#### `type StopContainerOptions` (struct)

```go
type StopContainerOptions struct {
	// TimeoutSeconds is the number of seconds to wait before killing the container.
	// When nil, the daemon default timeout is used.
	TimeoutSeconds *int
	// Signal overrides the stop signal when supported by the daemon.
	Signal string
}
```

StopContainerOptions configures POST /containers/{id}/stop and /restart.

**Campos:**

- `TimeoutSeconds` (`*int`): TimeoutSeconds is the number of seconds to wait before killing the container.
- `Signal` (`string`): Signal overrides the stop signal when supported by the daemon.

#### `type StreamType` (named)

```go
type StreamType byte
```

StreamType represents the 1-byte stream selector in Docker's 8-byte log header.

**Métodos:**

```go
func (s StreamType) String() string
```

- **Retornos:** `string`

String returns a human-readable stream name ("stdin", "stdout", "stderr", "systemerr").

#### `type SwarmContainerSpec` (struct)

```go
type SwarmContainerSpec struct {
	Image   string            `json:"Image,omitempty"`
	Labels  map[string]string `json:"Labels,omitempty"`
	Command []string          `json:"Command,omitempty"`
	Args    []string          `json:"Args,omitempty"`
	Env     []string          `json:"Env,omitempty"`
	Dir     string            `json:"Dir,omitempty"`
	User    string            `json:"User,omitempty"`
}
```

SwarmContainerSpec describes the container image and command inside a Swarm TaskTemplate.

**Campos:**

- `Image` (`string`) — tag ``json:"Image,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `Command` (`[]string`) — tag ``json:"Command,omitempty"``
- `Args` (`[]string`) — tag ``json:"Args,omitempty"``
- `Env` (`[]string`) — tag ``json:"Env,omitempty"``
- `Dir` (`string`) — tag ``json:"Dir,omitempty"``
- `User` (`string`) — tag ``json:"User,omitempty"``

#### `type SwarmInfo` (struct)

```go
type SwarmInfo struct {
	ID         string        `json:"ID"`
	Version    ObjectVersion `json:"Version"`
	CreatedAt  time.Time     `json:"CreatedAt"`
	UpdatedAt  time.Time     `json:"UpdatedAt"`
	Spec       SwarmSpec     `json:"Spec"`
	JoinTokens JoinTokens    `json:"JoinTokens,omitempty"`
}
```

SwarmInfo describes the Swarm cluster state returned by GET /swarm.

**Campos:**

- `ID` (`string`) — tag ``json:"ID"``
- `Version` (`ObjectVersion`) — tag ``json:"Version"``
- `CreatedAt` (`time.Time`) — tag ``json:"CreatedAt"``
- `UpdatedAt` (`time.Time`) — tag ``json:"UpdatedAt"``
- `Spec` (`SwarmSpec`) — tag ``json:"Spec"``
- `JoinTokens` (`JoinTokens`) — tag ``json:"JoinTokens,omitempty"``

#### `type SwarmNode` (struct)

```go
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
```

SwarmNode represents a cluster node returned by GET /nodes.

**Campos:**

- `ID` (`string`) — tag ``json:"ID"``
- `Version` (`ObjectVersion`) — tag ``json:"Version"``
- `CreatedAt` (`time.Time`) — tag ``json:"CreatedAt"``
- `UpdatedAt` (`time.Time`) — tag ``json:"UpdatedAt"``
- `Spec` (`NodeSpec`) — tag ``json:"Spec"``
- `Description` (`NodeDescription`) — tag ``json:"Description"``
- `Status` (`NodeStatus`) — tag ``json:"Status"``
- `ManagerStatus` (`*ManagerStatus`) — tag ``json:"ManagerStatus,omitempty"``

#### `type SwarmService` (struct)

```go
type SwarmService struct {
	ID            string               `json:"ID"`
	Version       ObjectVersion        `json:"Version"`
	CreatedAt     time.Time            `json:"CreatedAt"`
	UpdatedAt     time.Time            `json:"UpdatedAt"`
	Spec          ServiceSpec          `json:"Spec"`
	Endpoint      map[string]any       `json:"Endpoint,omitempty"`
	UpdateStatus  *ServiceUpdateStatus `json:"UpdateStatus,omitempty"`
	ServiceStatus *ServiceStatus       `json:"ServiceStatus,omitempty"`
}
```

SwarmService represents a Docker Swarm service returned by GET /services or GET /services/{id}.

**Campos:**

- `ID` (`string`) — tag ``json:"ID"``
- `Version` (`ObjectVersion`) — tag ``json:"Version"``
- `CreatedAt` (`time.Time`) — tag ``json:"CreatedAt"``
- `UpdatedAt` (`time.Time`) — tag ``json:"UpdatedAt"``
- `Spec` (`ServiceSpec`) — tag ``json:"Spec"``
- `Endpoint` (`map[string]any`) — tag ``json:"Endpoint,omitempty"``
- `UpdateStatus` (`*ServiceUpdateStatus`) — tag ``json:"UpdateStatus,omitempty"``
- `ServiceStatus` (`*ServiceStatus`) — tag ``json:"ServiceStatus,omitempty"``

**Métodos:**

```go
func (s SwarmService) Image() string
```

- **Retornos:** `string`

Image returns the container image configured inside Spec.TaskTemplate.ContainerSpec, if present.

```go
func (s SwarmService) Replicas() uint64
```

- **Retornos:** `uint64`

Replicas returns the configured replica count for a replicated service, or 0 for global services.

#### `type SwarmSpec` (struct)

```go
type SwarmSpec struct {
	Name   string            `json:"Name,omitempty"`
	Labels map[string]string `json:"Labels,omitempty"`
}
```

SwarmSpec holds cluster-wide Swarm configuration inside SwarmInfo.

**Campos:**

- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``

#### `type SwarmStatus` (struct)

```go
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
```

SwarmStatus summarizes local Swarm participation inside SystemInfo.

**Campos:**

- `NodeID` (`string`) — tag ``json:"NodeID"``
- `NodeAddr` (`string`) — tag ``json:"NodeAddr"``
- `LocalNodeState` (`string`) — tag ``json:"LocalNodeState"``
- `ControlAvailable` (`bool`) — tag ``json:"ControlAvailable"``
- `Error` (`string`) — tag ``json:"Error"``
- `Nodes` (`int`) — tag ``json:"Nodes"``
- `Managers` (`int`) — tag ``json:"Managers"``
- `Cluster` (`*SwarmInfo`) — tag ``json:"Cluster,omitempty"``

#### `type SwarmTask` (struct)

```go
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
```

SwarmTask represents an individual Swarm task returned by GET /tasks.

**Campos:**

- `ID` (`string`) — tag ``json:"ID"``
- `Version` (`ObjectVersion`) — tag ``json:"Version"``
- `CreatedAt` (`time.Time`) — tag ``json:"CreatedAt"``
- `UpdatedAt` (`time.Time`) — tag ``json:"UpdatedAt"``
- `Name` (`string`) — tag ``json:"Name,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `ServiceID` (`string`) — tag ``json:"ServiceID"``
- `Slot` (`int`) — tag ``json:"Slot,omitempty"``
- `NodeID` (`string`) — tag ``json:"NodeID,omitempty"``
- `Status` (`TaskStatus`) — tag ``json:"Status"``
- `DesiredState` (`string`) — tag ``json:"DesiredState"``

#### `type SystemInfo` (struct)

```go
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
```

SystemInfo describes the Docker Engine host and daemon state from GET /info.

**Campos:**

- `ID` (`string`) — tag ``json:"ID"``
- `Name` (`string`) — tag ``json:"Name"``
- `ServerVersion` (`string`) — tag ``json:"ServerVersion"``
- `OperatingSystem` (`string`) — tag ``json:"OperatingSystem"``
- `OSType` (`string`) — tag ``json:"OSType"``
- `Architecture` (`string`) — tag ``json:"Architecture"``
- `KernelVersion` (`string`) — tag ``json:"KernelVersion"``
- `NCPU` (`int`) — tag ``json:"NCPU"``
- `MemTotal` (`int64`) — tag ``json:"MemTotal"``
- `Containers` (`int`) — tag ``json:"Containers"``
- `ContainersRunning` (`int`) — tag ``json:"ContainersRunning"``
- `ContainersPaused` (`int`) — tag ``json:"ContainersPaused"``
- `ContainersStopped` (`int`) — tag ``json:"ContainersStopped"``
- `Images` (`int`) — tag ``json:"Images"``
- `Driver` (`string`) — tag ``json:"Driver"``
- `DockerRootDir` (`string`) — tag ``json:"DockerRootDir"``
- `Labels` (`[]string`) — tag ``json:"Labels,omitempty"``
- `Swarm` (`SwarmStatus`) — tag ``json:"Swarm"``

#### `type TaskContainerStatus` (struct)

```go
type TaskContainerStatus struct {
	ContainerID string `json:"ContainerID,omitempty"`
	PID         int    `json:"PID,omitempty"`
	ExitCode    int    `json:"ExitCode,omitempty"`
}
```

TaskContainerStatus identifies the underlying container for a running Swarm task.

**Campos:**

- `ContainerID` (`string`) — tag ``json:"ContainerID,omitempty"``
- `PID` (`int`) — tag ``json:"PID,omitempty"``
- `ExitCode` (`int`) — tag ``json:"ExitCode,omitempty"``

#### `type TaskFilter` (struct)

```go
type TaskFilter struct {
	ID           string
	Name         string
	Service      string
	Node         string
	Stack        string
	DesiredState string
	Labels       map[string]string
}
```

TaskFilter filters GET /tasks by stack, service, node, desired state, or custom labels.

**Campos:**

- `ID` (`string`)
- `Name` (`string`)
- `Service` (`string`)
- `Node` (`string`)
- `Stack` (`string`)
- `DesiredState` (`string`)
- `Labels` (`map[string]string`)

#### `type TaskStatus` (struct)

```go
type TaskStatus struct {
	Timestamp       time.Time           `json:"Timestamp"`
	State           string              `json:"State"`
	Message         string              `json:"Message,omitempty"`
	Err             string              `json:"Err,omitempty"`
	ContainerStatus TaskContainerStatus `json:"ContainerStatus,omitempty"`
}
```

TaskStatus describes the current execution state of a Swarm task.

**Campos:**

- `Timestamp` (`time.Time`) — tag ``json:"Timestamp"``
- `State` (`string`) — tag ``json:"State"``
- `Message` (`string`) — tag ``json:"Message,omitempty"``
- `Err` (`string`) — tag ``json:"Err,omitempty"``
- `ContainerStatus` (`TaskContainerStatus`) — tag ``json:"ContainerStatus,omitempty"``

#### `type TaskTemplate` (struct)

```go
type TaskTemplate struct {
	ContainerSpec *SwarmContainerSpec `json:"ContainerSpec,omitempty"`
	ForceUpdate   uint64              `json:"ForceUpdate,omitempty"`
	Runtime       string              `json:"Runtime,omitempty"`
}
```

TaskTemplate holds the task specification inside a Swarm ServiceSpec,
preserving any unknown fields via RawExtras when scaling services.

**Campos:**

- `ContainerSpec` (`*SwarmContainerSpec`) — tag ``json:"ContainerSpec,omitempty"``
- `ForceUpdate` (`uint64`) — tag ``json:"ForceUpdate,omitempty"``
- `Runtime` (`string`) — tag ``json:"Runtime,omitempty"``

#### `type VolumeListResponse` (struct)

```go
type VolumeListResponse struct {
	Volumes  []VolumeSummary `json:"Volumes"`
	Warnings []string        `json:"Warnings"`
}
```

VolumeListResponse wraps the GET /volumes response envelope.

**Campos:**

- `Volumes` (`[]VolumeSummary`) — tag ``json:"Volumes"``
- `Warnings` (`[]string`) — tag ``json:"Warnings"``

#### `type VolumeSummary` (struct)

```go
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
```

VolumeSummary represents a Docker volume returned by ListVolumes.

**Campos:**

- `Name` (`string`) — tag ``json:"Name"``
- `Driver` (`string`) — tag ``json:"Driver"``
- `Mountpoint` (`string`) — tag ``json:"Mountpoint"``
- `CreatedAt` (`string`) — tag ``json:"CreatedAt,omitempty"``
- `Status` (`map[string]any`) — tag ``json:"Status,omitempty"``
- `Labels` (`map[string]string`) — tag ``json:"Labels,omitempty"``
- `Scope` (`string`) — tag ``json:"Scope"``
- `Options` (`map[string]string`) — tag ``json:"Options,omitempty"``


# Referência: `infra/docker` (Docker Engine e Docker Swarm)

Use o módulo `github.com/promovaweb/go-sdk/infra/docker` (pacote `docker`) para inspecionar e orquestrar containers, imagens, redes, volumes, logs multiplexados e serviços Docker Swarm em agentes de deploy, CLIs, painéis PaaS e automações em VPS StayCloud, sem dependências externas.

## Importação

```go
import "github.com/promovaweb/go-sdk/infra/docker"
```

- **Go:** `go 1.27`, 100% biblioteca padrão pura, zero `replace`, zero CGO.

## Construtores e Opções

- `docker.NewUnixClient(socketPath string, opts ...docker.Option) *docker.Client`
  - `socketPath == ""` usa `docker.DefaultUnixSocket` (`"/var/run/docker.sock"`).
- `docker.NewHTTPClient(baseURL string, opts ...docker.Option) (*docker.Client, error)`
  - Aceita `http://`, `https://`, `tcp://` e `unix://`.
- Opções (`docker.Option`):
  - `docker.WithAPIVersion("v1.45")` (padrão `docker.DefaultAPIVersion`).
  - `docker.WithUnversionedAPI()`
  - `docker.WithHTTPClient(hc)`
  - `docker.WithTLSConfig(tlsCfg)` (clona o `*tls.Config` e promove `tcp://` ou `http://` para `https://`).
  - `docker.WithUserAgent("meu-agente/1.0")`

## Superfície Principal da API

- **Diagnóstico do Daemon:**
  - `Ping(ctx) (PingResponse, error)`
  - `SystemInfo(ctx) (SystemInfo, error)`
- **Containers:**
  - `ListContainers(ctx, ListContainersOptions) ([]ContainerSummary, error)`
  - `InspectContainer(ctx, id) (ContainerDetail, error)`
  - `CreateContainer(ctx, CreateContainerRequest) (CreateContainerResponse, error)`
  - `StartContainer(ctx, id) error`
  - `StopContainer(ctx, id, StopContainerOptions) error`
  - `RestartContainer(ctx, id, StopContainerOptions) error`
  - `RemoveContainer(ctx, id, RemoveContainerOptions) error`
- **Logs Multiplexados (8 bytes stdout/stderr):**
  - `ContainerLogs(ctx, id, LogOptions) ([]LogEntry, error)`
  - `ServiceLogs(ctx, serviceID, LogOptions) ([]LogEntry, error)`
  - `DemuxLogs(r io.Reader) ([]LogEntry, error)` (`StreamStdout = 1`, `StreamStderr = 2`; use `LogOptions{TTY: true}` quando o container tiver `Config.Tty = true`).
- **Imagens, Redes e Volumes:**
  - `ListImages(ctx, ListImagesOptions) ([]ImageSummary, error)`
  - `ListNetworks(ctx, ListNetworksOptions) ([]NetworkSummary, error)`
  - `ListVolumes(ctx, ListVolumesOptions) (VolumeListResponse, error)`
- **Docker Swarm:**
  - `SwarmInfo(ctx) (SwarmInfo, error)`
  - `ListNodes(ctx, ListNodesOptions) ([]SwarmNode, error)`
  - `ListServices(ctx, ListServicesOptions) ([]SwarmService, error)`
  - `InspectService(ctx, serviceID) (SwarmService, error)`
  - `ScaleService(ctx, serviceID, replicas uint64) (ServiceUpdateResponse, error)` (captura `Version.Index` + `Spec` completa e envia `POST /services/{id}/update?version={index}`).
  - `ListTasks(ctx, TaskFilter) ([]SwarmTask, error)` (filtra por `Stack`, `Service`, `Node`, `DesiredState`, `ID`, `Name` e `Labels`).

## Padrão Rápido de Uso

```go
client := docker.NewUnixClient("")

ping, err := client.Ping(ctx)
if err != nil {
	return err
}

if _, err := client.ScaleService(ctx, "app_worker", 4); err != nil {
	if docker.IsConflict(err) {
		// Version.Index mudou concorrentemente; repetir leitura/escala.
	}
	return err
}

logs, err := client.ServiceLogs(ctx, "app_worker", docker.LogOptions{Tail: "50"})
if err != nil {
	return err
}
for _, entry := range logs {
	fmt.Printf("[%s] %s", entry.Stream, entry.Text())
}
_ = ping
```

## Erros e Helpers

- `*docker.APIError{StatusCode, Message, Endpoint}`
- `docker.IsNotFound(err)` (HTTP 404) e `docker.IsConflict(err)` (HTTP 409)
- Sentinelas: `docker.ErrEmptyID`, `docker.ErrInvalidBaseURL`, `docker.ErrGlobalService`

## Validação Offline

```bash
cd infra/docker
GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

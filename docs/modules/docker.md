# `infra/docker` — Cliente Docker Engine e Docker Swarm em Stdlib Pura

O módulo `github.com/promovaweb/go-sdk/infra/docker` (pacote `docker`) fornece um cliente leve, seguro para uso concorrente e 100% em biblioteca padrão pura do Go (`go 1.27`, zero dependências externas) para a REST API da Docker Engine e do Docker Swarm.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/docker
```

## Recursos Principais

1. **Transporte Unix Socket e HTTP/TLS (`client.go`):**
   - `NewUnixClient(socketPath string, opts ...Option)` conecta ao daemon local via `net.Dialer` Unix (padrão `/var/run/docker.sock`).
   - `NewHTTPClient(baseURL string, opts ...Option)` aceita `http://`, `https://`, `tcp://` e `unix://`.
   - `WithAPIVersion("v1.45")` (padrão `DefaultAPIVersion`), `WithUnversionedAPI()`, `WithHTTPClient(*http.Client)`, `WithTLSConfig(*tls.Config)` e `WithUserAgent(string)`.
   - `Ping(ctx)` (`GET /_ping`) e `SystemInfo(ctx)` (`GET /info`).
2. **Ciclo de Vida de Containers (`containers.go`):**
   - `ListContainers(ctx, opts)` com suporte a `All`, `Limit`, `Size` e `Filters`.
   - `InspectContainer(ctx, id)`, `CreateContainer(ctx, req)`, `StartContainer(ctx, id)`, `StopContainer(ctx, id, opts)`, `RestartContainer(ctx, id, opts)` e `RemoveContainer(ctx, id, opts)`.
3. **Streaming e Demultiplexação de Logs (`DemuxLogs`):**
   - `ContainerLogs(ctx, id, opts)` e `ServiceLogs(ctx, serviceID, opts)` decodificam o protocolo binário multiplexado de 8 bytes da Docker Engine (`1` = `StreamStdout`, `2` = `StreamStderr`, 3 bytes zero de padding e `uint32` big-endian com o tamanho do frame).
   - `DemuxLogs(r io.Reader) ([]LogEntry, error)` pode ser chamado diretamente sobre qualquer `io.Reader` com frames da Engine.
   - Suporta containers com `Tty: true` via `LogOptions{TTY: true}`.
4. **Imagens, Redes e Volumes (`resources.go`):**
   - `ListImages(ctx, opts)` (`GET /images/json`).
   - `ListNetworks(ctx, opts)` (`GET /networks`).
   - `ListVolumes(ctx, opts)` (`GET /volumes`).
5. **Orquestração Docker Swarm (`swarm.go`):**
   - `SwarmInfo(ctx)` (`GET /swarm`) e `ListNodes(ctx, opts)` (`GET /nodes`).
   - `ListServices(ctx, opts)` (`GET /services`, incluindo `Status: true` para `RunningTasks`/`DesiredTasks`) e `InspectService(ctx, serviceID)`.
   - `ScaleService(ctx, serviceID, replicas)`: lê `Version.Index` e o mapa completo da `Spec`, preserva placement constraints, redes, secrets e configs sem perda, rejeita serviços `Global` com `ErrGlobalService` e envia `POST /services/{id}/update?version={index}`.
   - `ListTasks(ctx, TaskFilter)` com filtros prontos para `Stack` (`com.docker.stack.namespace`), `Service`, `Node`, `DesiredState`, `ID`, `Name` e `Labels`.

## Tabela de Opções do Cliente

| Opção | Comportamento |
| --- | --- |
| `WithAPIVersion("v1.45")` | Prefixa rotas versionadas com `/v1.45` (adiciona `v` automaticamente se omitido). |
| `WithUnversionedAPI()` | Envia requisições sem prefixo de versão na URL. |
| `WithHTTPClient(hc)` | Usa uma cópia do `*http.Client` informado mantendo transporte Unix ou TLS quando necessário. |
| `WithTLSConfig(tlsCfg)` | Aplica `tlsCfg.Clone()` no transporte HTTP e promove `http://` ou `tcp://` para `https://`. |
| `WithUserAgent(ua)` | Personaliza o cabeçalho `User-Agent`. |

## Exemplo Prático: Painel Swarm em VPS StayCloud

Em clusters Docker Swarm hospedados em VPS Linux na [StayCloud](https://cart.staycloud.com/aff?aff=343&to=vps-cloud&utm_source=afiliado&utm_campaign=promovaweb) *(link de afiliado: a Promovaweb recebe comissão pelas contratações)*, o cliente inspeciona serviços, escala réplicas e coleta logs dos containers de uma stack com poucas linhas:

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/docker"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client := docker.NewUnixClient("/var/run/docker.sock")

	info, err := client.SystemInfo(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Servidor %s | Swarm: %s (%d managers)\n",
		info.Name, info.Swarm.LocalNodeState, info.Swarm.Managers)

	// Escala o serviço da API para 3 réplicas com controle otimista de versão.
	if _, err := client.ScaleService(ctx, "app_api", 3); err != nil {
		panic(err)
	}

	// Lista todas as tasks ativas da stack "app".
	tasks, err := client.ListTasks(ctx, docker.TaskFilter{
		Stack:        "app",
		DesiredState: "running",
	})
	if err != nil {
		panic(err)
	}
	for _, t := range tasks {
		fmt.Printf("Task %s slot=%d estado=%s\n", t.ID, t.Slot, t.Status.State)
	}

	// Coleta as últimas 30 linhas de stdout e stderr do serviço.
	logs, err := client.ServiceLogs(ctx, "app_api", docker.LogOptions{
		Tail:       "30",
		Timestamps: true,
	})
	if err != nil {
		panic(err)
	}
	for _, entry := range logs {
		fmt.Printf("[%s] %s", entry.Stream, entry.Text())
	}
}
```

## Tratamento de Erros

Respostas HTTP fora da faixa `2xx` retornam `*docker.APIError`:

- `APIError.StatusCode`: código HTTP devolvido pelo daemon (`404`, `409`, `500`, etc.).
- `APIError.Message`: mensagem extraída do envelope JSON `{"message": "..."}` da Docker Engine.
- `APIError.Endpoint`: método e caminho consultado (ex.: `GET /v1.45/containers/abc/json`).
- Helpers prontos: `docker.IsNotFound(err)` (`404`) e `docker.IsConflict(err)` (`409`).
- Erros sentinela de validação: `docker.ErrEmptyID`, `docker.ErrInvalidBaseURL` e `docker.ErrGlobalService`.

## Testes e Validação Offline

```bash
cd infra/docker
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

A suíte valida Unix domain sockets reais em `t.TempDir()`, servidores HTTP/TLS locais com `httptest`, demultiplexação binária de 8 bytes e chamadas concorrentes sob `-race`.

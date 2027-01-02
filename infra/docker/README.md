# `infra/docker`: Cliente Docker Engine e Docker Swarm em Go Puro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/docker.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/docker)

O módulo `github.com/promovaweb/go-sdk/infra/docker` (pacote `docker`) entrega um cliente completo em biblioteca padrão pura do Go (`go 1.27`, zero dependências externas e zero `replace`) para operar a REST API da Docker Engine e do Docker Swarm via Unix Socket (`/var/run/docker.sock`) ou HTTP/HTTPS com mTLS.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/docker
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/docker`
- **Pacote Go:** `docker`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** zero (100% biblioteca padrão pura do Go, zero CGO e zero SDK pesado do Moby).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Arquitetura do Módulo

O cliente oficial da Docker traz dezenas de dependências transitivas (gRPC, OpenTelemetry, protobufs legados) que inflam o binário e dificultam auditorias. O pacote `infra/docker` resolve a comunicação direta com o daemon em cinco frentes enxutas:

1. **Transporte Unificado (`client.go`):**
   - `NewUnixClient(socketPath, opts...)` conecta via `net.Dialer` na rede `"unix"` (com padrão `/var/run/docker.sock` quando o caminho vem vazio).
   - `NewHTTPClient(baseURL, opts...)` aceita `http://`, `https://`, `tcp://` e `unix://`, promovendo automaticamente `tcp://` e `http://` para `https://` quando `WithTLSConfig` está presente.
   - Versão da API negociável por `WithAPIVersion("v1.45")` (padrão `DefaultAPIVersion = "v1.45"`) ou sem prefixo via `WithUnversionedAPI()`.
2. **Diagnóstico do Host (`Ping` e `SystemInfo`):**
   - `Ping(ctx)` valida conectividade em `/_ping` e extrai cabeçalhos como `Api-Version`, `Ostype`, `Builder-Version` e `Swarm`.
   - `SystemInfo(ctx)` lê `/info` com contagem de containers ativos/parados, CPUs, memória total, versão do kernel e estado de participação no Swarm.
3. **Ciclo Completo de Containers (`containers.go`):**
   - `ListContainers`, `InspectContainer`, `CreateContainer`, `StartContainer`, `StopContainer`, `RestartContainer` e `RemoveContainer`.
   - Suporte nativo aos filtros JSON da Docker Engine (`map[string][]string` convertidos para `map[string]map[string]bool` na query `filters`).
4. **Demultiplexador Real de Logs de 8 Bytes (`ContainerLogs`, `ServiceLogs`, `DemuxLogs`):**
   - A Docker Engine transmite `stdout` e `stderr` multiplexados em frames binários de 8 bytes (`[streamType, 0, 0, 0, size1, size2, size3, size4]` em big-endian `uint32`).
   - `DemuxLogs(r io.Reader)` valida o cabeçalho, protege contra tamanhos abusivos (limite defensivo de 64 MiB por frame) e devolve `[]LogEntry` separados entre `StreamStdout` (`1`) e `StreamStderr` (`2`).
   - Quando o container roda com `Tty: true` (`LogOptions{TTY: true}`), o leitor processa o fluxo bruto sem cabeçalho de 8 bytes.
5. **Recursos do Host e Orquestração Docker Swarm (`resources.go`, `swarm.go`):**
   - `ListImages`, `ListNetworks` e `ListVolumes` para painéis de infraestrutura e rotinas de limpeza.
   - `SwarmInfo`, `ListNodes`, `ListServices`, `InspectService`, `ScaleService`, `ServiceLogs` e `ListTasks`.
   - `ScaleService(ctx, serviceID, replicas)` lê o `Version.Index` e o mapa bruto `Spec` atual do serviço, preserva constraints de placement, secrets, configs e redes sem perda de campos, rejeita serviços em modo `Global` com `ErrGlobalService` e envia `POST /services/{id}/update?version={index}`.

---

## Operação de Docker Swarm na VPS StayCloud

Em servidores Linux na [StayCloud](https://cart.staycloud.com/aff?aff=343&to=vps-cloud&utm_source=afiliado&utm_campaign=promovaweb) *(link de afiliado: a Promovaweb recebe comissão pelas contratações)*, agentes de deploy, painéis administrativos e CLIs escritos em Go costumam rodar no manager do Swarm montando `/var/run/docker.sock` em modo somente leitura ou conectando via mTLS na rede privada entre managers.

Boas práticas para ambientes Docker Swarm na StayCloud:

- Identifique os servidores do cluster com labels padronizadas como `provider=staycloud` para direcionar cargas de trabalho stateful (bancos e filas) usando placement constraints.
- Use `ListTasks(ctx, TaskFilter{Stack: "minha_stack", DesiredState: "running"})` para monitorar réplicas saudáveis por stack.
- Em conexões TCP remotas entre máquinas, ative sempre mTLS com `WithTLSConfig` contendo certificado de cliente e CA própria; nunca exponha a porta `2375` sem autenticação TLS na internet pública.

---

## Exemplos de Uso

### 1. Conexão via Unix Socket, `Ping` e Diagnóstico do Servidor

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/docker"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Vazio usa automaticamente /var/run/docker.sock com API v1.45.
	client := docker.NewUnixClient("")

	ping, err := client.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Daemon status=%s api=%s swarm=%s\n", ping.Status, ping.APIVersion, ping.Swarm)

	info, err := client.SystemInfo(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Host: %s (%d CPUs, %d containers ativos)\n",
		info.Name, info.NCPU, info.ContainersRunning)
}
```

### 2. Ciclo de Vida de Container e Leitura de Logs Demultiplexados

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/docker"
)

func main() {
	ctx := context.Background()
	client := docker.NewUnixClient("/var/run/docker.sock", docker.WithAPIVersion("v1.45"))

	created, err := client.CreateContainer(ctx, docker.CreateContainerRequest{
		Name: "worker-relatorios",
		Config: docker.ContainerConfig{
			Image:  "alpine:3.20",
			Cmd:    []string{"sh", "-c", "echo 'iniciando lote'; echo 'aviso de memoria' >&2"},
			Labels: map[string]string{"provider": "staycloud", "app": "relatorios"},
		},
	})
	if err != nil {
		panic(err)
	}

	if err := client.StartContainer(ctx, created.ID); err != nil {
		panic(err)
	}

	entries, err := client.ContainerLogs(ctx, created.ID, docker.LogOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       "100",
		Timestamps: true,
	})
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		fmt.Printf("[%s] %s", entry.Stream, entry.Text())
	}

	timeout := 5
	_ = client.StopContainer(ctx, created.ID, docker.StopContainerOptions{TimeoutSeconds: &timeout})
	_ = client.RemoveContainer(ctx, created.ID, docker.RemoveContainerOptions{
		Force:         true,
		RemoveVolumes: true,
	})
}
```

### 3. Escalonamento de Serviço Docker Swarm e Consulta de Tasks por Stack

```go
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/docker"
)

func main() {
	ctx := context.Background()

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS13,
		// Configure RootCAs e Certificates para mTLS com o manager na StayCloud.
	}

	client, err := docker.NewHTTPClient(
		"tcp://10.10.0.1:2376",
		docker.WithAPIVersion("v1.45"),
		docker.WithTLSConfig(tlsCfg),
	)
	if err != nil {
		panic(err)
	}

	// Lista todos os serviços com contagem de tasks ativas vs desejadas.
	services, err := client.ListServices(ctx, docker.ListServicesOptions{Status: true})
	if err != nil {
		panic(err)
	}
	for _, svc := range services {
		fmt.Printf("Service %s (%s) -> replicas=%d\n", svc.Spec.Name, svc.Image(), svc.Replicas())
	}

	// Escala o serviço preservando Version.Index e toda a Spec atual.
	_, err = client.ScaleService(ctx, "app_api", 4)
	if err != nil {
		if docker.IsConflict(err) {
			fmt.Println("Conflito de versão concorrente no Swarm; tente novamente.")
		} else if errors.Is(err, docker.ErrGlobalService) {
			fmt.Println("Serviço em modo Global não aceita número fixo de réplicas.")
		} else {
			panic(err)
		}
	}

	// Filtra tasks em execução pertencentes à stack "app".
	tasks, err := client.ListTasks(ctx, docker.TaskFilter{
		Stack:        "app",
		DesiredState: "running",
	})
	if err != nil {
		panic(err)
	}
	for _, task := range tasks {
		fmt.Printf("Task %s slot=%d host=%s container=%s\n",
			task.ID, task.Slot, task.NodeID, task.Status.ContainerStatus.ContainerID)
	}
}
```

### 4. Tratamento Tipado de Erros da Engine (`APIError`)

```go
detail, err := client.InspectContainer(ctx, "container-inexistente")
if err != nil {
	if docker.IsNotFound(err) {
		fmt.Println("Container não encontrado no host.")
		return
	}
	var apiErr *docker.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("HTTP %d em %s: %s\n", apiErr.StatusCode, apiErr.Endpoint, apiErr.Message)
		return
	}
	panic(err)
}
_ = detail
```

---

## Referência Rápida da API

### Construtores e Opções

| Símbolo | Descrição |
| --- | --- |
| `NewUnixClient(socketPath string, opts ...Option) *Client` | Conecta via Unix domain socket (padrão `/var/run/docker.sock`). |
| `NewHTTPClient(baseURL string, opts ...Option) (*Client, error)` | Conecta via `http://`, `https://`, `tcp://` ou `unix://`. |
| `WithAPIVersion(version string) Option` | Define a versão da API REST (padrão `"v1.45"`). |
| `WithUnversionedAPI() Option` | Remove o prefixo de versão dos caminhos HTTP. |
| `WithHTTPClient(client *http.Client) Option` | Injeta um `*http.Client` customizado. |
| `WithTLSConfig(cfg *tls.Config) Option` | Configura TLS/mTLS e promove `http://` ou `tcp://` para `https://`. |
| `WithUserAgent(ua string) Option` | Define o cabeçalho `User-Agent` enviado em todas as chamadas. |

### Operações do Cliente

| Categoria | Métodos |
| --- | --- |
| Sistema | `Ping(ctx)`, `SystemInfo(ctx)` |
| Containers | `ListContainers`, `InspectContainer`, `CreateContainer`, `StartContainer`, `StopContainer`, `RestartContainer`, `RemoveContainer` |
| Logs e Demux | `ContainerLogs(ctx, id, opts)`, `ServiceLogs(ctx, serviceID, opts)`, `DemuxLogs(r io.Reader)` |
| Recursos | `ListImages(ctx, opts)`, `ListNetworks(ctx, opts)`, `ListVolumes(ctx, opts)` |
| Docker Swarm | `SwarmInfo(ctx)`, `ListNodes(ctx, opts)`, `ListServices(ctx, opts)`, `InspectService(ctx, id)`, `ScaleService(ctx, id, replicas)`, `ListTasks(ctx, filter)` |
| Erros | `*APIError`, `IsNotFound(err)`, `IsConflict(err)`, `ErrEmptyID`, `ErrInvalidBaseURL`, `ErrGlobalService` |

---

## Testes Offline

Todos os testes rodam 100% offline usando `httptest.NewServer`, `httptest.NewTLSServer` e servidores Unix Socket reais criados dentro de `t.TempDir()`, sem tocar no daemon Docker da máquina local e sem acesso à rede externa:

```bash
cd infra/docker
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

Cenários cobertos pela suíte:

- Comunicação completa sobre Unix domain socket temporário (`Ping`, `SystemInfo` e concorrência com 16 goroutines sob `-race`).
- Negociação de versão da API (`v1.45`, `v1.46`, sem versão) e upgrade automático `tcp://` para `https://` com `WithTLSConfig`.
- CRUD completo de containers (`Create`, conflito HTTP 409, `Start`, `Inspect`, `Restart`, `Stop`, `Remove` e `IsNotFound` HTTP 404).
- Parser `DemuxLogs` para frames multiplexados de 8 bytes (`stdout`, `stderr`, frame vazio, cabeçalho truncado, padding inválido e payload truncado).
- Listagem de imagens, redes overlay e volumes locais.
- Orquestração Docker Swarm (`SwarmInfo`, `ListNodes`, `ListServices`, `InspectService`, preservação integral da `Spec` no `ScaleService`, proteção `ErrGlobalService`, `ServiceLogs` e filtragem de `ListTasks` por stack).

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

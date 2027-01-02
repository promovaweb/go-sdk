# `runtime/supervisor`: Supervisor de Serviços, Graceful Shutdown e FileLock Cross-Process em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/supervisor.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/supervisor)

O pacote `supervisor` (`github.com/promovaweb/go-sdk/runtime/supervisor`) orquestra subsistemas de longa duração dentro do mesmo binário Go (servidor HTTP, scheduler, workers de fila, broadcast hub, pontes SSE) com políticas de reinício automático, backoff exponencial com jitter, *circuit breaker*, recuperação segura de `panic`, encerramento coordenado em ordem reversa e lock exclusivo de instância única em disco (`FileLock`).

## Visão Geral

Aplicações modernas em Go frequentemente consolidam múltiplos loops concorrentes no mesmo executável single-binary. Sem supervisão estruturada, um `panic` isolado em um worker secundário derruba o processo inteiro, falhas transitórias geram loops infinitos sem backoff, e o encerramento via `SIGTERM` fecha o banco de dados antes de drenar o servidor HTTP.

O módulo `runtime/supervisor` resolve esses problemas usando **100% biblioteca padrão pura do Go**, sem dependências externas e sem CGO.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/supervisor
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/supervisor`
- **Pacote Go:** `supervisor`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** 100% biblioteca padrão do Go (`context`, `crypto/rand`, `os`, `runtime/debug`, `sync`, `syscall`, `time`). Zero dependências externas, zero `replace` e zero CGO.

---

## Arquitetura e Garantias Operacionais

1. **Políticas de Reinício (`RestartPolicy`):**
   - `RestartOnFailure` (padrão): reinicia o serviço apenas quando retorna erro diferente de `nil` ou sofre `panic` fora do encerramento.
   - `RestartAlways`: reinicia o serviço sempre que a função retorna (mesmo com `nil`), enquanto o supervisor estiver ativo.
   - `RestartNever`: executa o serviço no máximo uma vez; se falhar, transiciona diretamente para `failed`.
2. **Isolamento de `panic` (`PanicError`):**
   - Cada goroutine gerenciada envolve a execução em `recover()`, capturando o valor do pânico e o stack trace (`debug.Stack()`) em `*supervisor.PanicError` sem derrubar os demais subsistemas do binário.
3. **Backoff Exponencial com Equal Jitter:**
   - Configurado via `WithBackoff(min, max)`. A cada tentativa consecutiva, o atraso dobra até `max`, aplicando jitter criptográfico uniforme em `[0.5 * base, 1.0 * base]` para evitar *thundering herd*.
4. **Circuit Breaker por Janela Deslizante:**
   - Configurado via `WithCircuitBreaker(maxRestarts, window)`. Quando um serviço excede `maxRestarts` dentro da janela `window`, o circuito abre com `ErrCircuitOpen` e o serviço entra no estado `failed`.
5. **Graceful Shutdown em Ordem Reversa:**
   - Quando o `ctx` passado a `Run(ctx)` é cancelado (por exemplo, via `signal.NotifyContext` em `SIGINT`/`SIGTERM`), os serviços são encerrados sequencialmente **na ordem inversa de registro**, respeitando o orçamento global `WithShutdownTimeout(d)`.
   - Isso garante que camadas superiores (HTTP server, consumidores de fila) parem de aceitar trabalho antes que camadas base (event bus, conexões locais) sejam encerradas.
6. **Observabilidade Instantânea (`HealthSnapshot`):**
   - Retorna `[]ServiceHealth` na ordem exata de registro com `Name`, `State` (`starting`, `running`, `restarting`, `stopped`, `failed`), `Restarts`, `LastError`, `StartedAt`, `UpdatedAt` e `Uptime` — pronto para serializar em JSON em `/healthz` ou diagnósticos de `core/doctor`.
7. **Lock Cross-Process de Instância Única (`FileLock`):**
   - `Acquire(path)` / `TryAcquire(path)` utiliza `syscall.Flock(fd, LOCK_EX|LOCK_NB)` em sistemas Unix e grava JSON com `pid` e `acquired_at` (UTC), retornando `ErrLockHeld` imediatamente caso outra instância do binário já esteja segurando o diretório de dados ou banco SQLite.

---

## Exemplos de Uso

### 1. Orquestração Completa com `signal.NotifyContext` e Ordem Reversa

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sup := supervisor.New(
		supervisor.WithShutdownTimeout(10 * time.Second),
	)

	// 1º registrado -> último a encerrar no shutdown.
	_ = sup.Register("event-dispatcher", func(svcCtx context.Context) error {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-svcCtx.Done():
				fmt.Println("event-dispatcher drenado")
				return nil
			case <-ticker.C:
				// processa eventos internos
			}
		}
	})

	// 2º registrado -> encerra antes do event-dispatcher.
	mux := http.NewServeMux()
	srv := &http.Server{Addr: "127.0.0.1:8080", Handler: mux}

	_ = sup.Register("http-api", func(svcCtx context.Context) error {
		errCh := make(chan error, 1)
		go func() {
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
				return
			}
			errCh <- nil
		}()

		select {
		case err := <-errCh:
			return err
		case <-svcCtx.Done():
			shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			fmt.Println("http-api encerrando conexões ativas")
			return srv.Shutdown(shutCtx)
		}
	}, supervisor.WithRestartPolicy(supervisor.RestartOnFailure))

	if err := sup.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "supervisor encerrou com erro: %v\n", err)
		os.Exit(1)
	}
}
```

### 2. Worker Resiliente com Backoff, Circuit Breaker e Callback de Estado

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func main() {
	sup := supervisor.New()

	attempt := 0
	err := sup.Register(
		"webhook-consumer",
		func(ctx context.Context) error {
			attempt++
			if attempt == 1 {
				panic("payload malformado inesperado")
			}
			if attempt == 2 {
				return errors.New("timeout temporário no broker")
			}
			// Na 3ª tentativa, conclui o lote com sucesso e encerra sem erro.
			return nil
		},
		supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
		supervisor.WithBackoff(50*time.Millisecond, 500*time.Millisecond),
		supervisor.WithCircuitBreaker(5, time.Minute),
		supervisor.WithOnStateChange(func(h supervisor.ServiceHealth) {
			fmt.Printf("[%s] state=%s restarts=%d last_err=%q\n",
				h.Name, h.State, h.Restarts, h.LastError)
		}),
	)
	if err != nil {
		panic(err)
	}

	if err := sup.Run(context.Background()); err != nil {
		panic(err)
	}

	for _, snap := range sup.HealthSnapshot() {
		fmt.Printf("final: service=%s state=%s restarts=%d\n",
			snap.Name, snap.State, snap.Restarts)
	}
}
```

### 3. Endpoint `/healthz` com `HealthSnapshot`

```go
package main

import (
	"encoding/json"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func NewHealthHandler(sup *supervisor.Supervisor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		services := sup.HealthSnapshot()
		status := http.StatusOK
		for _, svc := range services {
			if svc.State == supervisor.StateFailed {
				status = http.StatusServiceUnavailable
				break
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":       status == http.StatusOK,
			"services": services,
		})
	}
}
```

### 4. Proteção de Banco SQLite Local com `FileLock` Cross-Process

```go
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func main() {
	dataDir := filepath.Join(os.TempDir(), "meu-daemon-local")
	lockPath := filepath.Join(dataDir, "instance.lock")

	lock, err := supervisor.Acquire(lockPath)
	if err != nil {
		if errors.Is(err, supervisor.ErrLockHeld) {
			fmt.Fprintf(os.Stderr, "outra instância já está em execução (%s)\n", lockPath)
			os.Exit(1)
		}
		panic(err)
	}
	defer func() {
		_ = lock.Release()
	}()

	fmt.Printf("instância única ativa: pid=%d lock=%s acquired_at=%s\n",
		lock.PID(), lock.Path(), lock.AcquiredAt().Format("2006-01-02T15:04:05Z"))
}
```

---

## Referência da API

### Construtores e Opções do `Supervisor`

| Símbolo | Descrição |
| --- | --- |
| `New(opts ...Option) *Supervisor` | Cria uma nova instância de `Supervisor`. |
| `WithShutdownTimeout(d time.Duration) Option` | Tempo máximo total para encerrar todos os serviços em ordem reversa (padrão: `15s`). |
| `WithClock(fn func() time.Time) Option` | Substitui o relógio usado em timestamps UTC, cálculo de `Uptime` e janela do *circuit breaker*. |
| `(*Supervisor).Register(name string, fn ServiceFunc, opts ...ServiceOption) error` | Registra um serviço nomeado único antes da execução de `Run`. |
| `(*Supervisor).HealthSnapshot() []ServiceHealth` | Retorna cópia imutável da saúde de todos os serviços na ordem de registro. |
| `(*Supervisor).Run(ctx context.Context) error` | Inicia todos os serviços e aguarda término natural ou cancelamento de `ctx`. |

### Opções por Serviço (`ServiceOption`)

| Opção | Descrição |
| --- | --- |
| `WithRestartPolicy(p RestartPolicy)` | Define `RestartAlways`, `RestartOnFailure` (padrão) ou `RestartNever`. |
| `WithBackoff(min, max time.Duration)` | Configura limites do backoff exponencial com jitter (padrão: `100ms` a `10s`). |
| `WithCircuitBreaker(maxRestarts int, window time.Duration)` | Abre o circuito com `ErrCircuitOpen` após `maxRestarts` reinícios dentro de `window`. |
| `WithOnStateChange(fn func(ServiceHealth))` | Callback síncrono disparado a cada transição de estado do serviço. |

### `FileLock` e Metadados

| Símbolo | Descrição |
| --- | --- |
| `Acquire(path string) (*FileLock, error)` | Adquire lock exclusivo não bloqueante no caminho informado. |
| `TryAcquire(path string) (*FileLock, error)` | Mesmo comportamento não bloqueante de `Acquire`; retorna `ErrLockHeld` se ocupado. |
| `(*FileLock).Release() error` | Libera o lock no sistema operacional e fecha o descritor (idempotente). |
| `(*FileLock).Path() string` | Caminho absoluto limpo do arquivo de lock. |
| `(*FileLock).PID() int` | PID gravado no momento da aquisição. |
| `(*FileLock).AcquiredAt() time.Time` | Timestamp UTC gravado no momento da aquisição. |
| `LockMetadata` | Estrutura JSON (`{"pid": ..., "acquired_at": ...}`) persistida no arquivo de lock. |

### Erros Sentinela e Tipos de Erro

- `ErrInvalidServiceName`: nome de serviço vazio ou apenas espaços.
- `ErrNilServiceFunc`: `ServiceFunc` nula passada em `Register`.
- `ErrDuplicateService`: nome de serviço já registrado no `Supervisor`.
- `ErrAlreadyRunning`: tentativa de chamar `Register` ou `Run` com o supervisor já em execução.
- `ErrCircuitOpen`: serviço excedeu o limite de reinícios na janela do *circuit breaker*.
- `ErrShutdownTimeout`: um ou mais serviços não encerraram dentro de `ShutdownTimeout`.
- `ErrLockHeld`: lock de arquivo já mantido por outro processo ou handle ativo.
- `ErrInvalidLockPath`: caminho de arquivo de lock vazio.
- `*PanicError`: encapsula `Service`, `Value` e `Stack` quando um serviço entra em `panic`.

---

## Testes Offline

```bash
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

Todos os testes rodam 100% offline, sem rede e sem CGO, validando políticas de reinício, backoff exponencial, captura de `panic`, abertura de *circuit breaker*, `HealthSnapshot` concorrente sob `-race`, *graceful shutdown* em ordem reversa, timeout de encerramento e contenção real cross-process de `FileLock` usando subprocesso filho.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.

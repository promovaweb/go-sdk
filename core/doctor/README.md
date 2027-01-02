# `core/doctor`: Motor de Diagnóstico de Ambiente

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/doctor.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/doctor)

O pacote `doctor` fornece um motor reutilizável de diagnóstico de ambiente para CLIs, servidores e aplicações Go. Ele executa verificações em paralelo ou em sequência, aplica timeout por check, recupera panics automaticamente e gera relatórios em texto ou JSON prontos para terminal, readiness probes e pipelines de CI.

Construído exclusivamente com a biblioteca padrão do Go (`go 1.27`), sem dependências externas.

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
go get github.com/promovaweb/go-sdk/core/doctor
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/doctor`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go (zero dependências externas).

---

## Arquitetura e Segurança

- **Zero vazamento de segredos:** `EnvCheck` reporta apenas o nome das variáveis ausentes ou presentes, nunca imprimindo os valores armazenados no ambiente.
- **Isolamento de falhas:** cada check é executado com `recover()` automático; um panic em uma verificação vira `StatusFail` sem derrubar a CLI nem o servidor.
- **Timeout por check:** `WithTimeout` garante que checks de rede lentos (como `HTTPCheck`) não travem o comando `doctor` nem o readiness probe.
- **Ordem determinística:** mesmo com `WithParallel(true)`, o `Report.Results` preserva a ordem em que os checks foram registrados.
- **Testabilidade offline:** `EnvCheck.LookupEnv`, `BinaryCheck.LookPath` e `HTTPCheck.Client` são injetáveis para testes unitários determinísticos.

---

## Exemplos de Uso

### 1. Diagnóstico Completo de CLI com Saída em Texto e Exit Code

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/core/doctor"
)

func main() {
	runner := doctor.NewRunner(
		doctor.WithParallel(true),
		doctor.WithTimeout(5*time.Second),
	)

	runner.Register(
		doctor.NewEnvCheck("env", "APP_ENV", "DATABASE_URL"),
		doctor.NewBinaryCheck("git", "Instale o Git em https://git-scm.com"),
		doctor.NewDirWritableCheck("tmp", os.TempDir()),
		doctor.NewHTTPCheck("api", "http://localhost:8080/health"),
		doctor.NamedCheck("versao-config", func(ctx context.Context) doctor.Result {
			return doctor.Result{
				Status:  doctor.StatusOK,
				Message: "configuração válida",
			}
		}),
	)

	report := runner.Run(context.Background())
	fmt.Print(report.Text())
	os.Exit(report.ExitCode())
}
```

### 2. Endpoint HTTP de Readiness em JSON

```go
package main

import (
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/core/doctor"
)

func readinessHandler(runner *doctor.Runner) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report := runner.Run(r.Context())
		raw, err := report.JSON()
		if err != nil {
			http.Error(w, "falha ao serializar relatório", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if !report.OK() {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_, _ = w.Write(raw)
	}
}

func newDefaultRunner() *doctor.Runner {
	r := doctor.NewRunner(doctor.WithParallel(true), doctor.WithTimeout(2*time.Second))
	r.Register(doctor.NewEnvCheck("env", "PORT"))
	return r
}
```

---

## Referência Completa da API

### Status, Result e Report

| Símbolo | Descrição |
| --- | --- |
| `Status` | `StatusOK` (`"ok"`), `StatusWarn` (`"warn"`), `StatusFail` (`"fail"`) |
| `Result` | `Name`, `Status`, `Message`, `Hint`, `Duration`, `Details map[string]string` |
| `Report` | `Status`, `Results`, `Passed`, `Warnings`, `Failed`, `Duration`, `Timestamp` |
| `(Report) OK() bool` | Retorna `true` quando não há falhas (`Failed == 0`) |
| `(Report) ExitCode() int` | Retorna `0` se `OK()`, ou `1` caso contrário |
| `(Report) JSON() ([]byte, error)` | Serializa o relatório em JSON indentado |
| `(Report) Text() string` | Renderiza relatório legível para terminal |

### Checks e Runner

- **`Check`**: interface com `Name() string` e `Run(ctx context.Context) Result`.
- **`CheckFunc` / `NamedCheck(name, fn)`**: adaptadores para funções inline.
- **`NewRunner(opts ...RunnerOption) *Runner`**: cria o executor.
- **`WithParallel(bool)`**: executa checks em paralelo preservando a ordem no relatório.
- **`WithTimeout(time.Duration)`**: define timeout individual por check.
- **`(*Runner) Register(checks ...Check)`**: registra um ou mais checks.
- **`(*Runner) Run(ctx context.Context) Report`**: executa todos os checks registrados.

### Checks Embutidos

- **`EnvCheck` (`NewEnvCheck(name, vars...)`)**: valida variáveis de ambiente sem expor valores. Aceita `LookupEnv`.
- **`BinaryCheck` (`NewBinaryCheck(binary, hint)`)**: verifica executável no `PATH` e exibe `Hint` se ausente. Aceita `LookPath`.
- **`DirWritableCheck` (`NewDirWritableCheck(name, dir)`)**: valida escrita criando e removendo arquivo temporário.
- **`HTTPCheck` (`NewHTTPCheck(name, url)`)**: valida endpoint HTTP (2xx por padrão ou `ExpectedStatus`). Aceita `*http.Client`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd core/doctor && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `core/doctor` (`github.com/promovaweb/go-sdk/core/doctor`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `EnvCheck`, `BinaryCheck`, `DirWritableCheck`, `HTTPCheck`, `Status`, `Result`, `Check`, `CheckFunc`, `Report`, `RunnerOption`, `Runner`.
- **Opções `With*`:** `WithParallel`, `WithTimeout`.
- **Construtores e funções:** `NewEnvCheck`, `NewBinaryCheck`, `NewDirWritableCheck`, `NewHTTPCheck`, `NamedCheck`, `NewRunner`.
- **Métodos principais:** `Name`, `Run`, `OK`, `ExitCode`, `JSON`, `Text`, `Register`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/core/doctor`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd core/doctor && GOWORK=off go vet ./...
cd core/doctor && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

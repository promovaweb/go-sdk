# `core/doctor` — Motor de Diagnóstico de Ambiente

## Visão Geral e Casos de Uso

O pacote `core/doctor` executa verificações de saúde do ambiente em paralelo ou em série, com timeout por check, recuperação de panics e saída pronta para terminal (`Text()`) ou integração com ferramentas (`JSON()`). É **stdlib pura**.

- **Termfy Go**: implementa o subcomando `meu-cli doctor --json` para validar variáveis de ambiente, binários no `PATH` e diretórios graváveis.
- **Full-Stack Go**: verifica conectividade HTTP de dependências internas e expõe status consolidado (`ok`, `warn`, `fail`).
- **Laravel Go**: integra `ExitCode()` (`0` ou `1`) diretamente em pipelines de CI e scripts de deploy.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/doctor
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Zero vazamento de segredos**: `EnvCheck` registra apenas `"set"` ou `"missing"` em `Result.Details`, jamais o valor da variável.
- **Recuperação de panics**: `executeCheck` intercepta panics em checks individuais e converte em `StatusFail` sem derrubar o restante do relatório.
- **Timeout isolado**: cada check recebe um subcontexto com `WithTimeout` (padrão `10s`; `<= 0` desabilita).
- **Execução determinística**: mesmo em modo paralelo (`WithParallel(true)`), os resultados preservam a ordem de registro em `Report.Results`.
- **Limpeza automática**: `DirWritableCheck` cria um arquivo temporário `.doctor-write-test-*` e o remove imediatamente após fechar.

## Exemplos Completos de Código em Go

### Exemplo 1: Diagnóstico completo em CLI com saída texto ou JSON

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
	).Register(
		doctor.NewEnvCheck("env:app", "APP_ENV", "API_TOKEN"),
		doctor.NewBinaryCheck("git", "Instale o git e inclua no PATH"),
		doctor.NewDirWritableCheck("dir:tmp", os.TempDir()),
		doctor.NamedCheck("custom:version", func(_ context.Context) doctor.Result {
			return doctor.Result{Status: doctor.StatusOK, Message: "versão compatível"}
		}),
	)

	report := runner.Run(context.Background())
	fmt.Print(report.Text())
	os.Exit(report.ExitCode())
}
```

### Exemplo 2: `HTTPCheck` com `Status` esperado customizado

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/core/doctor"
)

func main() {
	chk := doctor.NewHTTPCheck("api:health", "https://example.com/healthz")
	chk.ExpectedStatus = http.StatusOK
	chk.Hint = "Confirme se o servidor HTTP está em execução."

	report := doctor.NewRunner().Register(chk).Run(context.Background())
	data, _ := report.JSON()
	fmt.Println(string(data))
}
```

## Referência Completa da API

### Constantes de status

- `StatusOK = "ok"`
- `StatusWarn = "warn"`
- `StatusFail = "fail"`

### Tipos e interfaces

- `Result`: `{Name, Status, Message, Hint, Duration, Details}`.
- `Check`: `Name() string`, `Run(ctx context.Context) Result`.
- `CheckFunc` e `NamedCheck(name string, fn CheckFunc) Check`.
- `Report`: `{Status, Results, Passed, Warnings, Failed, Duration, Timestamp}` com `OK() bool`, `ExitCode() int`, `JSON() ([]byte, error)` e `Text() string`.
- `RunnerOption`: `WithParallel(bool)` (padrão `true`), `WithTimeout(time.Duration)` (padrão `10s`).
- `Runner`: `NewRunner(opts...)`, `Register(checks...) *Runner`, `Run(ctx) Report`.

### Checks embutidos

- `EnvCheck` / `NewEnvCheck(name string, vars ...string)` — campo `LookupEnv` injetável para testes.
- `BinaryCheck` / `NewBinaryCheck(binary, hint string)` — campo `LookPath` injetável para testes.
- `DirWritableCheck` / `NewDirWritableCheck(name, dir string)` — testa existência e permissão de escrita.
- `HTTPCheck` / `NewHTTPCheck(name, url string)` — campos `Method`, `ExpectedStatus`, `Hint`, `Client` injetáveis para testes.

## Testes Offline

```bash
cd core/doctor && go test -race ./...
```

- Injete `EnvCheck.LookupEnv`, `BinaryCheck.LookPath`, `t.TempDir()` em `DirWritableCheck` e `httptest.NewServer` em `HTTPCheck.Client` para testar todos os cenários sem rede nem mutação do ambiente real.

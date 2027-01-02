# `core/doctor` — Diagnóstico de Ambiente

Motor de diagnóstico de ambiente para CLIs, servidores e apps em **Go puro (stdlib)**. Executa verificações em paralelo ou em série, com timeout isolado por check, recuperação de panics e saída pronta para terminal (`Text()`) ou automação (`JSON()`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/doctor
```

Import path: `github.com/promovaweb/go-sdk/core/doctor` (zero dependências externas).

## Quando Usar e Integrações

- **Subcomando `doctor`**: valide variáveis de ambiente, binários no `PATH`, diretórios graváveis e saúde HTTP de dependências no boot ou via CLI (`doctor --json`).
- **CI e deploy**: use `report.ExitCode()` (`0` ou `1`) para interromper pipelines quando algum check crítico falhar.
- **Integrações recomendadas**:
  - `core/config`: validar se chaves obrigatórias estão presentes antes de subir o serviço.
  - `infra/media`: combinar com `media.CheckDependencies` para checar `ffmpeg`, `ffprobe` e `magick`.
  - `runtime/cli`: expor comando `doctor` com flag `--json`.
  - `runtime/server`: expor status consolidado em endpoints de healthcheck.

## Exemplo Completo de Uso

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/core/doctor"
)

func main() {
	httpCheck := doctor.NewHTTPCheck("api:health", "https://example.com/healthz")
	httpCheck.ExpectedStatus = http.StatusOK
	httpCheck.Hint = "Verifique se a API está acessível."

	runner := doctor.NewRunner(
		doctor.WithParallel(true),
		doctor.WithTimeout(5*time.Second),
	).Register(
		doctor.NewEnvCheck("env:app", "APP_ENV", "API_TOKEN"),
		doctor.NewBinaryCheck("git", "Instale o git e inclua no PATH"),
		doctor.NewDirWritableCheck("dir:tmp", os.TempDir()),
		httpCheck,
		doctor.NamedCheck("custom:runtime", func(_ context.Context) doctor.Result {
			return doctor.Result{
				Status:  doctor.StatusOK,
				Message: "ambiente pronto",
			}
		}),
	)

	report := runner.Run(context.Background())
	if len(os.Args) > 1 && os.Args[1] == "--json" {
		data, _ := report.JSON()
		fmt.Println(string(data))
	} else {
		fmt.Print(report.Text())
	}
	os.Exit(report.ExitCode())
}
```

## Principais Tipos, Opções e Checks

### Constantes de Status

- `StatusOK = "ok"`
- `StatusWarn = "warn"`
- `StatusFail = "fail"`

### Tipos e Runner

- `Result`: `Name`, `Status`, `Message`, `Hint`, `Duration`, `Details map[string]string`.
- `Check`: interface com `Name() string` e `Run(ctx context.Context) Result`.
- `CheckFunc` e `NamedCheck(name string, fn CheckFunc) Check`.
- `Report`: `Status`, `Results`, `Passed`, `Warnings`, `Failed`, `Duration`, `Timestamp`.
  - Métodos: `OK() bool`, `ExitCode() int`, `JSON() ([]byte, error)`, `Text() string`.
- `Runner`: `NewRunner(opts ...RunnerOption)`, `Register(checks ...Check) *Runner`, `Run(ctx context.Context) Report`.
  - `WithParallel(bool)` (padrão `true`).
  - `WithTimeout(time.Duration)` (padrão `10s`; `<= 0` desabilita).

### Checks Embutidos

- `NewEnvCheck(name string, vars ...string)`: registra `"set"` ou `"missing"` sem vazar valores (`LookupEnv` injetável).
- `NewBinaryCheck(binary, hint string)`: valida presença no `PATH` (`LookPath` injetável).
- `NewDirWritableCheck(name, dir string)`: valida existência e escrita criando e removendo arquivo temporário.
- `NewHTTPCheck(name, url string)`: valida endpoint HTTP (`Method`, `ExpectedStatus`, `Hint` e `Client` configuráveis).

## Garantias de Segurança e Verificação

- **Sem vazamento de segredos**: `EnvCheck` nunca expõe o conteúdo das variáveis em `Details`.
- **Resiliência**: panics em checks individuais são convertidos em `StatusFail`.
- **Ordem determinística**: mesmo com `WithParallel(true)`, `Report.Results` preserva a ordem de registro.
- **Testes offline**: injete `LookupEnv`, `LookPath`, `t.TempDir()` e `httptest.NewServer`.

```bash
cd core/doctor && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/core/doctor/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/doctor.md

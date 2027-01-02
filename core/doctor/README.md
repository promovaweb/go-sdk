# `doctor`: Motor de Diagnóstico de Ambiente

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/doctor.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/doctor)

O pacote `doctor` fornece um motor reutilizável de diagnóstico de ambiente para CLIs, servidores e aplicações Go. Ele executa verificações em paralelo ou em sequência, aplica timeout por check, recupera panics automaticamente e gera relatórios em texto ou JSON prontos para terminal e CI.

Construído exclusivamente com a biblioteca padrão do Go (`go 1.27`), sem dependências externas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/doctor
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/doctor`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go.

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

## Exemplo Completo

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

---

## Checks Embutidos

- **`EnvCheck` (`NewEnvCheck`)**: valida se variáveis de ambiente estão definidas e não vazias, sem jamais expor seus valores no relatório. Aceita `LookupEnv` injetável para testes.
- **`BinaryCheck` (`NewBinaryCheck`)**: verifica se um executável está disponível no `PATH` e inclui uma dica (`Hint`) de instalação. Aceita `LookPath` injetável.
- **`DirWritableCheck` (`NewDirWritableCheck`)**: valida se o diretório existe e aceita escrita criando e removendo um arquivo temporário.
- **`HTTPCheck` (`NewHTTPCheck`)**: executa uma requisição HTTP para um endpoint e valida o status (2xx por padrão ou `ExpectedStatus`). Aceita `*http.Client` injetável.

---

## Referência da API

- **`Status`**: `StatusOK` (`"ok"`), `StatusWarn` (`"warn"`), `StatusFail` (`"fail"`).
- **`Result`**: `Name`, `Status`, `Message`, `Hint`, `Duration`, `Details map[string]string`.
- **`Check` / `CheckFunc` / `NamedCheck`**: interface de verificação e adaptadores para funções inline.
- **`Report`**: `Status`, `Results`, `Passed`, `Warnings`, `Failed`, `Duration`, `Timestamp`, `OK() bool`, `ExitCode() int`, `JSON() ([]byte, error)` e `Text() string`.
- **`Runner`**: `NewRunner(opts ...RunnerOption)`, `WithParallel(bool)`, `WithTimeout(time.Duration)`, `Register(checks ...Check)` e `Run(ctx context.Context) Report`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


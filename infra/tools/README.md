# `infra/tools`: Registry e Wrappers Seguros para Ferramentas de CLI

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/tools.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/tools)

O pacote `tools` fornece um catálogo (`Registry`) de binários externos, execução segura sem shell via `CommandRunner` e wrappers prontos para `whisper`, `libreoffice`, `pandoc`, `ghostscript`, `poppler` e otimizadores de imagem — usando **apenas a biblioteca padrão do Go**.

## Visão Geral e Casos de Uso

Serviços de processamento de documentos, transcrição de áudio e otimização de arquivos costumam depender de ferramentas de linha de comando instaladas no sistema operacional. Invocar `os/exec` diretamente em todo o código dificulta testes, validação de disponibilidade e controle de saída.

O `infra/tools` centraliza esse padrão:

- **Catálogo declarativo:** `DefaultRegistry()` registra especificações (`ToolSpec`) das ferramentas suportadas, permitindo checar disponibilidade com `Check` e `CheckAll`.
- **Execução padronizada:** `ExecRunner` executa comandos diretamente com captura limitada de saída (`limitedWriter`) e respeito a `context.Context`.
- **Wrappers tipados:** `WhisperTool`, `LibreOfficeTool`, `PandocTool`, `GhostscriptTool`, `PopplerTool` e `ImageOptTool`.
- **Testes determinísticos offline:** `FakeRunner` simula caminhos no `PATH`, resultados e erros para qualquer binário sem precisar instalar nada no ambiente de CI.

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
go get github.com/promovaweb/go-sdk/infra/tools
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/tools`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas Go:** nenhuma (apenas biblioteca padrão do Go).
- **Binários opcionais no sistema operacional:**

```bash
# Debian / Ubuntu
sudo apt-get update && sudo apt-get install -y libreoffice pandoc ghostscript poppler-utils

# Alpine Linux
apk add --no-cache libreoffice pandoc ghostscript poppler-utils

# macOS (Homebrew)
brew install libreoffice pandoc ghostscript poppler
```

---

## Arquitetura e Segurança

- **Zero shell:** todos os comandos são executados com `name` e `args` separados via `RunRequest`, evitando command injection.
- **Erros tipados:** quando um binário não é encontrado no `PATH`, retorna `*BinaryNotFoundError` com `Unwrap()` compatível com `errors.Is` e `errors.As`.
- **Isolamento de memória:** a saída de `stdout`/`stderr` é protegida contra consumo ilimitado por um writer com teto de bytes.
- **Substituição limpa em testes:** `FakeRunner` suporta `SetPath`, `RemovePath`, `SetResult`, `SetHandler`, `Calls` e `Reset`.

---

## Exemplos de Uso

### 1. Setup Básico: Verificar Ferramentas Disponíveis

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/tools"
)

func main() {
	reg := tools.DefaultRegistry()
	runner := tools.NewExecRunner()

	for _, status := range reg.CheckAll(context.Background(), runner) {
		fmt.Printf("%s: disponível=%v caminho=%s\n", status.Name, status.Available, status.Path)
	}
}
```

### 2. Uso Avançado: Transcrição e Conversão de PDF com `FakeRunner`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/tools"
)

func main() {
	runner := tools.NewFakeRunner()
	runner.SetPath("pdftotext", "/usr/bin/pdftotext")
	runner.SetResult("pdftotext", tools.RunResult{Stdout: []byte("Texto extraído")}, nil)

	poppler := tools.NewPopplerTool(runner)
	text, err := poppler.ExtractText(context.Background(), "contrato.pdf")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Texto: %s (chamadas=%d)\n", text, len(runner.Calls()))
}
```

### 3. Integração com `infra/tempdir` para Conversão de Documentos

```go
package main

import (
	"context"

	"github.com/promovaweb/go-sdk/infra/tempdir"
	"github.com/promovaweb/go-sdk/infra/tools"
)

func converterDocxParaPDF(ctx context.Context, inputPath string) error {
	mgr, err := tempdir.NewManager()
	if err != nil {
		return err
	}
	scope, err := mgr.NewScope(ctx, tempdir.WithLabel("office-convert"))
	if err != nil {
		return err
	}
	defer scope.Close()

	outDir, err := scope.Path("out")
	if err != nil {
		return err
	}

	office := tools.NewLibreOfficeTool(tools.NewExecRunner())
	_, err = office.ConvertTo(ctx, inputPath, "pdf", outDir)
	return err
}
```

---

## Referência Completa da API

### Registry e Erros

- `BinaryNotFoundError` (`Error() string`, `Unwrap() error`)
- `ToolSpec`, `CheckStatus`, `Registry`
- `NewRegistry() *Registry`, `DefaultRegistry() *Registry`
- `Register(spec ToolSpec) error`, `Get(name string) (ToolSpec, error)`, `List() []ToolSpec`
- `Check(ctx context.Context, runner CommandRunner, name string) (CheckStatus, error)`
- `CheckAll(ctx context.Context, runner CommandRunner) []CheckStatus`

### Runner

- `RunRequest`, `RunResult`, `CommandRunner` (interface)
- `ExecRunner` (`NewExecRunner`, `LookPath`, `Run`)
- `FakeRunner` (`NewFakeRunner`, `SetPath`, `RemovePath`, `SetResult`, `SetHandler`, `LookPath`, `Run`, `Calls`, `Reset`)

### Wrappers

- `WhisperTool` (`NewWhisperTool`, `Transcribe`)
- `LibreOfficeTool` (`NewLibreOfficeTool`, `ConvertTo`)
- `PandocTool` (`NewPandocTool`, `Convert`)
- `GhostscriptTool` (`NewGhostscriptTool`, `CompressPDF`, `MergePDFs`)
- `PopplerTool` (`NewPopplerTool`, `ExtractText`, `Info`)
- `ImageOptTool` (`NewImageOptTool`)

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/tools && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

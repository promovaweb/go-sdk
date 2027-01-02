# `infra/tools`: Camada Unificada para Ferramentas CLI de Servidor Linux

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/tools.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/tools)

O módulo `infra/tools` oferece uma camada unificada, segura e 100% testável offline para executar ferramentas CLI de servidor Linux (`whisper`, `soffice`, `pandoc`, `gs`, `pdftotext`, `pdfinfo`, `cwebp` e `avifenc`).

Todos os comandos são executados diretamente via `os/exec` sem invocar shell intermediário (`sh -c`), com suporte a `Timeout`, `IdleTimeout`, `MaxOutputBytes`, catálogo `Registry` e injeção de `CommandRunner` (`ExecRunner` / `FakeRunner`).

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
- **Dependências Go:** zero (biblioteca padrão pura).

### Dependências de Servidor (`apt` / `apk` / `brew`)

| Binário | Debian / Ubuntu (`apt`) | Alpine (`apk`) | macOS (`brew`) |
| --- | --- | --- | --- |
| `whisper` | `pipx install openai-whisper` | `pip install openai-whisper` | `brew install openai-whisper` |
| `soffice` | `sudo apt-get install -y libreoffice-core` | `apk add --no-cache libreoffice` | `brew install --cask libreoffice` |
| `pandoc` | `sudo apt-get install -y pandoc` | `apk add --no-cache pandoc` | `brew install pandoc` |
| `gs` | `sudo apt-get install -y ghostscript` | `apk add --no-cache ghostscript` | `brew install ghostscript` |
| `pdftotext` | `sudo apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `pdfinfo` | `sudo apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `cwebp` | `sudo apt-get install -y webp` | `apk add --no-cache libwebp-tools` | `brew install webp` |
| `avifenc` | `sudo apt-get install -y libavif-bin` | `apk add --no-cache libavif-apps` | `brew install libavif` |

---

## Arquitetura e Segurança

- **Zero shell intermediário:** argumentos são passados diretamente para `os/exec.CommandContext`.
- **Limites de execução:** `Timeout`, `IdleTimeout` e `MaxOutputBytes` evitam processos zumbis e exaustão de memória.
- **Testabilidade offline:** `FakeRunner` permite testar todos os wrappers sem instalar binários no CI.

---

## Exemplos de Uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/tools"
)

func main() {
	ctx := context.Background()
	runner := tools.NewExecRunner()

	reg := tools.DefaultRegistry()
	for _, st := range reg.CheckAll(ctx, runner) {
		fmt.Printf("%-10s disponivel=%v versao=%q\n", st.Name, st.Available, st.Version)
	}

	gs := tools.NewGhostscriptTool(runner)
	if _, err := gs.CompressPDF(ctx, "entrada.pdf", "saida.pdf", "ebook"); err != nil {
		log.Fatal(err)
	}
}
```

---

## Referência Completa da API

- **`WhisperTool`**: `Transcribe(ctx, inputPath, model, language, outputFormat)`.
- **`LibreOfficeTool`**: `ConvertTo(ctx, inputPath, targetFormat, outDir)`.
- **`PandocTool`**: `Convert(ctx, inputPath, fromFormat, toFormat, outputPath)`.
- **`GhostscriptTool`**: `CompressPDF(ctx, inputPath, outputPath, quality)` e `MergePDFs(ctx, inputs, outputPath)`.
- **`PopplerTool`**: `ExtractText(ctx, pdfPath)` e `Info(ctx, pdfPath)`.
- **`ImageOptTool`**: `ToWebP(ctx, inputPath, outputPath, quality)` e `ToAVIF(ctx, inputPath, outputPath, quality)`.
- **Erros sentinela:** `ErrBinaryNotFound` (`*BinaryNotFoundError`), `ErrToolNotRegistered`, `ErrTimeout`, `ErrIdleTimeout`, `ErrOutputLimitExceeded`, `ErrInvalidInput`.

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

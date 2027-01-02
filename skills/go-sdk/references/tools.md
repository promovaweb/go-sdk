# `infra/tools` — Wrappers Seguros para Ferramentas CLI Linux

Camada unificada e segura (`stdlib` pura, zero dependências externas) para diagnosticar e executar ferramentas CLI de servidor Linux sem usar shell (`sh -c`), com `Registry`, `Check`/`CheckAll`, wrappers tipados e `FakeRunner` thread-safe para testes 100% offline.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tools
```

## Quando usar e integrações

- **Quando usar**: transcrever áudio localmente (`whisper`), converter documentos (`soffice`, `pandoc`), comprimir/mesclar/extrair PDFs (`gs`, `pdftotext`, `pdfinfo`) ou otimizar imagens (`cwebp`, `avifenc`) sem risco de *command injection*.
- **Integrações recomendadas**:
  - `infra/tempdir` para criar escopos temporários com limpeza automática dos arquivos intermediários.
  - `runtime/agentrun` quando precisar de streaming linha a linha de processos de longa duração.
  - `ai/media` como alternativa em nuvem para transcrição e processamento de mídia.

## Exemplo completo de uso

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

	status, err := reg.Check(ctx, runner, "pdftotext")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("pdftotext disponível=%v versão=%q\n", status.Available, status.Version)

	if status.Available {
		poppler := tools.NewPopplerTool(runner)
		res, err := poppler.ExtractText(ctx, "documento.pdf")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("texto extraído: %d bytes\n", len(res.Stdout))
	}

	office := tools.NewLibreOfficeTool(runner)
	if _, err := office.ConvertTo(ctx, "proposta.docx", "pdf", "/tmp/out"); err != nil {
		log.Printf("conversão falhou: %v", err)
	}
}
```

## Referência da API

### Registry e diagnóstico

- `DefaultRegistry() *Registry` — catálogo pré-registrado com `whisper`, `soffice`, `pandoc`, `gs`, `pdftotext`, `pdfinfo`, `cwebp` e `avifenc`.
- `NewRegistry() *Registry` — cria catálogo vazio.
- Métodos: `Register(spec ToolSpec) error`, `Get(name string) (ToolSpec, error)`, `List() []ToolSpec`.
- `Check(ctx context.Context, runner CommandRunner, name string) (CheckStatus, error)`
- `CheckAll(ctx context.Context, runner CommandRunner) []CheckStatus`
- `CheckStatus`: `Name`, `Binary`, `Path`, `Version`, `Available`, `InstallHints map[string]string`, `Error`.

### Wrappers tipados

- `NewWhisperTool(runner)`: `Transcribe(ctx, inputPath, model, language, outputFormat)` (`txt`, `srt`, `json`).
- `NewLibreOfficeTool(runner)`: `ConvertTo(ctx, inputPath, targetFormat, outDir)` (`pdf`, `docx`, `xlsx`).
- `NewPandocTool(runner)`: `Convert(...)`.
- `NewGhostscriptTool(runner)`: `CompressPDF(...)` (`screen`, `ebook`, `printer`, `prepress`), `MergePDFs(...)`.
- `NewPopplerTool(runner)`: `ExtractText(...)`, `Info(...)`.
- `NewImageOptTool(runner)`: `ToWebP(...)`, `ToAVIF(...)`.

### Runners e erros

- `CommandRunner`: interface implementada por `NewExecRunner()` (com `Timeout`, `IdleTimeout`, `MaxOutputBytes`) e `FakeRunner` (testes offline).
- Erros: `ErrInvalidInput`, `ErrToolNotRegistered`, `*BinaryNotFoundError` (inclui `Tool`, `Binary`, `InstallHints`).

## Dependências de servidor

| Binário | Debian / Ubuntu (`apt`) | Alpine (`apk`) | macOS (`brew`) |
| --- | --- | --- | --- |
| `whisper` | `pipx install openai-whisper` | `pip install --no-cache-dir openai-whisper` | `brew install openai-whisper` |
| `soffice` | `apt-get install -y libreoffice-core` | `apk add --no-cache libreoffice` | `brew install --cask libreoffice` |
| `pandoc` | `apt-get install -y pandoc` | `apk add --no-cache pandoc` | `brew install pandoc` |
| `gs` | `apt-get install -y ghostscript` | `apk add --no-cache ghostscript` | `brew install ghostscript` |
| `pdftotext` | `apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `pdfinfo` | `apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `cwebp` | `apt-get install -y webp` | `apk add --no-cache libwebp-tools` | `brew install webp` |
| `avifenc` | `apt-get install -y libavif-bin` | `apk add --no-cache libavif-apps` | `brew install libavif` |

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/tools/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/tools.md

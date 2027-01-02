# Usar `tools`

O módulo `github.com/promovaweb/go-sdk/infra/tools` fornece execução segura (sem `sh -c`), catálogo de diagnóstico e wrappers 100% testáveis offline para ferramentas CLI de servidor Linux (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tools
```

## Componentes

- **`CommandRunner`**: `ExecRunner` (com `Timeout`, `IdleTimeout`, `MaxOutputBytes`) e `FakeRunner` (thread-safe para testes offline).
- **`Registry`**: `DefaultRegistry()` com `whisper`, `soffice`, `pandoc`, `gs`, `pdftotext`, `pdfinfo`, `cwebp` e `avifenc`; `Check` e `CheckAll`.
- **Wrappers**:
  - `NewWhisperTool(runner)`: `Transcribe` (`txt`/`srt`/`json`)
  - `NewLibreOfficeTool(runner)`: `ConvertTo` (`pdf`/`docx`/`xlsx`)
  - `NewPandocTool(runner)`: `Convert`
  - `NewGhostscriptTool(runner)`: `CompressPDF` (`screen`/`ebook`/`printer`/`prepress`), `MergePDFs`
  - `NewPopplerTool(runner)`: `ExtractText`, `Info`
  - `NewImageOptTool(runner)`: `ToWebP`, `ToAVIF`

## Dependências de Servidor (`apt` / `apk` / `brew`)

| Binário | Debian / Ubuntu (`apt`) | Alpine / Docker (`apk`) | macOS (`brew`) |
| --- | --- | --- | --- |
| `whisper` | `pipx install openai-whisper` | `pip install --no-cache-dir openai-whisper` | `brew install openai-whisper` |
| `soffice` | `sudo apt-get install -y libreoffice-core` | `apk add --no-cache libreoffice` | `brew install --cask libreoffice` |
| `pandoc` | `sudo apt-get install -y pandoc` | `apk add --no-cache pandoc` | `brew install pandoc` |
| `gs` | `sudo apt-get install -y ghostscript` | `apk add --no-cache ghostscript` | `brew install ghostscript` |
| `pdftotext` | `sudo apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `pdfinfo` | `sudo apt-get install -y poppler-utils` | `apk add --no-cache poppler-utils` | `brew install poppler` |
| `cwebp` | `sudo apt-get install -y webp` | `apk add --no-cache libwebp-tools` | `brew install webp` |
| `avifenc` | `sudo apt-get install -y libavif-bin` | `apk add --no-cache libavif-apps` | `brew install libavif` |

## Verificação

```bash
cd infra/tools && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

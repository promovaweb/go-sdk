# Módulo `tools`

O módulo `github.com/promovaweb/go-sdk/infra/tools` fornece uma camada unificada, segura e 100% testável offline para ferramentas CLI de servidor Linux, construído apenas com a biblioteca padrão do Go (`go 1.27`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tools
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/tools`
- **Go:** `1.27+`
- **Dependências Go:** zero (biblioteca padrão pura).

---

## Execução Segura (`CommandRunner`)

- `ExecRunner`: executa binários diretamente via `os/exec` (sem `sh -c`), com `Timeout`, `IdleTimeout` e `MaxOutputBytes`.
- `FakeRunner`: implementação thread-safe para testes 100% offline.

## Catálogo (`Registry`)

- `DefaultRegistry()` registra `whisper`, `soffice`, `pandoc`, `gs`, `pdftotext`, `pdfinfo`, `cwebp` e `avifenc`.
- `Check` e `CheckAll` verificam disponibilidade no `PATH`, versão instalada e retornam `InstallHints` (`apt`, `apk`, `brew`).

## Wrappers

- `WhisperTool`: `Transcribe(ctx, inputPath, model, language, outputFormat)` (`txt`/`srt`/`json`)
- `LibreOfficeTool`: `ConvertTo(ctx, inputPath, targetFormat, outDir)` (`pdf`/`docx`/`xlsx`)
- `PandocTool`: `Convert(ctx, inputPath, fromFormat, toFormat, outputPath)`
- `GhostscriptTool`: `CompressPDF(ctx, inputPath, outputPath, quality)` (`screen`/`ebook`/`printer`/`prepress`) e `MergePDFs(ctx, inputs, outputPath)`
- `PopplerTool`: `ExtractText(ctx, pdfPath)` e `Info(ctx, pdfPath)`
- `ImageOptTool`: `ToWebP(ctx, inputPath, outputPath, quality)` e `ToAVIF(ctx, inputPath, outputPath, quality)`

---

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

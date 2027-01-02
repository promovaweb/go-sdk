# Usar `media`

O módulo `github.com/promovaweb/go-sdk/infra/media` fornece inspeção por *magic bytes*, edição nativa de imagens em memória e wrappers testáveis para `ffmpeg`, `ffprobe` e `magick` (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

## Camada 1 — Go Nativo (Zero Dependências no Servidor)

- `Inspect(data []byte) (FileInfo, error)`: detecta PNG, JPEG, WebP, GIF, SVG, PDF, MP3, WAV e MP4 por *magic bytes*, calcula `Size` e `SHA256` hex, e extrai `Width`/`Height` para PNG, JPEG e GIF.
- `SanitizeFilename(name string) string`: sanitiza nomes de arquivo contra path traversal e caracteres inválidos.
- Edição em memória (`image`, `image/png`, `image/jpeg`, `image/draw`): `DecodeImage`, `EncodePNG`, `EncodeJPEG`, `Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal` e `Overlay`.

## Camada 2 — Binários do Servidor (`ffmpeg`, `ffprobe`, `magick`)

- Contrato `CommandRunner`: `ExecRunner` em produção e `FakeRunner` para testes 100% offline.
- `NewVideoProcessor(runner)`: `Probe`, `Trim`, `ExtractFrame`, `Transcode`, `ExtractAudio`.
- `NewAudioProcessor(runner)`: `Probe`, `Trim`, `Convert`, `Normalize`.
- `NewImageMagickProcessor(runner)`: `Convert` (WebP, AVIF, rasterização).

Instalação no servidor:

- **Debian/Ubuntu:** `sudo apt-get update && sudo apt-get install -y ffmpeg imagemagick`
- **Alpine/Docker:** `apk add --no-cache ffmpeg imagemagick`
- **macOS:** `brew install ffmpeg imagemagick`

## Camada 3 — Diagnóstico de Dependências

- `CheckDependencies(lookPath)` verifica `ffmpeg`, `ffprobe` e `magick` e devolve `Installed`, `Path` e `InstallHints`.
- Erro sentinela `ErrBinaryNotFound` quando um binário externo não existe no `PATH`.

## Verificação

```bash
cd infra/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

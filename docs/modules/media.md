# Módulo `media`

O módulo `github.com/promovaweb/go-sdk/infra/media` oferece inspeção segura de arquivos, edição nativa de imagens em memória e processamento de vídeo, áudio e imagens avançadas via binários externos, construído apenas com a biblioteca padrão do Go (`go 1.27`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/media`
- **Go:** `1.27+`
- **Dependências Go:** zero (biblioteca padrão pura).

---

## Camada 1 — Go Nativo (Zero Dependências no Servidor)

Todas as funções abaixo rodam integralmente em Go puro, sem exigir `ffmpeg`, `ffprobe` ou `magick`:

- **Inspeção e sanitização:**
  - `Inspect(data []byte) (FileInfo, error)`: detecta o tipo real por *magic bytes* (PNG, JPEG, WebP, GIF, SVG, PDF, MP3, WAV e MP4), calcula `Size` e `SHA256` em hexadecimal, e extrai `Width` e `Height` para PNG, JPEG e GIF.
  - `SanitizeFilename(name string) string`: remove diretórios, bytes nulos e caracteres inseguros.
- **Edição de imagens em memória:**
  - `DecodeImage(r io.Reader) (image.Image, string, error)`
  - `EncodePNG(img image.Image) ([]byte, error)` e `EncodeJPEG(img image.Image, quality int) ([]byte, error)`
  - `Resize(img, w, h)`, `Fit(img, maxW, maxH)`, `Thumbnail(img, size)`, `Crop(img, rect)`
  - `Rotate90(img)`, `FlipHorizontal(img)` e `Overlay(base, watermark, pos)`

---

## Camada 2 — Processamento via Ferramentas do Servidor

Os processadores abaixo executam binários instalados no servidor através da interface injetável `CommandRunner` (`ExecRunner` em produção e `FakeRunner` para testes 100% offline):

- **`VideoProcessor`** (requer `ffmpeg` e `ffprobe`): `Probe`, `Trim`, `ExtractFrame`, `Transcode` e `ExtractAudio`.
- **`AudioProcessor`** (requer `ffmpeg` e `ffprobe`): `Probe`, `Trim`, `Convert` (ex.: `mp3`/`wav`/`ogg`/`m4a`, `SampleRate: 16000`, `Channels: 1`) e `Normalize` (`loudnorm`).
- **`ImageMagickProcessor`** (requer `magick`): `Convert` para WebP, AVIF e rasterização de PDF/SVG.

### Instalação das Dependências no Servidor

- **Debian / Ubuntu (`apt`):** `sudo apt-get update && sudo apt-get install -y ffmpeg imagemagick`
- **Alpine / Docker (`apk`):** `apk add --no-cache ffmpeg imagemagick`
- **macOS (`brew`):** `brew install ffmpeg imagemagick`

---

## Camada 3 — Verificação de Dependências e Erros Sentinela

- `CheckDependencies(lookPath func(string) (string, error)) []DependencyStatus`: verifica `ffmpeg`, `ffprobe` e `magick` no servidor, retornando `Installed`, `Path` e `InstallHints` (`DebianUbuntu`, `Alpine`, `MacOS`).
- Erros sentinela: `ErrEmptyData`, `ErrUnsupportedFormat`, `ErrInvalidDimensions`, `ErrInvalidInput`, `ErrBinaryNotFound` e `ErrCommandFailed`.

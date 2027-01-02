# `infra/media` — Mídia, Imagens e Wrappers CLI

Módulo de mídia em **Go puro (stdlib)** organizado em três camadas: inspeção de arquivos por *magic bytes*, edição nativa de imagens em memória e wrappers seguros/testáveis para `ffmpeg`, `ffprobe` e `magick`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

Import path: `github.com/promovaweb/go-sdk/infra/media` (zero dependências externas em Go).

Dependências opcionais no servidor (apenas para Camada 2):

- **Debian/Ubuntu**: `sudo apt-get update && sudo apt-get install -y ffmpeg imagemagick`
- **Alpine/Docker**: `apk add --no-cache ffmpeg imagemagick`
- **macOS**: `brew install ffmpeg imagemagick`

## Quando Usar e Integrações

- **Uploads seguros**: valide o tipo real por *magic bytes* (`Inspect`) e neutralize nomes (`SanitizeFilename`).
- **Avatares e miniaturas**: use `Resize`, `Fit`, `Thumbnail`, `Crop` e `Overlay` em Go puro, sem binários externos.
- **Áudio e vídeo**: use `NewVideoProcessor`, `NewAudioProcessor` e `NewImageMagickProcessor` com diagnóstico prévio (`CheckDependencies`).
- **Integrações recomendadas**:
  - `infra/storage`: armazenar uploads validados e miniaturas geradas.
  - `infra/tempdir`: gerenciar arquivos intermediários de transcodificação.
  - `core/doctor`: reportar disponibilidade de `ffmpeg`, `ffprobe` e `magick`.

## Exemplo Completo de Uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/media"
)

func processUpload(ctx context.Context, raw []byte, filename string) ([]byte, error) {
	safeName := media.SanitizeFilename(filename)
	info, err := media.Inspect(raw)
	if err != nil {
		return nil, err
	}
	fmt.Printf("arquivo=%s tipo=%s tamanho=%d sha256=%s\n",
		safeName, info.MIMEType, info.Size, info.SHA256)

	img, err := media.DecodeImage(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	thumb := media.Thumbnail(img, 256, 256)
	return media.EncodePNG(thumb)
}

func checkServerBinaries() {
	status := media.CheckDependencies(nil)
	log.Printf("dependências de mídia: %+v", status)
}
```

## Principais Tipos, Funções e Erros

### Camada 1 — Go Nativo (Zero Binários)

- `Inspect(data []byte) (FileInfo, error)` — detecta PNG, JPEG, WebP, GIF, SVG, PDF, MP3, WAV e MP4 por *magic bytes*, calcula `Size`/`SHA256` e extrai `Width`/`Height` (PNG, JPEG, GIF).
- `SanitizeFilename(name string) string` — remove path traversal e caracteres inválidos.
- Imagem em memória: `DecodeImage`, `EncodePNG`, `EncodeJPEG`, `Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal`, `Overlay`.

### Camada 2 — Wrappers CLI (`CommandRunner`)

- Contrato `CommandRunner`: `ExecRunner` em produção e `FakeRunner` para testes 100% offline.
- `NewVideoProcessor(runner)`: `Probe`, `Trim`, `ExtractFrame`, `Transcode`, `ExtractAudio`.
- `NewAudioProcessor(runner)`: `Probe`, `Trim`, `Convert`, `Normalize`.
- `NewImageMagickProcessor(runner)`: `Convert` (WebP, AVIF, rasterização).

### Camada 3 — Diagnóstico e Erros

- `CheckDependencies(lookPath)` — verifica `ffmpeg`, `ffprobe` e `magick` e retorna `Installed`, `Path` e `InstallHints`.
- Erro sentinela: `ErrBinaryNotFound`.

## Verificação Offline

Teste processamento de vídeo/áudio com `FakeRunner` sem depender de `ffmpeg` ou `magick` instalados.

```bash
cd infra/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/media/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/media.md

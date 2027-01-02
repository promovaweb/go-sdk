# `infra/media`

Módulo de mídia do **Promovaweb Go SDK** em **Go puro (stdlib)**. Combina validação de arquivos por *magic bytes*, edição nativa de imagens (`Resize`, `Fit`, `Thumbnail`, `Crop`, `Overlay`) e wrappers seguros para CLI de vídeo/áudio/imagem (`ffmpeg`, `ffprobe`, `magick`) com `CheckDependencies()`.

## Visão Geral e Casos de Uso

Use `infra/media` quando precisar de:

- Validar uploads reais por *magic bytes* (não confiar apenas na extensão ou `Content-Type` HTTP).
- Redimensionar avatares, gerar miniaturas e aplicar marcas d'água sem chamar binários externos.
- Inspecionar e transcodificar áudio/vídeo via `ffmpeg` / `ffprobe` / `magick` com verificação prévia de ambiente (`CheckDependencies`).

## Instalação e Dependências de Servidor

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

As funções de *magic bytes* e edição nativa de imagem funcionam sem nada instalado. Para wrappers de vídeo/áudio/imagem avançada, instale no servidor:

- **Debian / Ubuntu**: `apt-get install -y ffmpeg imagemagick`
- **Alpine Linux**: `apk add ffmpeg imagemagick`
- **macOS (Homebrew)**: `brew install ffmpeg imagemagick`

## Exemplos Completos de Código em Go

### 1. Verificando dependências de servidor no startup

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/media"
)

func checkMediaEnv(ctx context.Context) {
	status := media.CheckDependencies(ctx)
	log.Printf("status de dependências de mídia: %+v", status)
}
```

### 2. Redimensionando imagem em Go puro

```go
package main

import (
	"image"

	"github.com/promovaweb/go-sdk/infra/media"
)

func makeAvatar(src image.Image) image.Image {
	return media.Thumbnail(src, 256, 256)
}
```

## Referência Completa da API

- Validação por *magic bytes* para formatos de imagem, áudio, vídeo e documentos comuns.
- Edição nativa de imagem: `Resize`, `Fit`, `Thumbnail`, `Crop`, `Overlay`.
- Wrappers CLI seguros (sem shell injection): `ffmpeg`, `ffprobe`, `magick`.
- Diagnóstico de ambiente: `CheckDependencies(ctx)`.

## Testes Offline

```bash
go test -race ./infra/media/...
```

## Links Relacionados

- Armazenamento de arquivos: [`storage.md`](storage.md)
- Diretórios temporários: [`tempdir.md`](tempdir.md)
- Ferramentas CLI de servidor: [`tools.md`](tools.md)
- Código-fonte: [`infra/media`](../../infra/media/README.md)

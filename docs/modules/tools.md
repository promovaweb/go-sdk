# `infra/tools`

Camada unificada e segura para execução de ferramentas CLI de servidor Linux (`Whisper`, `LibreOffice`, `Pandoc`, `Ghostscript`, `Poppler`, `WebP`/`AVIF`) no **Promovaweb Go SDK**. Escrito em Go puro com `Registry`, `CheckAll` e `FakeRunner` para testes 100% offline.

## Visão Geral e Casos de Uso

Use `infra/tools` quando precisar de:

- Transcrever áudio localmente (`Whisper`), converter documentos (`LibreOffice`, `Pandoc`), comprimir/extrair PDFs (`Ghostscript`, `Poppler`) ou otimizar imagens (`WebP`/`AVIF`).
- Executar binários externos sem risco de *command injection* (argumentos passados via slice, nunca shell string).
- Diagnosticar no startup quais ferramentas estão disponíveis na máquina (`CheckAll`).

## Instalação e Dependências de Servidor

```bash
go get github.com/promovaweb/go-sdk/infra/tools
```

Exemplos de instalação no servidor:

- **Debian / Ubuntu**: `apt-get install -y libreoffice pandoc ghostscript poppler-utils webp libavif-bin`
- **Alpine Linux**: `apk add libreoffice pandoc ghostscript poppler-utils libwebp-tools libavif-apps`
- **macOS (Homebrew)**: `brew install pandoc ghostscript poppler webp libavif`

## Exemplos Completos de Código em Go

### 1. Verificando ferramentas instaladas com `Registry` e `CheckAll`

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/tools"
)

func checkServerTools(ctx context.Context) {
	reg := tools.DefaultRegistry()
	report := reg.CheckAll(ctx)
	for _, item := range report {
		log.Printf("tool=%s available=%v", item.Name, item.Available)
	}
}
```

## Referência Completa da API

- `Registry` / `DefaultRegistry()`: catálogo de ferramentas CLI suportadas.
- `CheckAll(ctx context.Context)`: verifica disponibilidade e versão de cada binário.
- `Runner` / `FakeRunner`: abstração de execução que permite testar pipelines completos sem os binários instalados.

## Testes Offline

```bash
go test -race ./infra/tools/...
```

## Links Relacionados

- Mídia: [`media.md`](media.md)
- Diretórios temporários: [`tempdir.md`](tempdir.md)
- Código-fonte: [`infra/tools`](../../infra/tools/README.md)

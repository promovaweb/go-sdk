# `infra/tempdir`

Gerenciador automático de diretórios temporários em disco para o **Promovaweb Go SDK** (stdlib pura). Implementa limpeza em **4 camadas** (`Close`/`WithScope`, cancelamento de contexto, `runtime.AddCleanup` no GC e `Sweep`/Reaper pós-crash) e limite de espaço em disco.

## Visão Geral e Casos de Uso

Use `infra/tempdir` quando sua aplicação processa uploads, PDFs, vídeos ou exports em disco e precisa garantir que:

- Nenhum arquivo temporário fique órfão após erros, *panics* ou reinicializações abruptas.
- O consumo total de disco temporário fique dentro de um limite configurável.
- Cada job/requisição receba um escopo isolado via `WithScope`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tempdir
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. Escopo temporário com limpeza automática (`WithScope`)

```go
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func processExport(ctx context.Context) error {
	mgr, err := tempdir.New(tempdir.Config{BaseDir: os.TempDir()})
	if err != nil {
		return err
	}

	return mgr.WithScope(ctx, "export", func(dir string) error {
		out := filepath.Join(dir, "data.csv")
		if err := os.WriteFile(out, []byte("id,name\n1,Ana\n"), 0o600); err != nil {
			return err
		}
		log.Printf("processando arquivo temporário em %s", out)
		return nil
	})
}
```

## Referência Completa da API

- `New(cfg Config) (*Manager, error)`: cria o gerenciador com diretório base, TTL e limite de espaço.
- `(m *Manager) WithScope(ctx context.Context, prefix string, fn func(dir string) error) error`: cria, entrega e remove o diretório ao final da função.
- `(m *Manager) Sweep(ctx context.Context) error`: varre e remove diretórios antigos órfãos (reaper pós-crash).

## Testes Offline

```bash
go test -race ./infra/tempdir/...
```

## Links Relacionados

- Mídia (`ffmpeg`/`magick`): [`media.md`](media.md)
- Ferramentas CLI: [`tools.md`](tools.md)
- Código-fonte: [`infra/tempdir`](../../infra/tempdir/README.md)

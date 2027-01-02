# `infra/workflow/store/cloudflare`

Driver Cloudflare para persistência de estado (`workflow.StateStore`) do `infra/workflow`. Permite registrar checkpoints de execução e status de compensação Saga diretamente na infraestrutura Cloudflare em Go puro.

## Visão Geral e Casos de Uso

Use `infra/workflow/store/cloudflare` quando você precisa de:

- Persistir o progresso de workflows distribuídos sem adicionar banco externo.
- Retomar ou auditar execuções de Saga entre reinicializações de containers.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare
```

Nenhuma dependência nativa de sistema é necessária.

## Exemplos Completos de Código em Go

### 1. Conectando o driver ao motor `infra/workflow`

```go
package main

import (
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/workflow"
	cfwf "github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare"
)

func newWorkflowEngine() *workflow.Engine {
	store, err := cfwf.New(cfwf.Config{
		AccountID:   os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		NamespaceID: os.Getenv("CLOUDFLARE_KV_NAMESPACE_ID"),
		APIToken:    os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return workflow.New(store)
}
```

## Referência Completa da API

- `Config`: `AccountID`, `NamespaceID` (ou ID do recurso), `APIToken` e opções HTTP.
- `New(cfg Config, opts ...Option) (*Store, error)`: implementa `workflow.StateStore`.

## Testes Offline

```bash
go test -race ./infra/workflow/store/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/workflow`: [`workflow.md`](workflow.md)
- Driver Cloudflare KV: [`cache-cloudflare.md`](cache-cloudflare.md)

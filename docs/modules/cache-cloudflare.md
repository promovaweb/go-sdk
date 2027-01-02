# `infra/cache/store/cloudflare`

Driver Cloudflare Workers KV para `infra/cache`. Permite usar Workers KV como `cache.Store` distribuído via API REST em Go puro, mantendo compatibilidade total com `NamespacedStore` e `Remember[T]`.

## Visão Geral e Casos de Uso

Use `infra/cache/store/cloudflare` quando você precisa de:

- Cache de leitura rápida compartilhado entre múltiplas instâncias e regiões.
- Trocar `MemoryStore` por Workers KV sem alterar a camada de domínio.
- Integrar com `cache.Remember[T]` para memoização JSON com TTL.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/cache/store/cloudflare
```

Nenhuma dependência de sistema é necessária.

## Exemplos Completos de Código em Go

### 1. Inicializando o store Workers KV

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	cfcache "github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
)

func main() {
	ctx := context.Background()
	store, err := cfcache.New(cfcache.Config{
		AccountID:   os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		NamespaceID: os.Getenv("CLOUDFLARE_KV_NAMESPACE_ID"),
		APIToken:    os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := store.Set(ctx, "cfg:maintenance", []byte("false"), 15*time.Minute); err != nil {
		log.Fatal(err)
	}
	val, err := store.Get(ctx, "cfg:maintenance")
	if err != nil && err != cache.ErrNotFound {
		log.Fatal(err)
	}
	log.Printf("maintenance=%s", string(val))
}
```

### 2. Combinando com `NamespacedStore` e `Remember[T]`

```go
package main

import (
	"context"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	cfcache "github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
)

func getPlan(ctx context.Context, kv *cfcache.Store, tenantID string) (string, error) {
	ns := cache.NewNamespaced(kv, "plan:"+tenantID)
	return cache.Remember(ctx, ns, "current", 30*time.Minute, func(ctx context.Context) (string, error) {
		return "pro", nil
	})
}
```

## Referência Completa da API

- `Config`: `AccountID`, `NamespaceID`, `APIToken` e configurações HTTP opcionais.
- `Store`: implementa `cache.Store` (`Get`, `Set`, `Delete`, `Exists`).
- `New(cfg Config, opts ...Option) (*Store, error)`
- `WithHTTPClient(client *http.Client) Option`: injeta `*http.Client` customizado para testes offline.

## Testes Offline

Os testes usam `httptest.Server` para simular a API REST do Workers KV e validar TTL, `ErrNotFound`, redaction de credenciais e concorrência:

```bash
go test -race ./infra/cache/store/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/cache`: [`cache.md`](cache.md)
- Driver D1: [`db-cloudflare.md`](db-cloudflare.md)

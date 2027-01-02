# `cache`

Módulo `github.com/promovaweb/go-sdk/infra/cache` (Go 1.27, biblioteca padrão pura) que fornece a interface `Store`, `MemoryStore` thread-safe com TTL e eviction LRU, `NamespacedStore` para isolamento de chaves e helpers genéricos JSON (`GetJSON`, `SetJSON`, `Remember`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

Driver distribuído opcional (submódulo):

- `github.com/promovaweb/go-sdk/infra/cache/store/cloudflare` — Cloudflare Workers KV.

## Quando usar e integrações

Use `infra/cache` para cachear respostas HTTP, consultas SQL, flags de configuração ou tokens com expiração (TTL) e troca transparente entre memória e borda.

- **`core/tenant`**: crie um `NewNamespace(store, "tenant-"+tenantID)` para isolar chaves por cliente.
- **`core/brand`**: cacheie o resultado de `ExportCSS()`/`ExportJSON()` por tenant.
- **`runtime/router`**: combine com handlers de leitura usando `Remember[T]` para reduzir latência.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

type UserProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()
	base := cache.NewMemoryStore(
		cache.WithMaxEntries(1000),
		cache.WithDefaultTTL(5*time.Minute),
	)

	// Namespace válido: sem espaços e sem ':'
	tenantCache, err := cache.NewNamespace(base, "acme")
	if err != nil {
		log.Fatal(err)
	}

	profile, err := cache.Remember(ctx, tenantCache, "user-42", 2*time.Minute, func(ctx context.Context) (UserProfile, error) {
		return UserProfile{ID: "42", Name: "Ana"}, nil
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("perfil em cache: %+v\n", profile)
	fmt.Printf("stats: %+v\n", base.Stats())
}
```

## API principal

### Erros sentinela

- `ErrNotFound` — chave inexistente ou expirada.
- `ErrInvalidKey` — chave inválida.
- `ErrInvalidNamespace` — namespace vazio, com espaços ou contendo `:`.

### Interface `Store` e tipos

- `Store`:
  - `Get(ctx context.Context, key string) ([]byte, error)`
  - `Set(ctx context.Context, key string, value []byte, ttl time.Duration) error`
  - `Delete(ctx context.Context, key string) error`
  - `Has(ctx context.Context, key string) (bool, error)`
  - `Clear(ctx context.Context) error`
- `Stats`: `{Hits, Misses, Evictions, Entries}`.

### `MemoryStore` e opções `With*`

- `NewMemoryStore(opts ...MemoryOption) *MemoryStore` — thread-safe (`sync.RWMutex`) com cópia defensiva de `[]byte` em `Get` e `Set`.
- `WithMaxEntries(max int) MemoryOption` — eviction LRU determinística.
- `WithClock(clock func() time.Time) MemoryOption` — permite testar expiração sem `time.Sleep`.
- `WithDefaultTTL(ttl time.Duration) MemoryOption`
- `(s *MemoryStore) Sweep() int` — remove manualmente entradas expiradas.
- `(s *MemoryStore) Stats() Stats` — métricas acumuladas.

### `NamespacedStore` e helpers genéricos JSON

- `NewNamespace(store Store, namespace string) (*NamespacedStore, error)` — prefixa chaves com `<namespace>:`.
- `GetJSON[T any](ctx context.Context, store Store, key string) (T, error)`
- `SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error`
- `Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error)` — cache-aside; não grava em cache se `loader` retornar erro.

## Persistência e verificação

Cache em memória (sem migrations SQL nem `SQLStore`); use `store/cloudflare` para Workers KV.

```bash
cd infra/cache && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/cache/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/cache.md

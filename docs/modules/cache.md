# `infra/cache`

Módulo de cache em Go puro do **Promovaweb Go SDK**. Define a interface `Store`, entrega `MemoryStore` thread-safe com TTL e política LRU, isolamento de chaves com `NamespacedStore` e helper genérico `Remember[T]` com serialização JSON.

## Visão Geral e Casos de Uso

Use `infra/cache` quando sua aplicação precisa de:

- Cache de respostas HTTP, queries SQL ou tokens com expiração (TTL).
- Isolamento de chaves por módulo ou tenant via `NamespacedStore`.
- *Cache-aside* tipado em uma linha usando `Remember[T]`.
- Troca transparente entre memória local (`MemoryStore`) e borda distribuída ([`cloudflare` Workers KV](cache-cloudflare.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

Driver opcional:

```bash
go get github.com/promovaweb/go-sdk/infra/cache/store/cloudflare
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. `MemoryStore` com `Remember[T]`

```go
package main

import (
	"context"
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
	store := cache.NewMemory(cache.WithMaxEntries(1000))

	profile, err := cache.Remember(ctx, store, "user:42", 5*time.Minute, func(ctx context.Context) (UserProfile, error) {
		return UserProfile{ID: "42", Name: "Ana"}, nil
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("perfil em cache: %+v", profile)
}
```

### 2. Isolando tenants com `NamespacedStore`

```go
package main

import (
	"context"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

func saveTenantFlag(ctx context.Context, base cache.Store, tenantID string) error {
	scoped := cache.NewNamespaced(base, "tenant:"+tenantID)
	return scoped.Set(ctx, "feature:billing", []byte("enabled"), 10*time.Minute)
}
```

## Referência Completa da API

### Interfaces e Tipos

- `Store`: contrato com `Get`, `Set`, `Delete` e `Exists`.
- `MemoryStore`: implementação em memória com TTL e remoção LRU.
- `NamespacedStore`: decorator que prefixa todas as chaves com um namespace.
- `ErrNotFound`: erro sentinela retornado quando a chave não existe ou expirou.

### Funções Principais

- `NewMemory(opts ...MemoryOption) *MemoryStore`
- `NewNamespaced(store Store, namespace string) *NamespacedStore`
- `Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error)`
- `GetJSON[T any](ctx context.Context, store Store, key string) (T, error)`
- `SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error`

## Testes Offline

```bash
go test -race ./infra/cache/...
```

## Links Relacionados

- Driver Cloudflare Workers KV: [`cache-cloudflare.md`](cache-cloudflare.md)
- Código-fonte: [`infra/cache`](../../infra/cache/README.md)

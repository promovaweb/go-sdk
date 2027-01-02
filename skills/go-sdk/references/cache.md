# Usar `cache`

O módulo `github.com/promovaweb/go-sdk/infra/cache` fornece abstração de cache (`Store`), cache em memória com TTL e eviction LRU (`MemoryStore`), isolamento por namespace (`NamespacedStore`) e helpers genéricos JSON usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

## Interface `Store` e Erros

- `Store`: `Get(ctx, key)`, `Set(ctx, key, value, ttl)`, `Delete(ctx, key)`, `Has(ctx, key)` e `Clear(ctx)`.
- Erros sentinela: `ErrNotFound`, `ErrInvalidKey`, `ErrInvalidNamespace`.

## `MemoryStore`

- `NewMemoryStore(opts ...MemoryOption)` aceita `WithMaxEntries(n)` (eviction LRU determinística), `WithClock(fn)` (testes sem `time.Sleep`) e `WithDefaultTTL(d)`.
- Seguro para uso concorrente com `sync.RWMutex` e cópia defensiva de `[]byte` em `Get` e `Set`.
- `Sweep()` remove entradas expiradas manualmente; `Stats()` retorna `Hits`, `Misses`, `Evictions` e `Entries`.

## `NamespacedStore`

- `NewNamespace(store, namespace)` prefixa todas as chaves com `<namespace>:` para isolamento por tenant ou serviço.
- Rejeita namespaces vazios, com espaços ou com `:` retornando `ErrInvalidNamespace`.

## Helpers Genéricos JSON

- `GetJSON[T](ctx, store, key)` e `SetJSON[T](ctx, store, key, value, ttl)`.
- `Remember[T](ctx, store, key, ttl, loader)` executa cache-aside: retorna o valor em cache no hit, chama `loader` no miss (`ErrNotFound`) e não grava em cache se `loader` falhar.

## Verificação

```bash
cd cache && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

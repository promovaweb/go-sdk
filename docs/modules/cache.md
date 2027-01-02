# Módulo `cache`

O módulo `github.com/promovaweb/go-sdk/infra/cache` fornece uma interface de cache agnóstica de backend (`Store`), uma implementação em memória com TTL e eviction LRU (`MemoryStore`), isolamento de chaves por namespace (`NamespacedStore`) e helpers genéricos JSON (`GetJSON`, `SetJSON`, `Remember`), tudo em biblioteca padrão pura do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/cache`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (apenas standard library).

---

## Arquitetura e Garantias

1. **Interface `Store` desacoplada:** permite trocar `MemoryStore` por um adaptador Redis, Valkey ou SQL sem alterar a camada de domínio.
2. **Concorrência segura:** `MemoryStore` usa `sync.RWMutex` e copia defensivamente os slices `[]byte` em `Get` e `Set` (`bytes.Clone`), evitando mutações externas e data races entre goroutines.
3. **Eviction LRU determinística:** quando `WithMaxEntries(n)` está configurado e o limite é atingido, `MemoryStore` remove primeiro entradas expiradas e, se ainda estiver cheio, descarta a entrada menos recentemente utilizada (incrementando `Stats.Evictions`).
4. **TTL previsível e testável:** `WithClock` permite injetar um relógio falso em testes unitários, eliminando a necessidade de `time.Sleep`. `Sweep()` permite limpeza manual de itens expirados.
5. **Isolamento multi-tenant:** `NewNamespace(store, "tenant-a")` prefixa todas as chaves com `tenant-a:`, validando o namespace contra valores vazios, espaços ou o separador `:`.

---

## Padrão Cache-Aside com `Remember[T]`

`Remember[T]` encapsula o fluxo padrão de leitura com fallback:

1. Tenta ler e desserializar a chave via `GetJSON[T]`.
2. Em caso de hit, retorna o valor imediatamente sem chamar o `loader`.
3. Em caso de miss (`ErrNotFound`), executa `loader(ctx)`.
4. Se `loader` retornar erro, o erro é propagado e nada é gravado no cache.
5. Se `loader` tiver sucesso, o valor é salvo via `SetJSON` com o `ttl` especificado e retornado ao chamador.

---

## Testes Offline

Todos os cenários de `MemoryStore`, `NamespacedStore` e `Remember[T]` são 100% offline e determinísticos:

```bash
cd cache && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

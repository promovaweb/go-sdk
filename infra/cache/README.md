# `cache`: Cache em Memória, Namespaces e Helpers Genéricos JSON

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/cache.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/cache)

O pacote `cache` fornece uma abstração minimalista de cache (`Store`) construída **exclusivamente com a biblioteca padrão do Go** (zero dependências externas), incluindo uma implementação em memória segura para concorrência (`MemoryStore`) com TTL, eviction LRU determinística, cópia defensiva de bytes, isolamento por namespace/tenant (`NamespacedStore`) e helpers genéricos JSON (`GetJSON`, `SetJSON` e `Remember`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/cache`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas standard library).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Uso Básico (`MemoryStore` + `Remember`)

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()

	store := cache.NewMemoryStore(
		cache.WithMaxEntries(1000),
		cache.WithDefaultTTL(5*time.Minute),
	)

	user, err := cache.Remember(ctx, store, "user:42", time.Minute, func(ctx context.Context) (User, error) {
		return User{ID: "42", Name: "Ana Silva"}, nil
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Usuário: %s (%s) | Stats: %+v\n", user.Name, user.ID, store.Stats())
}
```

---

## Isolamento por Tenant (`NamespacedStore`)

```go
base := cache.NewMemoryStore()

acme, err := cache.NewNamespace(base, "acme")
if err != nil {
	panic(err)
}

globex, err := cache.NewNamespace(base, "globex")
if err != nil {
	panic(err)
}

_ = acme.Set(ctx, "settings", []byte(`{"theme":"dark"}`), time.Minute)
_ = globex.Set(ctx, "settings", []byte(`{"theme":"light"}`), time.Minute)
// Chaves armazenadas internamente: "acme:settings" e "globex:settings".
```

---

## Referência da API

### Erros Sentinela

- **`ErrNotFound`**: retornado quando a chave não existe no cache ou já expirou.
- **`ErrInvalidKey`**: retornado quando a chave está vazia ou contém apenas espaços em branco.
- **`ErrInvalidNamespace`**: retornado quando o namespace está vazio, contém espaços ou o separador `:`.

### Interface `Store`

- **`Get(ctx context.Context, key string) ([]byte, error)`**: retorna o valor armazenado ou `ErrNotFound`.
- **`Set(ctx context.Context, key string, value []byte, ttl time.Duration) error`**: grava o valor com o TTL informado.
- **`Delete(ctx context.Context, key string) error`**: remove a chave do cache (no-op se inexistente).
- **`Has(ctx context.Context, key string) (bool, error)`**: indica se a chave existe e ainda não expirou.
- **`Clear(ctx context.Context) error`**: remove todas as entradas do cache.

### `MemoryStore` e Opções

- **`NewMemoryStore(opts ...MemoryOption) *MemoryStore`**: cria um cache em memória protegido por `sync.RWMutex` com cópia defensiva de `[]byte` em `Get` e `Set`.
- **`WithMaxEntries(max int)`**: define o limite máximo de entradas com eviction LRU determinística.
- **`WithClock(clock func() time.Time)`**: substitui o relógio interno para testes determinísticos sem `time.Sleep`.
- **`WithDefaultTTL(ttl time.Duration)`**: define o TTL padrão aplicado quando `Set` recebe `ttl <= 0`.
- **`(s *MemoryStore) Sweep() int`**: remove manualmente todas as entradas expiradas e retorna a quantidade removida.
- **`(s *MemoryStore) Stats() Stats`**: retorna um snapshot com `Hits`, `Misses`, `Evictions` e `Entries`.

### `NamespacedStore`

- **`NewNamespace(store Store, namespace string) (*NamespacedStore, error)`**: cria um wrapper que prefixa todas as chaves com `<namespace>:`.
- **`(n *NamespacedStore) Namespace() string`**: retorna o nome do namespace configurado.

### Helpers Genéricos JSON

- **`GetJSON[T any](ctx context.Context, store Store, key string) (T, error)`**: lê os bytes da chave e faz `json.Unmarshal` em `T`.
- **`SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error`**: serializa `value` em JSON e grava no `store`.
- **`Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error)`**: retorna o valor em cache em caso de hit; em miss (`ErrNotFound`), executa `loader`, grava o resultado com `ttl` e o retorna. Erros do `loader` não populam o cache.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.


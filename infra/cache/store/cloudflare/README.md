# `cache/store/cloudflare`: Driver Cloudflare Workers KV para `cache.Store`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/cache/store/cloudflare.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/cache/store/cloudflare)

O submódulo `cache/store/cloudflare` implementa a interface `cache.Store` sobre a **Cloudflare Workers KV REST API** utilizando **exclusivamente a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/cache` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/cache/store/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/infra/cache` e biblioteca padrão do Go.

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

## Uso Básico (`cloudflare.Store` + `cache.Remember[T]`)

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   os.Getenv("CF_ACCOUNT_ID"),
			NamespaceID: os.Getenv("CF_KV_NAMESPACE_ID"),
			APIToken:    os.Getenv("CF_API_TOKEN"),
		},
		cloudflare.WithKeyPrefix("app:"),
	)
	if err != nil {
		panic(err)
	}

	user, err := cache.Remember(ctx, store, "user:42", 5*time.Minute, func(ctx context.Context) (User, error) {
		return User{ID: "42", Name: "Ana Silva"}, nil
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Usuário: %s (%s)\n", user.Name, user.ID)
}
```

---

## Referência da API

### Configuração e Opções

- **`Config`**: estrutura de conexão com os campos `AccountID`, `NamespaceID`, `APIToken` (redigido automaticamente em erros), `BaseURL` (padrão `https://api.cloudflare.com/client/v4`), `KeyPrefix` (opcional) e `HTTPClient` (`*http.Client` opcional).
- **`New(cfg Config, opts ...Option) (*Store, error)`**: valida as credenciais obrigatórias e retorna um `*Store` pronto para uso concorrente.
- **`WithHTTPClient(client *http.Client)`**: injeta um `*http.Client` customizado.
- **`WithBaseURL(baseURL string)`**: sobrescreve a URL base da API (útil para proxies ou testes locais com `httptest`).
- **`WithKeyPrefix(prefix string)`**: define um prefixo aplicado automaticamente a todas as chaves e ao escopo de `Clear`.

### Operações de `cache.Store`

- **`Get(ctx, key)`**: lê a chave via `GET .../values/{key}`; retorna `cache.ErrNotFound` em HTTP `404` e `cache.ErrInvalidKey` para chaves vazias.
- **`Set(ctx, key, value, ttl)`**: grava via `PUT .../values/{key}`; quando `ttl > 0`, envia `?expiration_ttl=<segundos>` arredondado para cima com mínimo de `60` segundos (limite da Cloudflare Workers KV).
- **`Delete(ctx, key)`**: remove a chave via `DELETE .../values/{key}`; HTTP `404` é tratado de forma idempotente (`nil`).
- **`Has(ctx, key)`**: verifica a existência da chave via `Get`, retornando `false, nil` quando ausente.
- **`Clear(ctx)`**: lista as chaves paginadas via `GET .../keys` (respeitando `KeyPrefix` quando definido) e remove em lote via `POST .../bulk/delete`.

### Erros

- **`ErrMissingAccountID`**, **`ErrMissingNamespaceID`**, **`ErrMissingAPIToken`**: retornados por `New` quando campos obrigatórios estão vazios.
- **`*APIError`**: encapsula falhas HTTP e envelopes de erro da Cloudflare (`StatusCode`, `Method`, `Endpoint`, `Message`, `Codes`) com redação automática de qualquer ocorrência de `APIToken` para `[REDACTED]`.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.


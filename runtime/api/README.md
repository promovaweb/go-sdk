# `api` — Cliente HTTP REST em Go Puro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/api.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/api)

O pacote `api` fornece um cliente HTTP REST reutilizável, escrito **exclusivamente com a biblioteca padrão do Go** (zero dependências externas), projetado para integrações confiáveis com APIs externas e serviços internos.

Ele centraliza práticas essenciais de produção em uma superfície pequena e idiomática:

- **Mascaramento de segredos (`Secret`)**: impede vazamento acidental de tokens em logs, formatação `fmt`, texto ou JSON, além de redigir credenciais automaticamente em mensagens de erro retornadas pelo cliente.
- **Proteção contra duplicidade em escritas**: retentativas automáticas com backoff exponencial e respeito ao cabeçalho `Retry-After` (429/503) ocorrem **somente** em `GET` e `HEAD`. Operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) nunca repetem automaticamente e nunca seguem redirecionamentos HTTP.
- **Erros tipados (`APIError`)**: encapsula status, código, mensagem, `RequestID`, `RetryAfter` e corpo bruto redigido, com suporte a `errors.Is` para sentinelas (`ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrRateLimited` e `ErrServer`).
- **Paginação genérica (`Page[T]`)**: estrutura reutilizável para respostas paginadas baseadas em cursor.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/api
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/api`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Exemplo Prático Completo

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/runtime/api"
)

type Customer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	client, err := api.NewClient(
		"https://api.example.com/v1",
		api.WithBearerToken(api.Secret("sk_live_example_token")),
		api.WithUserAgent("meu-servico/1.0"),
		api.WithHeader("X-Tenant-ID", "acme"),
		api.WithTimeout(15*time.Second),
		api.WithMaxRetries(3),
		api.WithRetryBaseDelay(200*time.Millisecond),
		api.WithMaxResponseBytes(4<<20),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Leitura paginada (GET suporta retry automático em 429 e 5xx).
	var page api.Page[Customer]
	if err := client.Get(ctx, "/customers?limit=20", &page); err != nil {
		if errors.Is(err, api.ErrUnauthorized) {
			log.Fatal("credenciais inválidas")
		}
		var apiErr *api.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("falha HTTP %d (request_id=%s): %s", apiErr.StatusCode, apiErr.RequestID, apiErr.Message)
		}
		log.Fatal(err)
	}
	fmt.Printf("Total: %d | Itens: %d | HasMore: %v\n", page.Total, len(page.Items), page.HasMore)

	// Escrita (POST nunca repete automaticamente e nunca segue redirects).
	var created Customer
	err = client.Post(ctx, "/customers", Customer{
		Name:  "Ana Silva",
		Email: "ana@acme.com",
	}, &created)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Criado: %s (%s)\n", created.ID, created.Name)
}
```

---

## Referência da API

### Tipos Exportados

- **`Secret`** (`type Secret string`)
  - Armazena valores sensíveis como tokens Bearer e chaves de API.
  - `Value() string`: retorna o valor original em texto claro.
  - `String() string`: retorna sempre `"[REDACTED]"`.
  - `GoString() string`: retorna sempre `"[REDACTED]"`.
  - `MarshalText() ([]byte, error)`: serializa sempre como `"[REDACTED]"`.
  - `MarshalJSON() ([]byte, error)`: serializa sempre como `"[REDACTED]"`.
- **`Client`**
  - Cliente HTTP REST seguro para uso concorrente após criado por `NewClient`.
- **`Option`** (`type Option func(*Client)`)
  - Função de configuração opcional passada a `NewClient`.
- **`APIError`**
  - `StatusCode int`: código de status HTTP retornado pelo servidor.
  - `Code string`: código de erro extraído do payload JSON, quando presente.
  - `Message string`: mensagem de erro extraída do payload JSON, com segredos redigidos.
  - `RequestID string`: valor dos cabeçalhos `X-Request-Id`, `Request-Id` ou `X-Correlation-Id`.
  - `RetryAfter time.Duration`: intervalo extraído do cabeçalho `Retry-After` (segundos ou data HTTP).
  - `Body string`: corpo bruto da resposta de erro, limitado por `maxResponseBytes` e com segredos redigidos.
  - `Error() string`: formata status, código, mensagem e `request_id`.
  - `Is(target error) bool`: permite correspondência com os erros sentinela via `errors.Is`.
- **`Page[T any]`**
  - `Items []T`: lista de itens da página atual (`json:"items"`).
  - `NextCursor string`: cursor da próxima página (`json:"next_cursor,omitempty"`).
  - `Total int`: total estimado ou exato de registros (`json:"total,omitempty"`).
  - `HasMore bool`: indica se existem mais páginas (`json:"has_more"`).

### Sentinelas de Erro

- **`ErrUnauthorized`**: corresponde a HTTP `401 Unauthorized`.
- **`ErrForbidden`**: corresponde a HTTP `403 Forbidden`.
- **`ErrNotFound`**: corresponde a HTTP `404 Not Found`.
- **`ErrRateLimited`**: corresponde a HTTP `429 Too Many Requests`.
- **`ErrServer`**: corresponde a qualquer resposta HTTP `5xx` (`500` a `599`).

### Construtor e Opções

- **`NewClient(baseURL string, opts ...Option) (*Client, error)`**
  - Valida `baseURL` (exige esquema `http` ou `https` e host não vazio) e aplica as opções informadas.
- **`WithHTTPClient(hc *http.Client) Option`**
  - Define um `*http.Client` customizado. O cliente passado é copiado superficialmente para não ser mutado.
- **`WithUserAgent(userAgent string) Option`**
  - Define o cabeçalho `User-Agent` padrão (padrão: `"promovaweb-go-sdk-api/1.0"`).
- **`WithBearerToken(token Secret) Option`**
  - Configura `Authorization: Bearer <token>` e ativa a redação automática do segredo nos erros retornados.
- **`WithHeader(key, value string) Option`**
  - Adiciona um cabeçalho HTTP padrão enviado em todas as requisições.
- **`WithMaxRetries(n int) Option`**
  - Define o número máximo de retentativas para `GET` e `HEAD` (padrão: `3`; exige `n >= 0`).
- **`WithRetryBaseDelay(d time.Duration) Option`**
  - Define o atraso inicial do backoff exponencial entre retentativas (padrão: `200ms`; exige `d >= 0`).
- **`WithTimeout(d time.Duration) Option`**
  - Define o timeout do cliente HTTP subjacente (padrão: `30s`; exige `d >= 0`).
- **`WithMaxResponseBytes(n int64) Option`**
  - Define o limite máximo de leitura do corpo da resposta (padrão: `10 MiB`; exige `n > 0`).

### Métodos do `Client`

- **`Do(ctx context.Context, method, path string, body, out any) error`**
  - Executa uma requisição HTTP relativa a `baseURL`, serializando `body` como JSON (quando não nulo) e decodificando a resposta JSON em `out` (quando não nulo e status diferente de `204`).
- **`Get(ctx context.Context, path string, out any) error`**
  - Atalho para `Do` com `http.MethodGet`.
- **`Post(ctx context.Context, path string, body, out any) error`**
  - Atalho para `Do` com `http.MethodPost`.
- **`Put(ctx context.Context, path string, body, out any) error`**
  - Atalho para `Do` com `http.MethodPut`.
- **`Patch(ctx context.Context, path string, body, out any) error`**
  - Atalho para `Do` com `http.MethodPatch`.
- **`Delete(ctx context.Context, path string, out any) error`**
  - Atalho para `Do` com `http.MethodDelete`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


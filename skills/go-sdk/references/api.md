# `runtime/api` — Cliente HTTP REST

Cliente HTTP REST reutilizável em **Go puro (stdlib)**. Oferece autenticação com `Secret` redigido automaticamente em logs e erros, retentativas seguras apenas para `GET`/`HEAD`, proteção contra duplicidade em mutações, erros tipados e paginação genérica por cursor.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/api
```

Import path: `github.com/promovaweb/go-sdk/runtime/api` (zero dependências externas).

## Quando Usar e Integrações

- **Conectores e integrações REST**: evitar reescrever transporte HTTP, backoff exponencial, `Retry-After` e tratamento de erros.
- **Operações financeiras e mutações**: `POST`, `PUT`, `PATCH` e `DELETE` nunca repetem automaticamente e bloqueiam redirecionamentos (`http.ErrUseLastResponse`).
- **Integrações recomendadas**:
  - `core/config`: carregar `baseURL` e `Secret` do token via `config.String`.
  - `runtime/mcp`: base para ferramentas MCP que consomem APIs externas.

## Exemplo Completo de Uso

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/runtime/api"
)

type Invoice struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func listAllInvoices(ctx context.Context, baseURL string, token api.Secret) ([]Invoice, error) {
	client, err := api.NewClient(
		baseURL,
		api.WithBearerToken(token),
		api.WithUserAgent("billing-sync/1.0"),
		api.WithTimeout(15*time.Second),
		api.WithMaxRetries(3),
		api.WithRetryBaseDelay(100*time.Millisecond),
		api.WithMaxResponseBytes(10<<20),
	)
	if err != nil {
		return nil, err
	}

	var all []Invoice
	cursor := ""
	for {
		path := "/invoices?limit=50"
		if cursor != "" {
			path += "&cursor=" + cursor
		}

		var page api.Page[Invoice]
		if err := client.Get(ctx, path, &page); err != nil {
			if errors.Is(err, api.ErrRateLimited) {
				return nil, fmt.Errorf("limite atingido: %w", err)
			}
			return nil, err
		}
		all = append(all, page.Items...)
		if !page.HasMore || page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return all, nil
}
```

## Principais Tipos, Opções e Erros

### Tipos e Métodos

- `Secret`: string mascarada (`String()`, `GoString()`, `MarshalText()` e `MarshalJSON()` retornam `"[REDACTED]"`). Use `Value()` apenas no envio.
- `Client`: métodos `Do`, `Get`, `Post`, `Put`, `Patch` e `Delete`. Aceita apenas caminhos relativos em `path`.
- `Page[T any]`: `Items []T`, `NextCursor string`, `Total int`, `HasMore bool`.
- `APIError`: `StatusCode`, `Code`, `Message`, `RequestID`, `RetryAfter`, `Body` (já redigido), `Error()` e `Is(target error) bool`.

### Opções de `NewClient(baseURL, opts...)`

- `WithHTTPClient(hc *http.Client)` — cópia superficial do cliente sem mutar o original.
- `WithUserAgent(userAgent string)` — sobrescreve o `User-Agent` padrão.
- `WithBearerToken(token Secret)` — envia `Authorization: Bearer <token>` com redação em erros.
- `WithHeader(key, value string)` — cabeçalho padrão em todas as requisições.
- `WithMaxRetries(n int)` — retentativas para `GET`/`HEAD` (padrão `3`).
- `WithRetryBaseDelay(d time.Duration)` — base do backoff exponencial (padrão `200ms`, teto `30s`).
- `WithTimeout(d time.Duration)` — timeout HTTP (padrão `30s`).
- `WithMaxResponseBytes(n int64)` — limite de leitura do corpo (padrão `10 MiB`).

### Erros Sentinela

- `ErrUnauthorized` (`401`), `ErrForbidden` (`403`), `ErrNotFound` (`404`), `ErrRateLimited` (`429`), `ErrServer` (`5xx`).

## Verificação Offline

Use `httptest.NewServer` em loopback para testar retries, redação e proteção de mutações sem rede.

```bash
cd runtime/api && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/api/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/api.md

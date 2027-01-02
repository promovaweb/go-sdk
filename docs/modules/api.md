# Módulo `api`

O módulo `github.com/promovaweb/go-sdk/runtime/api` disponibiliza um cliente HTTP REST reutilizável escrito exclusivamente com a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/api
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/api`
- **Versão do Go:** `1.27+`
- **Dependências externas:** nenhuma.

---

## Arquitetura e Garantias

O pacote foi desenhado para servir como base de conectores e integrações HTTP sem repetir código de transporte, retry e tratamento de erros:

1. **Segurança de credenciais (`Secret` e redação em erros):**
   - O tipo `Secret` retorna `"[REDACTED]"` em `String()`, `GoString()`, `MarshalText()` e `MarshalJSON()`.
   - O valor original só é exposto explicitamente por `Secret.Value()`.
   - O `Client` redige automaticamente o token Bearer configurado (e eventual cabeçalho `Authorization`) de `APIError.Message`, `APIError.Body` e mensagens de erro de transporte.
2. **Proteção contra duplicidade em mutações:**
   - Retentativas automáticas (backoff exponencial com teto de `30s` e respeito ao cabeçalho `Retry-After` em `429` e `503`) são habilitadas **somente** para `GET` e `HEAD`.
   - Métodos de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) executam exatamente uma tentativa e bloqueiam redirecionamentos via `http.ErrUseLastResponse`, evitando reenvio ou conversão silenciosa de `POST` em `GET`.
3. **Resolução segura de caminhos:**
   - O parâmetro `path` em `Do` e nos métodos auxiliares aceita apenas caminhos relativos (com suporte a query string). URLs absolutas com outro host ou esquema são rejeitadas para evitar vazamento do token Bearer.
4. **Leitura limitada de resposta:**
   - `WithMaxResponseBytes` (padrão `10 MiB`) limita o consumo de memória por resposta e falha explicitamente caso uma resposta 2xx ultrapasse o teto configurado.

---

## Uso Prático

### Cliente Configurado com Retry e Paginação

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
				return nil, fmt.Errorf("limite de requisições atingido: %w", err)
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

### Teste Offline com `httptest.NewServer`

```go
package client_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/api"
)

func TestCreateOrderDoesNotRetry(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.Header().Set("X-Request-Id", "req-01")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"unavailable","message":"tente mais tarde"}`))
	}))
	defer srv.Close()

	client, err := api.NewClient(
		srv.URL,
		api.WithMaxRetries(3),
		api.WithRetryBaseDelay(time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = client.Post(t.Context(), "/orders", map[string]string{"sku": "ABC"}, nil)
	if !errors.Is(err, api.ErrServer) {
		t.Fatalf("esperava ErrServer, obteve %v", err)
	}
	if attempts != 1 {
		t.Fatalf("esperava 1 tentativa em POST, obteve %d", attempts)
	}
}
```

---

## Referência Técnica

### Tipos

- **`Secret`**: string mascarada com `Value()`, `String()`, `GoString()`, `MarshalText()` e `MarshalJSON()`.
- **`Client`**: cliente HTTP REST concorrente com `Do`, `Get`, `Post`, `Put`, `Patch` e `Delete`.
- **`Option`**: função de configuração para `NewClient`.
- **`APIError`**: erro estruturado com `StatusCode`, `Code`, `Message`, `RequestID`, `RetryAfter`, `Body`, `Error()` e `Is(target error) bool`.
- **`Page[T any]`**: resposta paginada com `Items []T`, `NextCursor string`, `Total int` e `HasMore bool`.

### Opções de `NewClient`

- **`WithHTTPClient(hc *http.Client)`**: usa cópia superficial de um cliente HTTP customizado.
- **`WithUserAgent(userAgent string)`**: sobrescreve o `User-Agent` padrão.
- **`WithBearerToken(token Secret)`**: define `Authorization: Bearer <token>` com redação em erros.
- **`WithHeader(key, value string)`**: registra cabeçalho padrão enviado em todas as chamadas.
- **`WithMaxRetries(n int)`**: máximo de retentativas para `GET` e `HEAD` (padrão `3`).
- **`WithRetryBaseDelay(d time.Duration)`**: base do backoff exponencial (padrão `200ms`).
- **`WithTimeout(d time.Duration)`**: timeout do cliente HTTP (padrão `30s`).
- **`WithMaxResponseBytes(n int64)`**: limite de leitura do corpo da resposta (padrão `10 MiB`).

### Sentinelas de Erro

- **`ErrUnauthorized`**: HTTP `401`.
- **`ErrForbidden`**: HTTP `403`.
- **`ErrNotFound`**: HTTP `404`.
- **`ErrRateLimited`**: HTTP `429`.
- **`ErrServer`**: HTTP `500` a `599`.

---

## Validação Local

```bash
cd api
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

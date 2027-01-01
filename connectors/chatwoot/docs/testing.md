# Testar sua aplicação

O pacote `chatwoottest` fornece um servidor HTTP local em memória (`*chatwoottest.Server`) respaldado por `httptest.Server`. Ele não acessa rede externa, mantém estado em memória para `Customers` (incluindo deduplicação por `Idempotency-Key`) e fecha automaticamente em `t.Cleanup`.

## Opções de `chatwoottest.NewServer`

| Opção | Padrão | O que faz |
| --- | --- | --- |
| `WithCustomers(customers...)` | Lista vazia | Pré-popula o servidor em memória com clientes iniciais |
| `WithAPIKey(secret)` | Sem validação | Exige `Authorization: Bearer <key>` nas rotas nativas e configura `Server.Client()` com a mesma chave |
| `WithBasePath(prefix)` | `"/v1"` | Troca o prefixo de caminho das rotas nativas |
| `WithClock(now)` | `time.Now` | Controla `CreatedAt` e `UpdatedAt` nos registros em memória |
| `WithRateLimit(limit, remaining, reset)` | Sem headers | Anexa `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset` às respostas nativas |

## Exemplo completo com servidor falso

```go
package app_test

import (
	"context"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestSyncCustomer proves a customer sync through the fake server.
func TestSyncCustomer(t *testing.T) {
	srv := chatwoottest.NewServer(t,
		chatwoottest.WithAPIKey(chatwoot.NewSecret("sk_test_123")),
		chatwoottest.WithCustomers(chatwoot.Customer{
			ID:    "cus_123",
			Name:  "Ada Lovelace",
			Email: "ada@chatwoot.example",
		}),
	)
	client := srv.Client()

	customer, _, err := client.Customers.Get(context.Background(), "cus_123")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if customer.Email != "ada@chatwoot.example" {
		t.Fatalf("Email = %q, want ada@chatwoot.example", customer.Email)
	}
}
```

`srv.Client(opts...)` cria um `*chatwoot.Client` apontando para `srv.URL()`. Opções extras passadas a `srv.Client` (como `chatwoot.WithRetry(chatwoot.NoRetry())`) são aplicadas por cima.

## Simular falhas com `Server.Handle`

Use `srv.Handle(pattern, handler)` para sobrescrever uma rota específica e testar como sua aplicação reage a erros 429, 503 ou respostas inesperadas. As rotas registradas em `Handle` têm prioridade sobre o comportamento padrão.

```go
package app_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestHandleRateLimit proves rate-limit responses are handled.
func TestHandleRateLimit(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	srv.Handle("GET /v1/customers/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":"rate_limited","message":"too many requests"}`))
	}))

	client := srv.Client(chatwoot.WithRetry(chatwoot.NoRetry()))
	_, _, err := client.Customers.Get(context.Background(), "cus_123")
	if !errors.Is(err, chatwoot.ErrRateLimited) {
		t.Fatalf("err = %v, want ErrRateLimited", err)
	}
}
```

## Conferir chamadas recebidas com `Requests`

`srv.Requests()` devolve cópias imutáveis (`[]chatwoottest.RecordedRequest`) na ordem de chegada, com `Method`, `Path`, `Query`, `Header` e `Body`. Use `srv.ResetRequests()` para limpar o histórico entre etapas do mesmo teste.

```go
package app_test

import (
	"context"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestInspectRecordedRequests proves recorded requests can be inspected.
func TestInspectRecordedRequests(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	client := srv.Client()

	_, _, err := client.Customers.Create(context.Background(), chatwoot.CustomerCreate{
		Name:  "Grace Hopper",
		Email: "grace@chatwoot.example",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	reqs := srv.Requests()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	if reqs[0].Method != "POST" || reqs[0].Path != "/v1/customers" {
		t.Fatalf("unexpected request: %s %s", reqs[0].Method, reqs[0].Path)
	}
	if reqs[0].Header.Get("Idempotency-Key") == "" {
		t.Fatal("missing Idempotency-Key header")
	}
}
```

## Simular limites e vários erros

Em handlers registrados com `srv.Handle` ou `srv.HandleFunc`, use:

- `chatwoottest.WriteRateLimitHeaders(w, limit, remaining, reset)` para gravar os headers `RateLimit-*` (por exemplo, um `429` sem `Retry-After`).
- `chatwoottest.WriteErrors(w, status, items...)` para responder com um array JSON `errors` compatível com `*chatwoot.APIError.Errors` e `HasCode`.

## Testes opcionais contra o sandbox real

O arquivo `sandbox_test.go` usa a build tag `sandbox` e fica fora de `make check` e do CI padrão. Ele só executa quando `CHATWOOT_SANDBOX_API_KEY` está definida e recusa qualquer tentativa de rodar com `CHATWOOT_BASE_URL` ou `CHATWOOT_ENVIRONMENT` apontando para fora do sandbox. Sem a chave, o teste é pulado com mensagem clara.

```bash
export CHATWOOT_SANDBOX_API_KEY="sua-chave-de-sandbox"
make test-sandbox
```

## Webhooks em testes

Para assinar payloads de webhook em testes sem depender de eventos reais, use `chatwoottest.SignWebhook`. Veja o exemplo completo em [webhooks.md](webhooks.md).

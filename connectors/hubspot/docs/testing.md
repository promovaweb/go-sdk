# Testar sua aplicação

O pacote `hubspottest` fornece um servidor HTTP local em memória (`*hubspottest.Server`) respaldado por `httptest.Server`. Ele não acessa rede externa, mantém estado em memória para `Customers` (incluindo deduplicação por `Idempotency-Key`) e fecha automaticamente em `t.Cleanup`.

## Opções de `hubspottest.NewServer`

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

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestSyncCustomer proves a customer sync through the fake server.
func TestSyncCustomer(t *testing.T) {
	srv := hubspottest.NewServer(t,
		hubspottest.WithAPIKey(hubspot.NewSecret("sk_test_123")),
		hubspottest.WithCustomers(hubspot.Customer{
			ID:    "cus_123",
			Name:  "Ada Lovelace",
			Email: "ada@hubspot.example",
		}),
	)
	client := srv.Client()

	customer, _, err := client.Customers.Get(context.Background(), "cus_123")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if customer.Email != "ada@hubspot.example" {
		t.Fatalf("Email = %q, want ada@hubspot.example", customer.Email)
	}
}
```

`srv.Client(opts...)` cria um `*hubspot.Client` apontando para `srv.URL()`. Opções extras passadas a `srv.Client` (como `hubspot.WithRetry(hubspot.NoRetry())`) são aplicadas por cima.

## Simular falhas com `Server.Handle`

Use `srv.Handle(pattern, handler)` para sobrescrever uma rota específica e testar como sua aplicação reage a erros 429, 503 ou respostas inesperadas. As rotas registradas em `Handle` têm prioridade sobre o comportamento padrão.

```go
package app_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestHandleRateLimit proves rate-limit responses are handled.
func TestHandleRateLimit(t *testing.T) {
	srv := hubspottest.NewServer(t)
	srv.Handle("GET /v1/customers/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":"rate_limited","message":"too many requests"}`))
	}))

	client := srv.Client(hubspot.WithRetry(hubspot.NoRetry()))
	_, _, err := client.Customers.Get(context.Background(), "cus_123")
	if !errors.Is(err, hubspot.ErrRateLimited) {
		t.Fatalf("err = %v, want ErrRateLimited", err)
	}
}
```

## Conferir chamadas recebidas com `Requests`

`srv.Requests()` devolve cópias imutáveis (`[]hubspottest.RecordedRequest`) na ordem de chegada, com `Method`, `Path`, `Query`, `Header` e `Body`. Use `srv.ResetRequests()` para limpar o histórico entre etapas do mesmo teste.

```go
package app_test

import (
	"context"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestInspectRecordedRequests proves recorded requests can be inspected.
func TestInspectRecordedRequests(t *testing.T) {
	srv := hubspottest.NewServer(t)
	client := srv.Client()

	_, _, err := client.Customers.Create(context.Background(), hubspot.CustomerCreate{
		Name:  "Grace Hopper",
		Email: "grace@hubspot.example",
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

- `hubspottest.WriteRateLimitHeaders(w, limit, remaining, reset)` para gravar os headers `RateLimit-*` (por exemplo, um `429` sem `Retry-After`).
- `hubspottest.WriteErrors(w, status, items...)` para responder com um array JSON `errors` compatível com `*hubspot.APIError.Errors` e `HasCode`.

## Cobertura total

O repositório exige **100% de cobertura de statements** em `make cover` (medido com `-coverpkg=./...`, incluindo pacotes publicados, `internal/` e `<pkg>test`). Cada teste deve validar comportamento real (sucesso, entrada inválida, erro do servidor e operação no teste de contrato), nunca chamar uma função apenas para pintar linha. Linhas impossíveis são simplificadas, removidas ou exercitadas por injeção de falha; exceções residuais entram em `coverage-allow.txt` no formato `arquivo.go:linha motivo`, sem excluir arquivos inteiros da medição.

No contrato OpenAPI (`make openapi-fields` e [contract_fields_test.go](../contract_fields_test.go)), todo objeto ou item de lista cujo schema define `properties` precisa de tipo Go próprio (struct tipada): `json.RawMessage`, `map[string]any` e `any` não contam como cobertos quando o contrato define propriedades, ficando restritos a payloads livres (`additionalProperties` sem propriedades fixas) ou uniões `oneOf` variáveis.

## Testes opcionais contra o sandbox real

O arquivo `sandbox_test.go` usa a build tag `sandbox` e fica fora de `make check` e do CI padrão. Ele só executa quando `HUBSPOT_SANDBOX_API_KEY` está definida e recusa qualquer tentativa de rodar com `HUBSPOT_BASE_URL` ou `HUBSPOT_ENVIRONMENT` apontando para fora do sandbox. Sem a chave, o teste é pulado com mensagem clara.

```bash
export HUBSPOT_SANDBOX_API_KEY="sua-chave-de-sandbox"
make test-sandbox
```

Rode `make test-sandbox` antes de cada release e mantenha a tabela de operações atualizada em [sandbox-coverage.md](sandbox-coverage.md). O teste só altera recursos criados por ele mesmo, limpa tudo no fim e nunca executa operações destrutivas (encerrar conta, mover dinheiro, enviar mensagem a pessoas ou mudar a conta principal).

## Webhooks em testes

Para assinar payloads de webhook em testes sem depender de eventos reais, use `hubspottest.SignWebhook`. Veja o exemplo completo em [webhooks.md](webhooks.md).

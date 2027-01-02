# `runtime/ratelimit`: Rate Limiting Multi-Tenant, Idempotência HTTP e Turnstile em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/ratelimit.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/ratelimit)

O pacote `ratelimit` (`github.com/promovaweb/go-sdk/runtime/ratelimit`) protege APIs públicas, webhooks, rotas de IA, fluxos de cobrança e formulários contra abuso, falsificação de IP, requisições duplicadas e tráfego automatizado. Ele é construído exclusivamente sobre a biblioteca padrão do Go, `core/tenant` e `core/identity`.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/ratelimit
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/ratelimit`
- **Pacote Go:** `ratelimit`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`. Zero dependências externas e zero CGO.

---

## Visão Geral da Arquitetura

O módulo entrega cinco blocos ortogonais e componíveis para aplicações HTTP multi-tenant:

1. **Algoritmos e Armazenamento Plugável (`Limiter`, `Store`, `MemoryStore`, `CacheStore`):**
   - `AlgorithmTokenBucket`: recarga contínua de tokens à razão de `Limit / Window`, permitindo rajadas controladas até `Burst` (ou `Limit` quando `Burst <= 0`).
   - `AlgorithmSlidingWindow`: janela deslizante exata de timestamps, eliminando o problema de rajada dupla na fronteira de minuto típico de janelas fixas.
   - `MemoryStore`: implementação *thread-safe* em memória com limpeza explícita de chaves expiradas via `Prune(now)`.
   - `CacheStore`: adaptador estrutural (`KeyValueCache`) compatível diretamente com `infra/cache.Store` (memória, Redis ou Cloudflare KV) sem acoplamento de `go.mod`.
2. **Extratores de Chave e Anti-Spoofing de IP (`KeyFunc`, `ClientIP`, `ParseTrustedProxies`):**
   - `KeyByIP(trustedProxies)` consulta `X-Forwarded-For` (da direita para a esquerda, parando no primeiro IP não confiável) e `X-Real-IP` somente quando `r.RemoteAddr` pertence a `trustedProxies`. Caso contrário, usa `r.RemoteAddr` diretamente.
   - `KeyByTenant`, `KeyByActor`, `KeyByAPIKey(header)`, `KeyByTenantAndRoute` e `ComposeKeys(funcs...)`.
3. **Resolução Dinâmica por Plano e Middleware HTTP (`PolicyResolver`, `Middleware`):**
   - `PolicyResolver` resolve a cota em tempo de execução (por exemplo, consultando o plano `Free`, `Pro` ou `Enterprise` em `modules/billing`).
   - Injeta os cabeçalhos padronizados `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset` em todas as respostas avaliadas, além de `Retry-After` + HTTP `429 Too Many Requests` em JSON estruturado quando o limite é atingido.
4. **Middleware de Idempotência HTTP (`IdempotencyMiddleware`, `IdempotencyStore`):**
   - Intercepta `POST`, `PUT` e `PATCH` com `Idempotency-Key`.
   - Isola cada chave por `(TenantID, Method, Path, SHA-256(body))` em modo *fail-closed* por tenant.
   - Retorna `409 Conflict` se uma requisição idêntica já estiver em voo, `422 Unprocessable Entity` se a chave for reutilizada com corpo, método ou rota diferentes, e reproduz status + cabeçalhos + corpo (`Idempotent-Replayed: true`) em retentativas seguras.
   - Falhas transitórias `5xx` liberam a reserva por padrão (`WithCacheServerErrors(false)`), permitindo nova tentativa imediata pelo cliente.
5. **Proteção Anti-Bot Cloudflare Turnstile (`TurnstileVerifier`, `RequireTurnstile`):**
   - Validação `siteverify` em stdlib pura com `Endpoint` configurável para testes locais com `httptest.NewServer`.
   - Redação automática de `SecretKey` em `String()`, `GoString()`, `json.Marshal` e mensagens de erro.
   - Extração automática do token via header (`CF-Turnstile-Response`), formulário (`application/x-www-form-urlencoded`) ou JSON (`cf-turnstile-response` / `turnstile_token`) preservando `r.Body` intacto para o handler seguinte.

---

## Exemplos de Uso

### 1. Limites Dinâmicos por Plano (`Free`, `Pro`, `Enterprise`) com Middleware HTTP

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/ratelimit"
)

func main() {
	store := ratelimit.NewMemoryStore()
	limiter := ratelimit.NewLimiter(store)

	// Simula catálogo de planos vindos de modules/billing.
	plans := map[string]string{
		"org_free":       "free",
		"org_pro":        "pro",
		"org_enterprise": "enterprise",
	}

	resolver := func(ctx context.Context, _ *http.Request) (ratelimit.Policy, error) {
		tid, err := tenant.Require(ctx)
		if err != nil {
			return ratelimit.Policy{}, err
		}
		switch plans[tid] {
		case "enterprise":
			return ratelimit.Policy{
				Limit:     6000,
				Window:    time.Minute,
				Burst:     1000,
				Algorithm: ratelimit.AlgorithmTokenBucket,
			}, nil
		case "pro":
			return ratelimit.Policy{
				Limit:     600,
				Window:    time.Minute,
				Algorithm: ratelimit.AlgorithmSlidingWindow,
			}, nil
		default:
			return ratelimit.Policy{
				Limit:     60,
				Window:    time.Minute,
				Algorithm: ratelimit.AlgorithmSlidingWindow,
			}, nil
		}
	}

	mw := ratelimit.Middleware(limiter, ratelimit.KeyByTenantAndRoute, resolver)
	apiHandler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	req = req.WithContext(tenant.MustWithTenant(req.Context(), "org_pro"))
	rec := httptest.NewRecorder()
	apiHandler.ServeHTTP(rec, req)

	fmt.Println("Status:", rec.Code)
	fmt.Println("RateLimit-Limit:", rec.Header().Get(ratelimit.HeaderRateLimitLimit))
	fmt.Println("RateLimit-Remaining:", rec.Header().Get(ratelimit.HeaderRateLimitRemaining))
}
```

### 2. Rate Limit por IP com `TrustedProxies` Anti-Spoofing

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/promovaweb/go-sdk/runtime/ratelimit"
)

func main() {
	// Apenas proxies da rede privada interna podem informar X-Forwarded-For.
	trusted, err := ratelimit.ParseTrustedProxies("10.0.0.0/8", "172.16.0.0/12", "127.0.0.1")
	if err != nil {
		panic(err)
	}

	limiter := ratelimit.NewLimiter(ratelimit.NewMemoryStore())
	loginPolicy := ratelimit.StaticPolicy(ratelimit.Policy{
		Limit:     5,
		Window:    time.Minute,
		Algorithm: ratelimit.AlgorithmSlidingWindow,
	})

	protectLogin := ratelimit.Middleware(limiter, ratelimit.KeyByIP(trusted), loginPolicy)
	handler := protectLogin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "10.0.1.15:443"
	req.Header.Set("X-Forwarded-For", "198.51.100.77, 10.0.1.15")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	fmt.Println("Status:", rec.Code, "Remaining:", rec.Header().Get("RateLimit-Remaining"))
}
```

### 3. Idempotência HTTP Multi-Tenant para Pagamentos e Pedidos (`IdempotencyMiddleware`)

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/ratelimit"
)

func main() {
	idemStore := ratelimit.NewMemoryIdempotencyStore()
	idemMW := ratelimit.IdempotencyMiddleware(
		idemStore,
		ratelimit.WithIdempotencyTTL(24*time.Hour),
		ratelimit.WithRequireIdempotencyKey(true),
	)

	chargesCreated := 0
	chargeHandler := idemMW(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		chargesCreated++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"charge_id":"chg_%d"}`, chargesCreated)
	}))

	sendCharge := func(payload string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/charges", strings.NewReader(payload))
		req = req.WithContext(tenant.MustWithTenant(req.Context(), "acme"))
		req.Header.Set("Idempotency-Key", "order-2027-0001")
		rec := httptest.NewRecorder()
		chargeHandler.ServeHTTP(rec, req)
		return rec
	}

	first := sendCharge(`{"amount_cents":19900}`)
	replay := sendCharge(`{"amount_cents":19900}`)
	mismatch := sendCharge(`{"amount_cents":49900}`)

	fmt.Println("1ª chamada:", first.Code, first.Body.String())
	fmt.Println("Retentativa idêntica:", replay.Code, "Replayed:", replay.Header().Get("Idempotent-Replayed"))
	fmt.Println("Payload divergente:", mismatch.Code) // 422 Unprocessable Entity
}
```

### 4. Verificação Anti-Bot Cloudflare Turnstile em Formulários e Login

```go
package main

import (
	"net/http"
	"os"

	"github.com/promovaweb/go-sdk/runtime/ratelimit"
)

func buildProtectedFormHandler(finalHandler http.Handler) (http.Handler, error) {
	verifier, err := ratelimit.NewTurnstileVerifier(os.Getenv("TURNSTILE_SECRET_KEY"))
	if err != nil {
		return nil, err
	}
	verifier.ExpectedHostname = "promovaweb.com"
	verifier.ExpectedAction = "lead_capture"

	trusted, err := ratelimit.ParseTrustedProxies("10.0.0.0/8")
	if err != nil {
		return nil, err
	}

	mw := ratelimit.RequireTurnstile(
		verifier,
		ratelimit.DefaultTurnstileTokenExtractor,
		ratelimit.WithTurnstileTrustedProxies(trusted),
	)
	return mw(finalHandler), nil
}
```

---

## Cabeçalhos HTTP e Contratos de Resposta

### Cabeçalhos de Rate Limit

| Cabeçalho | Quando é enviado | Valor |
| --- | --- | --- |
| `RateLimit-Limit` | Todas as respostas avaliadas | Teto da cota (`Policy.Limit` ou `Policy.EffectiveBurst()`) |
| `RateLimit-Remaining` | Todas as respostas avaliadas | Unidades inteiras restantes na janela ou bucket atual |
| `RateLimit-Reset` | Todas as respostas avaliadas | Segundos inteiros até a restauração completa da cota |
| `Retry-After` | Respostas `429 Too Many Requests` | Segundos inteiros mínimos antes de tentar novamente |

### Semântica HTTP do `IdempotencyMiddleware`

| Situação | Status HTTP | Comportamento |
| --- | --- | --- |
| Primeira requisição com `Idempotency-Key` | Status do handler (ex.: `201`) | Reserva chave, executa handler, persiste status + headers + body |
| Retentativa idêntica após conclusão | Mesmo status original | Reproduz headers + body salvos com `Idempotent-Replayed: true` |
| Requisição duplicada ainda em execução | `409 Conflict` | Impede execução concorrente duplicada |
| Mesma chave com método, rota ou body diferente | `422 Unprocessable Entity` | Rejeita reutilização indevida da chave |
| Resposta `5xx` do handler (padrão) | Status `5xx` do handler | Libera reserva para permitir nova tentativa imediata |

---

## Referência Rápida da API

- **Tipos e Políticas:** `Algorithm`, `AlgorithmTokenBucket`, `AlgorithmSlidingWindow`, `Policy`, `Decision`
- **Stores e Limiter:** `Store`, `MemoryStore`, `NewMemoryStore`, `(*MemoryStore).Prune`, `KeyValueCache`, `CacheStore`, `NewCacheStore`, `Limiter`, `NewLimiter`, `WithClock`
- **Extratores e Middleware:** `KeyFunc`, `PolicyResolver`, `StaticPolicy`, `ParseTrustedProxies`, `ClientIP`, `KeyByIP`, `KeyByTenant`, `KeyByActor`, `KeyByAPIKey`, `KeyByTenantAndRoute`, `ComposeKeys`, `Middleware`, `WithMiddlewareClock`
- **Idempotência:** `IdempotencyRecord`, `IdempotencyStore`, `MemoryIdempotencyStore`, `NewMemoryIdempotencyStore`, `IdempotencyMiddleware`, `WithIdempotencyHeader`, `WithIdempotencyTTL`, `WithInFlightTTL`, `WithMaxIdempotencyBodyBytes`, `WithRequireTenant`, `WithRequireIdempotencyKey`, `WithCacheServerErrors`, `WithIdempotencyClock`
- **Cloudflare Turnstile:** `TurnstileResponse`, `TurnstileVerifier`, `NewTurnstileVerifier`, `(*TurnstileVerifier).Verify`, `TurnstileTokenExtractor`, `TurnstileTokenFromHeader`, `DefaultTurnstileTokenExtractor`, `RequireTurnstile`, `WithTurnstileTrustedProxies`
- **Erros sentinela:** `ErrInvalidKey`, `ErrInvalidPolicy`, `ErrNilStore`, `ErrNilLimiter`, `ErrMissingAPIKey`, `ErrMissingActor`, `ErrMissingIP`, `ErrIdempotencyInFlight`, `ErrIdempotencyMismatch`, `ErrMissingTurnstileSecret`, `ErrMissingTurnstileToken`, `ErrTurnstileRejected`, `ErrNilTurnstileVerifier`

---

## Testes Offline

```bash
go vet ./...
go test -race -v ./...
```

Todos os testes rodam 100% offline, sem CGO e sem acesso à rede externa. O verificador Cloudflare Turnstile é validado localmente via `httptest.NewServer`, incluindo testes de redação da `SecretKey` em erros e serialização.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.

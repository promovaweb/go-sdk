# `runtime/ratelimit` — Rate Limiting Multi-Tenant, Idempotência HTTP e Turnstile

O módulo `github.com/promovaweb/go-sdk/runtime/ratelimit` (pacote `ratelimit`) fornece controle de tráfego multi-tenant (*Token Bucket* e *Sliding Window*), cotas dinâmicas por plano, extração segura de IP com `TrustedProxies`, idempotência HTTP transacional (`Idempotency-Key`) e proteção anti-bot Cloudflare Turnstile usando apenas a biblioteca padrão do Go, `core/tenant` e `core/identity`.

## Visão Geral

- **Zero dependências externas / zero CGO**: depende apenas de `core/tenant` e `core/identity`.
- **Dois algoritmos nativos**: `AlgorithmTokenBucket` (recarga contínua com `Burst`) e `AlgorithmSlidingWindow` (janela deslizante exata sem rajada dupla na virada de minuto).
- **Armazenamento plugável**: `MemoryStore` *thread-safe* com `Prune(now)` e `CacheStore` compatível por tipagem estrutural com `infra/cache.Store`.
- **Limites dinâmicos por plano**: `PolicyResolver` permite aplicar cotas distintas por tenant, rota ou plano (`Free`, `Pro`, `Enterprise`).
- **Cabeçalhos HTTP padrão**: `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` e `Retry-After` + JSON estruturado em respostas `429 Too Many Requests`.
- **Anti-spoofing de IP**: `ClientIP` e `KeyByIP` só confiam em `X-Forwarded-For` / `X-Real-IP` quando `r.RemoteAddr` pertence a `TrustedProxies`.
- **Idempotência HTTP *fail-closed***: `IdempotencyMiddleware` isola chaves por `(TenantID, Method, Path, SHA-256(body))`, bloqueando duplicatas concorrentes (`409 Conflict`), rejeitando payloads divergentes (`422 Unprocessable Entity`) e reproduzindo respostas concluídas (`Idempotent-Replayed: true`).
- **Cloudflare Turnstile**: `TurnstileVerifier` + `RequireTurnstile` com `Endpoint` configurável para testes offline e redação integral de `SecretKey`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/ratelimit
```

## Algoritmos, Políticas e Stores

```go
store := ratelimit.NewMemoryStore()
limiter := ratelimit.NewLimiter(store)

policy := ratelimit.Policy{
	Limit:     600,
	Window:    time.Minute,
	Burst:     100, // usado em AlgorithmTokenBucket; se <= 0 assume Limit
	Algorithm: ratelimit.AlgorithmSlidingWindow,
}

decision, err := limiter.Allow(ctx, "tenant:acme", policy)
```

| Campo de `Decision` | Tipo | Descrição |
| --- | --- | --- |
| `Allowed` | `bool` | Indica se a requisição pode prosseguir. |
| `Limit` | `int64` | Teto efetivo aplicado à requisição. |
| `Remaining` | `int64` | Saldo restante na janela ou bucket atual. |
| `ResetAt` | `time.Time` | Instante UTC em que a cota volta ao teto completo. |
| `RetryAfter` | `time.Duration` | Espera recomendada quando `Allowed == false`. |

Para ambientes distribuídos, `ratelimit.NewCacheStore(kv, "ratelimit")` adapta qualquer backend que implemente `Get`, `Set` e `Delete` (como `infra/cache.Store`). Em uso local com `MemoryStore`, agende `store.Prune(time.Now())` periodicamente para remover chaves ociosas expiradas.

## Extratores de Chave e `PolicyResolver`

O middleware HTTP combina um `KeyFunc` com um `PolicyResolver`:

- `KeyByIP(trustedProxies)`: particiona pelo IP real do cliente validado contra `ParseTrustedProxies(...)`.
- `KeyByTenant`: particiona *fail-closed* pelo `tenant.Require(r.Context())`.
- `KeyByActor`: particiona pelo `identity.Actor` autenticado (escopado pelo tenant quando presente).
- `KeyByAPIKey(header)`: particiona por `X-API-Key` ou `Authorization: Bearer ...`.
- `KeyByTenantAndRoute`: particiona por `tenant` + método HTTP + padrão da rota (`r.Pattern` ou `r.URL.Path`).
- `ComposeKeys(funcs...)`: concatena múltiplos extratores numa chave composta.

```go
mw := ratelimit.Middleware(limiter, ratelimit.KeyByTenantAndRoute, func(ctx context.Context, r *http.Request) (ratelimit.Policy, error) {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return ratelimit.Policy{}, err
	}
	if isEnterprise(tid) {
		return ratelimit.Policy{Limit: 6000, Window: time.Minute, Algorithm: ratelimit.AlgorithmTokenBucket}, nil
	}
	return ratelimit.Policy{Limit: 60, Window: time.Minute, Algorithm: ratelimit.AlgorithmSlidingWindow}, nil
})
```

## Middleware de Idempotência HTTP (`IdempotencyMiddleware`)

Intercepta métodos mutáveis (`POST`, `PUT`, `PATCH`) que enviam `Idempotency-Key`:

```go
idemStore := ratelimit.NewMemoryIdempotencyStore()
idemMW := ratelimit.IdempotencyMiddleware(
	idemStore,
	ratelimit.WithIdempotencyTTL(24*time.Hour),
	ratelimit.WithInFlightTTL(2*time.Minute),
	ratelimit.WithRequireTenant(true),
	ratelimit.WithRequireIdempotencyKey(false),
)
```

1. **Primeira execução**: calcula o SHA-256 do corpo (respeitando `WithMaxIdempotencyBodyBytes`), grava reserva `in_flight`, restaura `r.Body` para o handler, captura status/headers/body e salva como `completed`.
2. **Concorrência em voo**: chamadas simultâneas com a mesma chave no mesmo tenant recebem `409 Conflict`.
3. **Divergência de payload/rota/método**: reutilizar a mesma `Idempotency-Key` com hash ou caminho diferente retorna `422 Unprocessable Entity`.
4. **Replay seguro**: retentativas idênticas recebem exatamente o status, os cabeçalhos e o corpo originais acrescidos de `Idempotent-Replayed: true`.
5. **Erros `5xx`**: por padrão não são cacheados e liberam a chave para retentativa imediata.

## Cloudflare Turnstile (`TurnstileVerifier` e `RequireTurnstile`)

Protege endpoints públicos de cadastro, contato (`modules/forms`) e autenticação (`core/authn`):

```go
verifier, err := ratelimit.NewTurnstileVerifier(secretKey)
verifier.ExpectedHostname = "app.exemplo.com"
verifier.ExpectedAction = "signup"

protect := ratelimit.RequireTurnstile(
	verifier,
	ratelimit.DefaultTurnstileTokenExtractor,
	ratelimit.WithTurnstileTrustedProxies(trusted),
)
```

- `DefaultTurnstileTokenExtractor` lê o token de `CF-Turnstile-Response`, `X-Turnstile-Token`, campo de formulário `cf-turnstile-response` ou campo JSON `cf-turnstile-response` / `turnstile_token`, mantendo `r.Body` íntegro para o handler seguinte.
- `SecretKey` possui tag `json:"-"`, métodos `String()`/`GoString()` mascarados e sanitização automática em qualquer erro retornado por `Verify`.

## Composição de Middlewares na Camada HTTP

Em rotas públicas e transacionais, encadeie os três middlewares na ordem recomendada para descartar tráfego abusivo antes de tocar armazenamento ou lógica de negócio:

1. `tenant.Middleware` / autenticação (`core/authn`, `core/identity`) para propagar `TenantID` e `Actor` no `context.Context`.
2. `ratelimit.Middleware` para impor a cota do plano ou IP e injetar os cabeçalhos `RateLimit-*`.
3. `ratelimit.RequireTurnstile` em endpoints expostos a formulários ou login público.
4. `ratelimit.IdempotencyMiddleware` logo antes do handler de negócio em operações `POST`/`PUT`/`PATCH`.

```go
var handler http.Handler = finalOrderHandler
handler = ratelimit.IdempotencyMiddleware(idemStore)(handler)
handler = ratelimit.Middleware(limiter, ratelimit.KeyByTenantAndRoute, planResolver)(handler)
```

## Erros Sentinela

| Erro | Significado |
| --- | --- |
| `ErrInvalidKey` | Chave de rate limit ou idempotência vazia. |
| `ErrInvalidPolicy` | `Limit <= 0`, `Window <= 0`, `Burst < 0` ou algoritmo desconhecido. |
| `ErrNilStore` / `ErrNilLimiter` | `Store` ou `Limiter` nulo informado na construção/execução. |
| `ErrMissingAPIKey` / `ErrMissingActor` / `ErrMissingIP` | Falha ao extrair credencial, ator autenticado ou IP válido da requisição. |
| `ErrIdempotencyInFlight` | Mesma `Idempotency-Key` ainda em execução (`409 Conflict`). |
| `ErrIdempotencyMismatch` | Mesma `Idempotency-Key` reutilizada com método, rota ou payload diferente (`422`). |
| `ErrMissingTurnstileSecret` / `ErrMissingTurnstileToken` | Segredo do servidor ou token do cliente ausente. |
| `ErrTurnstileRejected` | Desafio Cloudflare Turnstile reprovado (`403 Forbidden`). |

## Testes

```bash
go test -race -v ./runtime/ratelimit/...
```

A suíte valida 100% offline Token Bucket, Sliding Window, `CacheStore`, `PolicyResolver` por plano, cabeçalhos RFC e HTTP 429, anti-spoofing com `TrustedProxies`, idempotência concorrente sob `-race`, isolamento multi-tenant e verificação Turnstile via `httptest.NewServer`.

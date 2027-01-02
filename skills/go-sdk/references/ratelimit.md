# Referência: `runtime/ratelimit`

Módulo `github.com/promovaweb/go-sdk/runtime/ratelimit` (pacote `ratelimit`). Implementa rate limiting multi-tenant (*Token Bucket* e *Sliding Window*), cotas dinâmicas por plano, extração segura de IP com `TrustedProxies`, middleware de idempotência HTTP (`Idempotency-Key`) e verificação anti-bot Cloudflare Turnstile.

## Dependências

- `github.com/promovaweb/go-sdk/core/identity v0.39.0` (`identity.FromContext`)
- `github.com/promovaweb/go-sdk/core/tenant v0.39.0` (*fail-closed* multi-tenant)
- Apenas stdlib Go (`go 1.27`), zero dependências externas e zero CGO.

## Quando usar

- Limitar requisições por tenant, plano (`Free`/`Pro`/`Enterprise`), ator autenticado, API key, rota ou IP real do cliente.
- Proteger rotas mutáveis (`POST`, `PUT`, `PATCH`) de cobrança, pedidos, webhooks e disparos contra duplicidade em retentativas de rede (`Idempotency-Key`).
- Proteger formulários públicos (`modules/forms`) e fluxos de login/cadastro (`core/authn`) com Cloudflare Turnstile sem SDK externo.

## API Principal

### 1. Rate Limiting e Middleware HTTP

```go
store := ratelimit.NewMemoryStore() // ou ratelimit.NewCacheStore(cacheStore, "ratelimit")
limiter := ratelimit.NewLimiter(store)

trusted, err := ratelimit.ParseTrustedProxies("10.0.0.0/8", "127.0.0.1")

// Extratores prontos:
// - ratelimit.KeyByIP(trusted)
// - ratelimit.KeyByTenant
// - ratelimit.KeyByActor
// - ratelimit.KeyByAPIKey("X-API-Key") // ou "Authorization"
// - ratelimit.KeyByTenantAndRoute
// - ratelimit.ComposeKeys(fn1, fn2)

resolver := func(ctx context.Context, r *http.Request) (ratelimit.Policy, error) {
	return ratelimit.Policy{
		Limit:     600,
		Window:    time.Minute,
		Burst:     100, // opcional para AlgorithmTokenBucket
		Algorithm: ratelimit.AlgorithmSlidingWindow, // ou AlgorithmTokenBucket
	}, nil
}

mw := ratelimit.Middleware(limiter, ratelimit.KeyByTenantAndRoute, resolver)
```

Cabeçalhos emitidos: `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` e, em limitação (`429 Too Many Requests`), `Retry-After` + envelope JSON `rate_limit_exceeded`.

### 2. Idempotência HTTP (`IdempotencyMiddleware`)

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

- Isola por `(TenantID, Method, Path, SHA-256(body))`.
- Chamada simultânea com mesma chave: `409 Conflict` (`ErrIdempotencyInFlight`).
- Mesma chave com payload, método ou rota diferente: `422 Unprocessable Entity` (`ErrIdempotencyMismatch`).
- Retentativa idêntica concluída: replay exato de status + headers + body com `Idempotent-Replayed: true`.
- Respostas `5xx` liberam a chave por padrão (`WithCacheServerErrors(false)`) para permitir nova tentativa.

### 3. Cloudflare Turnstile (`TurnstileVerifier` + `RequireTurnstile`)

```go
verifier, err := ratelimit.NewTurnstileVerifier(secretKey)
verifier.ExpectedHostname = "app.exemplo.com"
verifier.ExpectedAction = "login"

turnstileMW := ratelimit.RequireTurnstile(
	verifier,
	ratelimit.DefaultTurnstileTokenExtractor, // header, form ou JSON preservando r.Body
	ratelimit.WithTurnstileTrustedProxies(trusted),
)
```

## Regras de Segurança e Erros

- **Anti-spoofing de IP**: nunca passe `0.0.0.0/0` em `TrustedProxies`; liste apenas CIDRs dos balanceadores e proxies sob controle da infraestrutura.
- **Isolamento *fail-closed***: `KeyByTenant`, `KeyByTenantAndRoute` e `IdempotencyMiddleware` (com `WithRequireTenant(true)`, padrão) rejeitam requisições sem `core/tenant` válido no contexto.
- **Proteção de segredo**: `TurnstileVerifier` mascara `SecretKey` em `String()`, `GoString()`, JSON e mensagens de erro.
- **Limpeza de memória**: chame `store.Prune(time.Now())` e `idemStore.Prune(time.Now())` periodicamente ao usar stores em memória.
- **Erros sentinela**: `ErrInvalidKey`, `ErrInvalidPolicy`, `ErrNilStore`, `ErrNilLimiter`, `ErrMissingAPIKey`, `ErrMissingActor`, `ErrMissingIP`, `ErrIdempotencyInFlight`, `ErrIdempotencyMismatch`, `ErrMissingTurnstileSecret`, `ErrMissingTurnstileToken`, `ErrTurnstileRejected`.

## Validação Offline

```bash
go vet ./runtime/ratelimit/...
go test -race -v ./runtime/ratelimit/...
```

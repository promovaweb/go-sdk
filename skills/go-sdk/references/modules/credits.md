# Usar `modules/credits`

O módulo `github.com/promovaweb/go-sdk/modules/credits` fornece ledger imutável de créditos, expiração FIFO, reservas preventivas (`Reserve`/`Commit`/`Release`) e metering por `RateTable`, em unidades inteiras (`int64`) com isolamento multi-tenant via `tenant.FromContext` e captura de ator via `identity.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/credits
```

## Serviço e Operações (`Service`)

- Crie o serviço com `credits.NewService(store, opts...)`.
- Opções: `WithClock`, `WithIDGenerator` e `WithRateTable`.
- Todas as operações exigem tenant válido no `ctx` (fail-closed, retornam `tenant.ErrMissingTenant`).
- `Grant(ctx, walletID, amount, GrantOptions{...})`: adiciona créditos com `ExpiresAt` opcional e `IdempotencyKey`; lotes mais próximos de expirar são consumidos primeiro (FIFO).
- `Debit(ctx, walletID, amount, DebitOptions{...})`: débito atômico e idempotente; retorna `ErrInsufficientCredits` se `Available < amount`.
- `Reserve(ctx, walletID, amount, idempotencyKey)` -> `Commit(ctx, holdID, actualAmount)` (devolve diferença quando `actualAmount < hold.Amount`) ou `Release(ctx, holdID)`.
- `Balance(ctx, walletID)` e `Statement(ctx, walletID, limit, offset)`: consultam saldo (`Available`, `Reserved`, `Total`) e extrato cronológico paginado após expirar lotes vencidos.

## Metering e Armazenamento (`RateTable`, `Store`, `MemoryStore`)

- Configure tarifas com `rates := credits.NewRateTable(); rates.SetRate("llm.1k_tokens", 15)` e debite com `svc.MeteredDebit(ctx, walletID, meter, units, idempotencyKey)`.
- Erros sentinela principais: `ErrInsufficientCredits`, `ErrInvalidAmount`, `ErrHoldNotFound`, `ErrHoldClosed` e `ErrUnknownMeter`.
- `credits.NewMemoryStore()` entrega um `Store` thread-safe isolado por `TenantID`.

## Verificação

```bash
cd modules/credits && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

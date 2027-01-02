# Referência: `modules/credits`

Ledger imutável de créditos em unidades inteiras (`int64`) com lotes expirando em FIFO, reservas preventivas (`Reserve`/`Commit`/`Release`), idempotência e metering por `RateTable`, com isolamento multi-tenant fail-closed.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/credits
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/credits`
- **Dependências internas:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para saldos pré-pagos, quotas de uso de API/IA, bônus com validade e cobrança por consumo sem `float64`.

- **`core/identity`**: grava `ActorID` nos lançamentos do ledger.
- **`modules/billing`**: conceda créditos (`Grant`) após confirmação de pagamento.
- **`infra/db`**: aplique `credits.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/credits"
)

func main() {
	rates := credits.NewRateTable()
	rates.SetRate("llm.1k_tokens", 15)

	svc := credits.NewService(
		credits.NewMemoryStore(),
		credits.WithRateTable(rates),
	)
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	exp := time.Now().UTC().Add(30 * 24 * time.Hour)
	if _, err := svc.Grant(ctx, "wal_1", 1000, credits.GrantOptions{
		ExpiresAt:      &exp,
		IdempotencyKey: "grant_001",
		Source:         "plan_monthly",
	}); err != nil {
		log.Fatal(err)
	}

	hold, err := svc.Reserve(ctx, "wal_1", 100, "res_001")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := svc.Commit(ctx, hold.ID, 60); err != nil {
		log.Fatal(err)
	}

	if _, err := svc.MeteredDebit(ctx, "wal_1", "llm.1k_tokens", 4, "mtr_001"); err != nil {
		log.Fatal(err)
	}

	bal, err := svc.Balance(ctx, "wal_1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(bal.Available, bal.Reserved, bal.Total)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` com `WithClock`, `WithIDGenerator` e `WithRateTable`.
- **Enums:**
  - `EntryKind`: `grant`, `debit`, `reserve`, `commit`, `release`, `expire`.
  - `HoldStatus`: `open`, `committed`, `released`.
- **Tipos:** `LedgerEntry` (`Clone()`), `Balance` (`WalletID`, `Available`, `Reserved`, `Total`), `Hold`, `GrantOptions`, `DebitOptions`, `GrantRequest`, `DebitRequest`, `RateTable`.
- **Métodos de `Service`:**
  - `Grant(ctx, walletID, amount, GrantOptions)`: adiciona créditos com `ExpiresAt` opcional; lotes mais próximos do vencimento são consumidos primeiro (FIFO).
  - `Debit(ctx, walletID, amount, DebitOptions)`: débito atômico e idempotente.
  - `Reserve(ctx, walletID, amount, idempotencyKey)` -> `Commit(ctx, holdID, actualAmount)` ou `Release(ctx, holdID)`.
  - `MeteredDebit(ctx, walletID, meter, units, idempotencyKey)`: calcula tarifa pela `RateTable` e debita.
  - `Balance(ctx, walletID)` e `Statement(ctx, walletID, limit, offset)`: saldo e extrato paginado após expirar lotes vencidos.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `credits.ErrInsufficientCredits`
- `credits.ErrInvalidAmount`
- `credits.ErrHoldNotFound`
- `credits.ErrHoldClosed`
- `credits.ErrUnknownMeter`
- `credits.ErrNilStore`
- `credits.ErrEmptyWalletID`
- `credits.ErrEmptyHoldID`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, credits.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := credits.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := credits.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules credits --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/credits/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/credits.md`

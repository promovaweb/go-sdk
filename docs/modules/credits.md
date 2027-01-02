# Módulo `modules/credits`

O módulo `github.com/promovaweb/go-sdk/modules/credits` implementa gestão de créditos, ledger imutável, lotes com expiração FIFO, reservas preventivas (`Hold`) e metering por tabela de tarifas com isolamento multi-tenant, usando exclusivamente contabilidade em inteiros (`int64`).

## Visão Geral e Casos de Uso

Escolha `modules/credits` quando sua aplicação precisar de:

- **Carteiras de consumo pré-pago**: venda pacotes de créditos para uso de IA, APIs, envios de mensagens ou minutos de processamento.
- **Expiração FIFO por lote**: conceda bônus mensais que vencem antes de créditos comprados sem expiração.
- **Reservas preventivas em duas fases**: bloqueie créditos antes de uma operação cara (`Reserve`), efetive apenas o consumo real (`Commit`) ou devolva integralmente (`Release`).
- **Tarifação por uso (metering)**: associe medidores (`RateTable`) a custos unitários inteiros e debite de forma idempotente com `MeteredDebit`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/credits
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/credits`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity` e `core/tenant`

## Arquitetura e Segurança

- **Fail-closed sem tenant**: todas as operações (`Grant`, `Debit`, `Reserve`, `Commit`, `Release`, `Balance`, `Statement` e `MeteredDebit`) exigem tenant válido via `tenant.FromContext(ctx)` e retornam `tenant.ErrMissingTenant` quando ausente.
- **Isolamento no `Store`**: `MemoryStore` particiona carteiras, reservas e chaves de idempotência por `TenantID`. Uma reserva de outro tenant retorna `ErrHoldNotFound`.
- **Contabilidade inteira exata**: todos os valores são `int64`, garantindo `Total == Available + Reserved` sem erros de ponto flutuante.
- **Proteção contra overflow**: `MeteredDebit` verifica overflow na multiplicação `units * unitCost`.
- **Captura de ator**: `ActorID` é extraído automaticamente via `identity.FromContext(ctx)` e gravado em cada lançamento do ledger.

## Exemplos Completos de Código

### 1. Setup básico com concessão e metering

```go
package main

import (
	"context"
	"fmt"
	"log"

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

	if _, err := svc.Grant(ctx, "main", 500, credits.GrantOptions{IdempotencyKey: "topup-1"}); err != nil {
		log.Fatal(err)
	}

	entry, err := svc.MeteredDebit(ctx, "main", "llm.1k_tokens", 4, "req-42")
	if err != nil {
		log.Fatal(err)
	}

	bal, _ := svc.Balance(ctx, "main")
	fmt.Println(entry.Amount, bal.Available, bal.Reserved, bal.Total)
}
```

### 2. Reserva preventiva com efetivação parcial

```go
hold, err := svc.Reserve(ctx, "main", 100, credits.ReserveOptions{IdempotencyKey: "job-7"})
if err != nil {
	return err
}

// Efetiva apenas 60 créditos; os 40 restantes voltam automaticamente ao disponível
_, err = svc.Commit(ctx, hold.ID, 60)
if err != nil {
	return err
}
```

### 3. Consulta de extrato (`Statement`)

```go
entries, err := svc.Statement(ctx, "main", credits.StatementOptions{
	Limit: 50,
})
if err != nil {
	return err
}
_ = entries
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/credits"
)

func setupCreditsSQL(ctx context.Context, sqlDB *sql.DB) (*credits.Service, error) {
	migrator := db.NewMigrator(sqlDB, credits.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := credits.NewSQLStore(sqlDB, credits.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return credits.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules credits --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `LedgerEntry`: `ID`, `TenantID`, `WalletID`, `ActorID`, `Kind`, `Amount`, `BalanceAfter`, `IdempotencyKey`, `Source`, `Meter`, `ExpiresAt`, `Metadata`, `CreatedAt`.
  - `EntryKind`: `KindGrant`, `KindDebit`, `KindReserve`, `KindCommit`, `KindRelease`, `KindExpire`.
  - `Balance`: `WalletID`, `Available`, `Reserved`, `Total`.
  - `Hold`: `HoldOpen`, `HoldCommitted`, `HoldReleased`.
  - `RateTable`: tabela de tarifas inteiras (`NewRateTable()`, `SetRate(meter, unitCost)`).
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithRateTable(rates)`
  - `WithClock(fn)`
  - `WithIDGenerator(fn)`
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`
- **Operações do `Service`:**
  - `Grant`, `Debit`, `Reserve`, `Commit`, `Release`, `Balance`, `Statement`, `MeteredDebit`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrHoldNotFound`

## Testes Offline

```bash
cd modules/credits && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/credits/README.md)
- [Código-fonte](../../modules/credits/)

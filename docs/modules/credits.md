# Módulo `modules/credits`

O módulo `github.com/promovaweb/go-sdk/modules/credits` implementa gestão de créditos, ledger imutável, lotes com expiração FIFO, reservas preventivas e metering por tabela de tarifas com isolamento multi-tenant, usando exclusivamente contabilidade em inteiros (`int64`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/credits
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/credits`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

---

## Modelo de Dados e Contabilidade Inteira

Todos os valores monetários ou de consumo são representados em `int64` para evitar imprecisões de ponto flutuante:

- **`LedgerEntry`**: registro imutável com `ID`, `TenantID`, `WalletID`, `ActorID`, `Kind`, `Amount`, `BalanceAfter`, `IdempotencyKey`, `Source`, `Meter`, `ExpiresAt`, `Metadata` e `CreatedAt`.
- **`EntryKind`**: `KindGrant`, `KindDebit`, `KindReserve`, `KindCommit`, `KindRelease` e `KindExpire`.
- **`Balance`**: `WalletID`, `Available`, `Reserved` e `Total` (sempre mantendo `Total == Available + Reserved`).
- **`Hold`**: reserva preventiva com status `HoldOpen`, `HoldCommitted` ou `HoldReleased`.

---

## Segurança e Isolamento Multi-Tenant

1. **Fail-closed sem tenant:** todas as operações (`Grant`, `Debit`, `Reserve`, `Commit`, `Release`, `Balance`, `Statement` e `MeteredDebit`) exigem tenant válido via `tenant.FromContext(ctx)` e retornam `tenant.ErrMissingTenant` quando ausente.
2. **Isolamento no `Store`:** `MemoryStore` particiona carteiras, reservas e chaves de idempotência por `TenantID`. Uma reserva criada em um tenant retorna `ErrHoldNotFound` para qualquer outro tenant.
3. **Captura de ator:** o `ActorID` é extraído automaticamente via `identity.FromContext(ctx)` e gravado nos lançamentos do ledger.

---

## Expiração FIFO, Reservas e Metering

- **Consumo FIFO por expiração:** `Grant` cria lotes individuais com `ExpiresAt` opcional. Tanto `Debit` quanto `Reserve` consomem primeiro os lotes com vencimento mais próximo e só depois os lotes sem expiração. Lotes vencidos geram lançamentos `KindExpire` automaticamente antes de qualquer leitura ou débito.
- **Reservas preventivas:** `Reserve` bloqueia créditos disponíveis. `Commit(ctx, holdID, actualAmount)` efetiva o consumo real e devolve `hold.Amount - actualAmount` ao saldo disponível. `Release(ctx, holdID)` cancela a reserva e restaura o valor integral.
- **Metering:** `RateTable` mapeia nomes de medidores para custos unitários inteiros (`SetRate(meter, unitCost)`). `MeteredDebit` multiplica `units * unitCost` com verificação de overflow e executa um débito idempotente.

```go
rates := credits.NewRateTable()
rates.SetRate("llm.1k_tokens", 15)

svc := credits.NewService(
	credits.NewMemoryStore(),
	credits.WithRateTable(rates),
)

_, err := svc.Grant(ctx, "main", 500, credits.GrantOptions{IdempotencyKey: "topup-1"})
if err != nil {
	return err
}

entry, err := svc.MeteredDebit(ctx, "main", "llm.1k_tokens", 4, "req-42")
```

---

## Testes Offline

```bash
cd modules/credits && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

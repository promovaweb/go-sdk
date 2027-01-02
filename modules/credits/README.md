# `modules/credits`

O módulo `modules/credits` fornece contabilidade de créditos com ledger imutável, lotes com expiração em ordem FIFO, reservas preventivas (`Reserve`, `Commit` e `Release`) e metering por tabela de tarifas, operando exclusivamente em unidades inteiras (`int64`, nunca `float64`).

Todas as operações exigem tenant válido no `context.Context` via `tenant.FromContext` (comportamento fail-closed) e capturam automaticamente o ator em execução via `identity.FromContext`.

---

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/credits
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/credits`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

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

## Exemplos Completos

### Grant com Expiração FIFO, Reserve/Commit Parcial e MeteredDebit

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/credits"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	rates := credits.NewRateTable()
	rates.SetRate("llm.1k_tokens", 15)
	rates.SetRate("image.gen", 50)

	svc := credits.NewService(
		credits.NewMemoryStore(),
		credits.WithRateTable(rates),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "usr_01",
		Type: identity.TypeUser,
	})

	// 1) Conceder créditos promocionais com expiração e créditos permanentes.
	exp := time.Now().UTC().Add(30 * 24 * time.Hour)
	if _, err := svc.Grant(ctx, "main", 200, credits.GrantOptions{
		ExpiresAt:      &exp,
		IdempotencyKey: "grant-promo-2027-01",
		Source:         "promo",
	}); err != nil {
		log.Fatal(err)
	}
	if _, err := svc.Grant(ctx, "main", 500, credits.GrantOptions{
		IdempotencyKey: "grant-topup-001",
		Source:         "topup",
	}); err != nil {
		log.Fatal(err)
	}

	// 2) Reserva preventiva com confirmação parcial (devolve diferença ao saldo disponível).
	hold, err := svc.Reserve(ctx, "main", 120, "job-render-42")
	if err != nil {
		log.Fatal(err)
	}
	commitEntry, err := svc.Commit(ctx, hold.ID, 80)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Commit: %d créditos | Saldo disponível: %d\n", commitEntry.Amount, commitEntry.BalanceAfter)

	// 3) Débito por metering (10 unidades * 15 créditos = 150 créditos).
	meterEntry, err := svc.MeteredDebit(ctx, "main", "llm.1k_tokens", 10, "req-chat-99")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Meter (%s): %d créditos | Saldo disponível: %d\n", meterEntry.Meter, meterEntry.Amount, meterEntry.BalanceAfter)

	// 4) Consulta de saldo e extrato.
	bal, err := svc.Balance(ctx, "main")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saldo final: disponível=%d reservado=%d total=%d\n", bal.Available, bal.Reserved, bal.Total)
}
```

---

## Referência da API

### Tipos Exportados

- **`EntryKind`**: classificação de cada lançamento do ledger.
  - `KindGrant` (`"grant"`): adição de créditos à carteira.
  - `KindDebit` (`"debit"`): dedução permanente de créditos.
  - `KindReserve` (`"reserve"`): bloqueio preventivo de saldo disponível para reservado.
  - `KindCommit` (`"commit"`): efetivação de uma reserva, devolvendo eventual sobra ao disponível.
  - `KindRelease` (`"release"`): cancelamento de uma reserva, restaurando o valor ao disponível.
  - `KindExpire` (`"expire"`): baixa automática de saldo restante em lotes expirados.

- **`HoldStatus`**: estado do ciclo de vida de uma reserva preventiva.
  - `HoldOpen` (`"open"`): reserva ativa aguardando confirmação ou liberação.
  - `HoldCommitted` (`"committed"`): reserva finalizada por `Commit`.
  - `HoldReleased` (`"released"`): reserva cancelada por `Release`.

- **`LedgerEntry`**: registro imutável do ledger.
  - `ID string`: identificador único do lançamento (`cr_<hex>` por padrão).
  - `TenantID string`: identificador do tenant proprietário.
  - `WalletID string`: identificador da carteira.
  - `ActorID string`: identificador do ator capturado via `identity.FromContext`.
  - `Kind EntryKind`: tipo do lançamento.
  - `Amount int64`: valor inteiro da operação.
  - `BalanceAfter int64`: saldo disponível resultante após o lançamento.
  - `IdempotencyKey string`: chave de idempotência associada, quando informada.
  - `Source string`: origem da operação (ex.: `"topup"`, `"promo"`, `"meter:llm.1k_tokens"`).
  - `Meter string`: identificador do medidor em operações de metering.
  - `ExpiresAt *time.Time`: data de expiração do lote em lançamentos `grant` e `expire`.
  - `Metadata map[string]string`: metadados arbitrários clonados defensivamente.
  - `CreatedAt time.Time`: instante UTC de criação.
  - `(e LedgerEntry) Clone() LedgerEntry`: retorna cópia profunda defensiva.

- **`Balance`**: saldo consolidado de uma carteira.
  - `WalletID string`: identificador da carteira.
  - `Available int64`: créditos disponíveis para débito ou nova reserva.
  - `Reserved int64`: créditos alocados em reservas abertas.
  - `Total int64`: soma de `Available + Reserved`.

- **`Hold`**: reserva preventiva de créditos.
  - `ID string`, `TenantID string`, `WalletID string`, `Amount int64`, `Status HoldStatus`, `IdempotencyKey string`, `CreatedAt time.Time`.

- **`GrantOptions`** e **`DebitOptions`**: opções de `ExpiresAt`, `IdempotencyKey`, `Source`, `Meter` e `Metadata`.

### Serviço, Metering e Armazenamento

- **`NewService(store Store, opts ...Option) *Service`**: instancia o serviço de créditos.
- **`WithClock(fn func() time.Time) Option`**: injeta relógio UTC determinístico para testes.
- **`WithIDGenerator(fn func() string) Option`**: substitui o gerador padrão de identificadores.
- **`WithRateTable(rt *RateTable) Option`**: associa uma tabela de tarifas ao serviço.
- **`Grant(ctx, walletID, amount, opts) (LedgerEntry, error)`**: credita `amount` com suporte a expiração FIFO e idempotência.
- **`Debit(ctx, walletID, amount, opts) (LedgerEntry, error)`**: debita atomicamente consumindo primeiro os lotes mais próximos de expirar.
- **`Reserve(ctx, walletID, amount, idempotencyKey) (Hold, error)`**: cria reserva preventiva idempotente.
- **`Commit(ctx, holdID, actualAmount) (LedgerEntry, error)`**: confirma o consumo real e devolve a diferença se `actualAmount < hold.Amount`.
- **`Release(ctx, holdID) error`**: libera integralmente uma reserva aberta.
- **`Balance(ctx, walletID) (Balance, error)`**: calcula o saldo atual após expirar lotes vencidos.
- **`Statement(ctx, walletID, limit, offset) ([]LedgerEntry, error)`**: retorna o extrato em ordem cronológica com paginação.
- **`NewRateTable() *RateTable`**, **`SetRate(meter, unitCost)`**, **`Rate(meter) (int64, bool)`**, **`DeleteRate(meter)`**: tabela thread-safe de tarifas inteiras por medidor.
- **`MeteredDebit(ctx, walletID, meter, units, idempotencyKey) (LedgerEntry, error)`**: calcula `units * unitCost` com proteção contra overflow e executa o débito idempotente.
- **`Store`** e **`NewMemoryStore() *MemoryStore`**: interface de persistência atômica e implementação em memória thread-safe isolada por tenant.

---

## Migrations SQL & SQLStore

O módulo embute suas migrations SQL (compatíveis com PostgreSQL e SQLite, prontas para `infra/db.Migrator`) e oferece `SQLStore` sobre `*sql.DB` puro (zero CGO):

```go
store, err := credits.NewSQLStore(db, credits.WithPostgresPlaceholders()) // omita para SQLite (?)
if err != nil {
	log.Fatal(err)
}
svc := credits.NewService(store)

// Migrations embutidas (fs.FS) prontas para infra/db.Migrator:
mfs := credits.Migrations()
_ = mfs
```

- **`Migrations() fs.FS`**: retorna os arquivos SQL embutidos em `migrations/*.sql`.
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: implementa `Store` com isolamento por `tenant_id` e valores em `BIGINT`.
- **`WithPostgresPlaceholders() SQLOption`**: converte placeholders `?` para `$1, $2, ...`.
- **`ErrNilDB`**: erro retornado quando `db == nil`.

### Erros Sentinela

- `ErrInsufficientCredits`: saldo disponível insuficiente para débito ou reserva.
- `ErrInvalidAmount`: valor zero, negativo, overflow em metering ou `actualAmount > hold.Amount`.
- `ErrHoldNotFound`: reserva inexistente no tenant atual.
- `ErrHoldClosed`: tentativa de confirmar ou liberar reserva já encerrada.
- `ErrUnknownMeter`: medidor sem tarifa configurada na `RateTable`.
- `ErrNilStore`: serviço inicializado sem `Store`.
- `ErrEmptyWalletID`: `walletID` vazio.
- `ErrEmptyHoldID`: `holdID` vazio.
- `tenant.ErrMissingTenant`: contexto sem tenant válido (fail-closed).

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


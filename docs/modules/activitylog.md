# Módulo `modules/activitylog`

O módulo `github.com/promovaweb/go-sdk/modules/activitylog` implementa uma trilha de auditoria imutável (append-only) e multi-tenant para aplicações Go, integrando `identity.FromContext` e `tenant.Require`.

## Visão Geral e Casos de Uso

Escolha `modules/activitylog` quando sua aplicação precisar de:

- **Auditoria de ações críticas**: quem executou cada operação, em qual tenant, sobre qual entidade e o que mudou (`Old` vs `New`).
- **Conformidade e rastreabilidade**: histórico append-only sem métodos de edição ou exclusão na interface `Store`.
- **Builder fluente e ergonômico**: registre eventos com poucas linhas usando `logger.Log(ctx).InLog(...).PerformedOn(...).Event(...).Write(...)`.
- **Consultas combináveis**: filtre por canal, evento, entidade, causador e janela de datas com paginação.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/activitylog
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/activitylog`
- **Go:** `1.27+`
- **Dependências internas:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

## Arquitetura e Segurança

- **Fail-closed sem tenant**: `Logger.Log(ctx).Write(...)` e `Logger.Query(ctx, q)` exigem um tenant válido no contexto via `tenant.Require(ctx)`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito no `Store`**: `MemoryStore` particiona registros por `TenantID` validado e nunca mistura resultados entre tenants.
- **Captura automática de ator**: quando `CausedBy` não é informado, `Write` lê `identity.FromContext(ctx)`. Sem ator autenticado, registra `identity.TypeAnonymous`.
- **Append-only**: a interface `Store` expõe apenas `Append` e `List`, protegendo a integridade da trilha de auditoria.
- **Imutabilidade defensiva**: `Entry.Clone()` realiza cópia profunda de `Properties`, `Old` e `New` (incluindo mapas e slices aninhados).

## Exemplos Completos de Código

### 1. Setup básico e registro de evento

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/activitylog"
)

func main() {
	logger := activitylog.NewLogger(
		activitylog.NewMemoryStore(),
		activitylog.WithDefaultLogName("app"),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	entry, err := logger.Log(ctx).
		InLog("billing").
		PerformedOn("invoice", "inv_1").
		Event("paid").
		WithProperties(map[string]any{"gateway": "stripe"}).
		WithDiff(
			map[string]any{"status": "pending"},
			map[string]any{"status": "paid"},
		).
		Write("Fatura paga")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(entry.ID, entry.LogName, entry.Event)
}
```

### 2. Consulta filtrada por janela de tempo

```go
from := time.Now().Add(-24 * time.Hour)
entries, err := logger.Query(ctx, activitylog.Query{
	LogName:     "billing",
	SubjectType: "invoice",
	SubjectID:   "inv_1",
	From:        &from,
	Limit:       50,
	Offset:      0,
})
if err != nil {
	return err
}
```

### 3. Auditoria automática com `core/identity`

```go
actor := identity.Actor{
	ID:    "usr_42",
	Type:  identity.TypeUser,
	Email: "ana@acme.com",
}
actorCtx := identity.WithActor(ctx, actor)

_, err := logger.Log(actorCtx).
	PerformedOn("contact", "cnt_9").
	Event("updated").
	Write("Telefone atualizado")
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/activitylog"
)

func setupActivityLogSQL(ctx context.Context, sqlDB *sql.DB) (*activitylog.Logger, error) {
	migrator := db.NewMigrator(sqlDB, activitylog.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := activitylog.NewSQLStore(sqlDB, activitylog.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return activitylog.NewLogger(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules activitylog --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Entry`: registro imutável com `ID`, `TenantID`, `LogName`, `Event`, `Description`, `SubjectType`, `SubjectID`, `CauserID`, `CauserType`, `Properties`, `Old`, `New`, `CreatedAt` e `Clone()`.
  - `Query`: filtros `LogName`, `Event`, `SubjectType`, `SubjectID`, `CauserID`, `From`, `To`, `Offset`, `Limit`.
  - `Store`: interface append-only (`Append`, `List`).
  - `MemoryStore`, `SQLStore`, `Logger`.
- **Opções `NewLogger(store, opts...)`:**
  - `WithDefaultLogName(name)`: define o canal padrão (padrão `"default"`).
  - `WithClock(fn)`: substitui o relógio UTC em testes.
  - `WithIDGenerator(fn)`: substitui o gerador de IDs `act_<hex>`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: usa placeholders `$1, $2, ...` para PostgreSQL.
- **Métodos do builder (`Log(ctx)`):**
  - `InLog(name)`
  - `PerformedOn(subjectType, subjectID)`
  - `Event(name)`
  - `WithProperties(props)`
  - `WithDiff(oldMap, newMap)`
  - `Write(description)`
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/activitylog && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/activitylog/README.md)
- [Código-fonte](../../modules/activitylog/)

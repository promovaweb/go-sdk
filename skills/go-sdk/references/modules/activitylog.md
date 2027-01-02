# Referência: `modules/activitylog`

Trilha de auditoria imutável (append-only) multi-tenant com builder fluente, capturando automaticamente `tenant.FromContext` e `identity.FromContext`, além de diff estruturado (`Old`/`New`) e propriedades JSON.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/activitylog
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/activitylog`
- **Dependências internas:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para registrar quem fez o quê, quando e em qual entidade, com suporte a auditoria de segurança, conformidade e rastreamento de alterações.

- **`core/identity`**: preenche `CauserID` e `CauserType` automaticamente a partir do contexto.
- **`modules/timeline`**: use `activitylog` para trilha técnica imutável e `timeline` para feed cronológico voltado ao usuário.
- **`infra/db`**: aplique `activitylog.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/activitylog"
)

func main() {
	logger := activitylog.NewLogger(
		activitylog.NewMemoryStore(),
		activitylog.WithDefaultLogName("billing"),
	)
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_9", Type: "user"})

	entry, err := logger.Log(ctx).
		InLog("billing").
		PerformedOn("invoice", "inv_100").
		Event("paid").
		WithProperties(map[string]any{"method": "pix"}).
		WithDiff(
			map[string]any{"status": "open"},
			map[string]any{"status": "paid"},
		).
		Write("Fatura paga com sucesso")
	if err != nil {
		log.Fatal(err)
	}

	entries, err := logger.Query(ctx, activitylog.Query{
		LogName:     "billing",
		SubjectType: "invoice",
		SubjectID:   "inv_100",
		Limit:       20,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(entry.ID, len(entries))
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewLogger(store Store, opts ...Option) *Logger` com `WithDefaultLogName(name string)`, `WithClock(fn func() time.Time)` e `WithIDGenerator(fn func() string)`.
- **Constante:** `DefaultLogName = "default"`.
- **`Builder` (via `logger.Log(ctx)`):**
  - `InLog(name string) *Builder`
  - `PerformedOn(subjectType, subjectID string) *Builder`
  - `Event(event string) *Builder`
  - `CausedBy(actor identity.Actor) *Builder`
  - `WithProperties(props map[string]any) *Builder`
  - `WithDiff(oldValues, newValues map[string]any) *Builder`
  - `Write(description string) (Entry, error)`
- **`Entry`:** `ID`, `TenantID`, `LogName`, `Event`, `Description`, `SubjectType`, `SubjectID`, `CauserID`, `CauserType`, `Properties`, `Old`, `New`, `CreatedAt` e `Clone()`.
- **`Query` (via `logger.Query(ctx, q)`):** `LogName`, `Event`, `SubjectType`, `SubjectID`, `CauserID`, `From`, `To`, `Limit`, `Offset`.
- **Armazenamento:** `NewMemoryStore()` (append-only, thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `activitylog.ErrNilStore`
- `activitylog.ErrEmptyDescription`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, activitylog.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := activitylog.NewSQLStore(sqlDB)
if err != nil {
	return err
}
logger := activitylog.NewLogger(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules activitylog --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/activitylog/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/activitylog.md`

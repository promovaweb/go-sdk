# Módulo `modules/kanban`

O módulo `github.com/promovaweb/go-sdk/modules/kanban` fornece quadros Kanban e pipelines de deals multi-tenant com colunas ordenadas, estágios com probabilidade, controle de limite WIP, filtros, resumo financeiro em centavos (`int64`) e movimentação atômica de cartões.

## Visão Geral e Casos de Uso

Escolha `modules/kanban` quando sua aplicação precisar de:

- **Quadros de tarefas e fluxos operacionais**: colunas ordenadas com `WIPLimit` configurável (`0` = sem limite) e reindexação automática de posições.
- **Pipelines visuais de negócios**: estágios tipados (`StageOpen`, `StageWon`, `StageLost`) com `Probability` (`0..100`) e `ValueCents int64`.
- **Forecast sem ponto flutuante**: `GetBoardSummary` calcula totais e previsão ponderada em centavos exatos (`int64`).
- **Múltiplos quadros por tenant**: gerencie roadmap, suporte, vendas e implantação no mesmo tenant com isolamento estrito.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/kanban
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/kanban`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity` e `core/tenant`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito**: quadros, colunas e cartões de um tenant nunca são visíveis nem alteráveis por outro tenant.
- **Limite WIP garantido**: criar ou mover cartões para uma coluna cheia retorna `ErrWIPLimitReached`.
- **Reindexação consistente**: inserção de colunas, remoção de cartões e `MoveCard` mantêm posições contíguas de `0` a `N-1`.
- **Valores monetários em centavos**: `ValueCents` é `int64`, evitando imprecisões de `float64`.

## Exemplos Completos de Código

### 1. Setup básico com quadro, colunas e cartão

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/kanban"
)

func main() {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Roadmap"})
	if err != nil {
		log.Fatal(err)
	}

	todo, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "A Fazer", Position: 0})
	if err != nil {
		log.Fatal(err)
	}

	doing, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Em Progresso", Position: 1, WIPLimit: 2})
	if err != nil {
		log.Fatal(err)
	}

	card, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:  board.ID,
		ColumnID: todo.ID,
		Title:    "Publicar versão",
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.MoveCard(ctx, card.ID, doing.ID, 0); err != nil {
		log.Fatal(err)
	}

	view, err := svc.GetBoardView(ctx, board.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Quadro %s com %d colunas\n", view.Board.Name, len(view.Columns))
}
```

### 2. Fechamento de deal e resumo financeiro

```go
// Marca cartão como ganho e consulta resumo em centavos
if _, err := svc.MarkWon(ctx, card.ID); err != nil {
	return err
}

summary, err := svc.GetBoardSummary(ctx, board.ID)
if err != nil {
	return err
}
_ = summary
```

### 3. Filtro de cartões por critérios

```go
cards, err := svc.FilterCards(ctx, kanban.CardFilter{
	BoardID: board.ID,
})
if err != nil {
	return err
}
_ = cards
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/kanban"
)

func setupKanbanSQL(ctx context.Context, sqlDB *sql.DB) (*kanban.Service, error) {
	migrator := db.NewMigrator(sqlDB, kanban.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := kanban.NewSQLStore(sqlDB, kanban.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return kanban.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules kanban --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Board`, `Column`, `StageKind` (`StageOpen`, `StageWon`, `StageLost`), `Card`.
  - `CardFilter`, `ColumnSummary`, `BoardSummary`, `ColumnWithCards`, `BoardView`.
  - `CreateBoardInput`, `AddColumnInput`, `CreateCardInput`, `UpdateCardInput`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithClock`, `WithIDGenerator`, `WithActorMetadata`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`.
- **Operações do `Service`:**
  - `CreateBoard`, `ListBoards`, `GetBoardView`, `GetBoardSummary`, `AddColumn`.
  - `CreateCard`, `UpdateCard`, `DeleteCard`, `MoveCard`, `FilterCards`.
  - `MarkWon`, `MarkLost`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrNotFound`
  - `ErrInvalidInput`
  - `ErrWIPLimitReached`
  - `ErrBoardMismatch`

## Testes Offline

```bash
cd modules/kanban && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/kanban/README.md)
- [Código-fonte](../../modules/kanban/)

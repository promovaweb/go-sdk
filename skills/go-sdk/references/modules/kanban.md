# Referência: `modules/kanban`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/kanban`
- **Pacote:** `kanban`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

## Quando usar

Use `modules/kanban` quando o domínio precisar de quadros Kanban multi-tenant com colunas ordenadas, limite WIP por coluna e movimentação atômica de cartões.

## Contrato principal

- `Board`: `ID`, `TenantID`, `Name`, `Description`, `CreatedAt`, `UpdatedAt`.
- `Column`: `ID`, `TenantID`, `BoardID`, `Name`, `Position`, `WIPLimit` (`0` significa sem limite).
- `Card`: `ID`, `TenantID`, `BoardID`, `ColumnID`, `Title`, `Description`, `Position`, `AssigneeID`, `Labels`, `DueAt`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- `BoardView`: `Board`, `Columns []ColumnWithCards`.
- `Store`: interface de persistência isolada por `tenantID`.
- `NewMemoryStore() *MemoryStore`: implementação thread-safe em memória.
- `NewService(store Store, opts ...Option) *Service`: aceita `WithClock`, `WithIDGenerator` e `WithActorMetadata`.

## Métodos de `Service`

Todos exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retornando `tenant.ErrMissingTenant` na ausência):

- `CreateBoard(ctx, input) (Board, error)`: cria um quadro no tenant.
- `GetBoardView(ctx, boardID) (BoardView, error)`: retorna o quadro com colunas e cartões ordenados por `Position`.
- `AddColumn(ctx, input) (Column, error)`: adiciona coluna ordenada ao quadro.
- `CreateCard(ctx, input) (Card, error)`: cria cartão na coluna respeitando `WIPLimit`.
- `UpdateCard(ctx, cardID, input) (Card, error)`: atualiza os atributos mutáveis do cartão.
- `DeleteCard(ctx, cardID) error`: remove o cartão e reindexa a coluna.
- `MoveCard(ctx, cardID, targetColumnID, targetPosition) (Card, error)`: valida quadro e tenant, aplica `WIPLimit` na coluna destino e reindexa posições de forma atômica.

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `kanban.ErrNotFound`
- `kanban.ErrInvalidInput`
- `kanban.ErrWIPLimitReached`
- `kanban.ErrBoardMismatch`

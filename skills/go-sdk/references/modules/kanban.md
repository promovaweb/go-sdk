# Referência: `modules/kanban`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/kanban`
- **Pacote:** `kanban`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

## Quando usar

Use `modules/kanban` quando o domínio precisar de quadros Kanban ou pipelines de deals multi-tenant com múltiplos quadros por tenant, colunas ordenadas com probabilidade/estágio, limite WIP, filtros de cartões, forecast ponderado em centavos (`int64`) e movimentação atômica.

## Contrato principal

- `Board`: `ID`, `TenantID`, `Name`, `Description`, `Currency` (padrão `"BRL"`), `Kind` (`BoardKindDeals`/`BoardKindTasks`), `CreatedAt`, `UpdatedAt`.
- `Column`: `ID`, `TenantID`, `BoardID`, `Name`, `Position`, `WIPLimit` (`0` = sem limite), `Probability` (`0..100`), `StageKind` (`StageOpen`, `StageWon`, `StageLost`).
- `Card`: `ID`, `TenantID`, `BoardID`, `ColumnID`, `Title`, `Description`, `Position`, `OwnerID`, `AssigneeID`, `AssigneeIDs`, `ValueCents` (`int64`), `Currency`, `ContactID`, `Labels`, `Tags`, `Priority`, `DueAt`, `LostReason`, `ClosedAt`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- `CardFilter`: `OwnerID`, `AssigneeID`, `ContactID`, `ColumnID`, `Tag`, `Query`.
- `BoardSummary` / `ColumnSummary`: `CardCount`, `TotalValueCents`, `WeightedValueCents`, `WonCount`, `WonValueCents`, `LostCount`, `LostValueCents`.
- `BoardView`: `Board`, `Columns []ColumnWithCards`.
- `Store`: interface de persistência isolada por `tenantID`.
- `NewMemoryStore() *MemoryStore`: implementação thread-safe em memória.
- `NewService(store Store, opts ...Option) *Service`: aceita `WithClock`, `WithIDGenerator` e `WithActorMetadata`.

## Métodos de `Service`

Todos exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retornando `tenant.ErrMissingTenant` na ausência):

- `CreateBoard(ctx, input) (Board, error)`: cria um quadro/pipeline no tenant.
- `ListBoards(ctx) ([]*Board, error)`: lista todos os quadros do tenant.
- `GetBoardView(ctx, boardID) (BoardView, error)`: retorna o quadro com colunas e cartões ordenados por `Position`.
- `GetBoardSummary(ctx, boardID) (*BoardSummary, error)`: calcula totais e forecast ponderado em `int64` por coluna e no quadro.
- `AddColumn(ctx, input) (Column, error)`: adiciona coluna ordenada ao quadro com `Probability` e `StageKind`.
- `CreateCard(ctx, input) (Card, error)`: cria cartão/deal na coluna respeitando `WIPLimit`.
- `UpdateCard(ctx, cardID, input) (Card, error)`: atualiza os atributos mutáveis do cartão.
- `DeleteCard(ctx, cardID) error`: remove o cartão e reindexa a coluna.
- `MoveCard(ctx, cardID, targetColumnID, targetPosition) (Card, error)`: valida quadro e tenant, aplica `WIPLimit`, atualiza `ClosedAt` em colunas `StageWon`/`StageLost` e reindexa posições de forma atômica.
- `FilterCards(ctx, boardID, filter) ([]*Card, error)`: filtra cartões do quadro por dono, responsável, contato, coluna, tag e busca textual.
- `MarkWon(ctx, cardID) (*Card, error)` e `MarkLost(ctx, cardID, reason) (*Card, error)`: encerra o deal, define `ClosedAt`/`LostReason` e move para a coluna `StageWon`/`StageLost` quando existir.

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `kanban.ErrNotFound`
- `kanban.ErrInvalidInput`
- `kanban.ErrWIPLimitReached`
- `kanban.ErrBoardMismatch`

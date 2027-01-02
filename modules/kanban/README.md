# `modules/kanban`: Quadros Kanban e Pipelines de Deals Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/kanban.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/kanban)

O módulo `modules/kanban` fornece um domínio completo para quadros Kanban e pipelines de deals multi-tenant em Go, com múltiplos quadros por tenant, colunas ordenadas com probabilidade de estágio (`StageOpen`, `StageWon`, `StageLost`), controle de limite WIP, filtros de cartões, resumo financeiro/forecast ponderado em centavos (`int64`) e movimentação atômica de cartões com reindexação consistente de posições.

Ele foi projetado com política **fail-closed** usando `tenant.FromContext(ctx)`, garantindo isolamento estrito entre tenants, cópias defensivas em leituras e escritas e uma implementação `MemoryStore` thread-safe pronta para testes offline.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/kanban
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/kanban`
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

## Exemplo Completo

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/modules/kanban"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := kanban.NewService(kanban.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{
		Name:        "Sprint 14",
		Description: "Entregas da equipe de produto",
	})
	if err != nil {
		log.Fatal(err)
	}

	todo, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:  board.ID,
		Name:     "A Fazer",
		Position: 0,
	})
	if err != nil {
		log.Fatal(err)
	}

	doing, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:  board.ID,
		Name:     "Em Progresso",
		Position: 1,
		WIPLimit: 1,
	})
	if err != nil {
		log.Fatal(err)
	}

	c1, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:    board.ID,
		ColumnID:   todo.ID,
		Title:      "Implementar checkout",
		AssigneeID: "usr_01",
		Labels:     []string{"pagamentos"},
	})
	if err != nil {
		log.Fatal(err)
	}

	c2, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:  board.ID,
		ColumnID: todo.ID,
		Title:    "Revisar webhook",
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.MoveCard(ctx, c1.ID, doing.ID, 0); err != nil {
		log.Fatal(err)
	}

	// Segunda movimentação respeita o WIPLimit=1 da coluna "Em Progresso".
	if _, err := svc.MoveCard(ctx, c2.ID, doing.ID, 0); errors.Is(err, kanban.ErrWIPLimitReached) {
		fmt.Println("Coluna Em Progresso atingiu o limite WIP.")
	}

	view, err := svc.GetBoardView(ctx, board.ID)
	if err != nil {
		log.Fatal(err)
	}
	for _, col := range view.Columns {
		fmt.Printf("Coluna %s (%d cartões)\n", col.Name, len(col.Cards))
	}
}
```

---

## Referência da API

### Tipos Principais

- **`Board`:** representa um quadro ou pipeline Kanban (`ID`, `TenantID`, `Name`, `Description`, `Currency` padrão `"BRL"`, `Kind` como `"deals"`/`"tasks"`, `CreatedAt`, `UpdatedAt`).
- **`Column`:** representa uma coluna ordenada (`ID`, `TenantID`, `BoardID`, `Name`, `Position`, `WIPLimit`, `Probability` de `0` a `100`, `StageKind` em `StageOpen`, `StageWon` ou `StageLost`).
- **`Card`:** representa um cartão ou deal (`ID`, `TenantID`, `BoardID`, `ColumnID`, `Title`, `Description`, `Position`, `OwnerID`, `AssigneeID`, `AssigneeIDs`, `ValueCents` em `int64`, `Currency`, `ContactID`, `Labels`, `Tags`, `Priority`, `DueAt`, `LostReason`, `ClosedAt`, `Metadata`, `CreatedAt`, `UpdatedAt`).
- **`CardFilter`:** filtros combináveis para `FilterCards` (`OwnerID`, `AssigneeID`, `ContactID`, `ColumnID`, `Tag`, `Query`).
- **`ColumnSummary` e `BoardSummary`:** agregações por coluna e no quadro inteiro (`CardCount`, `TotalValueCents`, `WeightedValueCents`, `WonCount`, `WonValueCents`, `LostCount`, `LostValueCents`).
- **`ColumnWithCards`:** combina `Column` com o slice ordenado `Cards`.
- **`BoardView`:** visão consolidada de leitura com `Board` e `Columns []ColumnWithCards`.
- **`Store`:** interface de persistência isolada por `TenantID`.
- **`MemoryStore`:** implementação thread-safe em memória criada com `NewMemoryStore()`.

### Construtor e Opções

- **`NewService(store Store, opts ...Option) *Service`:** cria o serviço; usa `NewMemoryStore()` quando `store` é `nil`.
- **`WithClock(func() time.Time)`:** injeta relógio determinístico para testes.
- **`WithIDGenerator(func(prefix string) string)`:** customiza a geração de IDs.
- **`WithActorMetadata()`:** grava `created_by` e `updated_by` em `Card.Metadata` quando há ator autenticado via `identity.FromContext(ctx)`.

### Operações em `Service`

Todos os métodos exigem tenant válido em `ctx` via `tenant.FromContext(ctx)`, retornando `tenant.ErrMissingTenant` quando ausente:

- **`CreateBoard(ctx, input)`:** cria um novo quadro/pipeline no tenant (moeda padrão `BRL`).
- **`ListBoards(ctx)`:** lista todos os quadros/pipelines pertencentes ao tenant atual.
- **`GetBoardView(ctx, boardID)`:** retorna o quadro com colunas e cartões ordenados por `Position`.
- **`GetBoardSummary(ctx, boardID)`:** calcula contagem de cartões, valor total (`TotalValueCents`), forecast ponderado (`WeightedValueCents = ValueCents * Probability / 100`), valor ganho (`WonValueCents`) e perdidos (`LostCount`) em `int64`.
- **`AddColumn(ctx, input)`:** adiciona coluna na posição informada com `WIPLimit`, `Probability` (0..100) e `StageKind` e reindexa as colunas do quadro.
- **`CreateCard(ctx, input)`:** cria um cartão/deal no final da coluna, herdando `Currency` do quadro quando omitida, validando pertencimento ao quadro e `WIPLimit`.
- **`UpdateCard(ctx, cardID, input)`:** atualiza os campos editáveis do cartão preservando posição e coluna.
- **`DeleteCard(ctx, cardID)`:** remove o cartão e reindexa os cartões restantes da coluna.
- **`MoveCard(ctx, cardID, targetColumnID, targetPosition)`:** move o cartão entre colunas ou dentro da mesma coluna, validando tenant, quadro, `WIPLimit`, atualizando `ClosedAt` automaticamente ao entrar/sair de `StageWon`/`StageLost` e reindexando posições de forma atômica.
- **`FilterCards(ctx, boardID, filter)`:** filtra cartões do quadro por dono, responsável, contato, coluna, tag ou busca textual.
- **`MarkWon(ctx, cardID)`:** marca o deal como ganho, preenche `ClosedAt`, limpa `LostReason` e move para a coluna `StageWon` quando existir.
- **`MarkLost(ctx, cardID, reason)`:** marca o deal como perdido com motivo, preenche `ClosedAt` e move para a coluna `StageLost` quando existir.

### Migrations SQL & SQLStore

- **`Migrations() fs.FS`:** retorna os arquivos SQL embarcados (`0001_create_kanban_tables.sql`) compatíveis com `infra/db.Migrator` (PostgreSQL e SQLite).
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`:** implementa `Store` sobre `*sql.DB` (stdlib pura, zero CGO) com isolamento estrito por `TenantID`.
- **`WithPostgresPlaceholders()`:** reescreve placeholders `?` para `$1, $2, ...` no PostgreSQL.

### Erros Sentinelas

- **`tenant.ErrMissingTenant`:** contexto sem tenant válido.
- **`ErrNotFound`:** quadro, coluna ou cartão inexistente no tenant atual.
- **`ErrInvalidInput`:** parâmetro obrigatório ausente ou inválido.
- **`ErrWIPLimitReached`:** coluna destino atingiu o limite máximo de cartões.
- **`ErrBoardMismatch`:** coluna destino pertence a outro quadro.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todos os métodos de `Service` exigem um tenant válido no `context.Context`
via `tenant.FromContext`. Quadros, colunas e cartões são isolados por
`tenantID`.

### Precisão Monetária e Limite WIP

Valores de negócios (`ValueCents`, `TotalValueCents`, `WeightedValueCents`,
`WonValueCents`) usam exclusivamente `int64` centavos. `MoveCard` valida
`WIPLimit`, pertencimento ao quadro e reindexa posições atomicamente.

---

## Testes Offline

```bash
cd modules/kanban && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules kanban --format laravel
```

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


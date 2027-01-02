# `modules/pipeline`: Funis Comerciais e Operacionais Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/pipeline.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/pipeline)

O módulo `github.com/promovaweb/go-sdk/modules/pipeline` oferece um domínio independente para funis comerciais e operacionais multi-tenant em Go, com estágios ordenados, probabilidades de conversão (0 a 100), oportunidades (`Deal`), histórico imutável de transições e métricas ponderadas calculadas exatamente em centavos (`int64`), sem uso de `float64` para valores monetários.

Todas as operações do `Service` são fail-closed: exigem um tenant válido no `context.Context` via `tenant.FromContext` e registram automaticamente o ator autenticado via `identity.FromContext` em cada transição.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/pipeline
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/pipeline`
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
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/pipeline"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := pipeline.NewService(pipeline.NewMemoryStore())

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_ana",
		Type:     identity.TypeUser,
		TenantID: "acme",
		Name:     "Ana Silva",
	})

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{
		Name:     "Vendas B2B",
		Currency: "BRL",
	})
	if err != nil {
		log.Fatal(err)
	}

	qualificacao, _ := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID:  pip.ID,
		Name:        "Qualificação",
		Position:    1,
		Probability: 25,
	})
	proposta, _ := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID:  pip.ID,
		Name:        "Proposta",
		Position:    2,
		Probability: 60,
	})

	deal, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID,
		StageID:    qualificacao.ID,
		Title:      "Plano Enterprise Anual",
		ValueCents: 1200000, // R$ 12.000,00
		Metadata:   map[string]string{"canal": "inbound"},
	})
	if err != nil {
		log.Fatal(err)
	}

	deal, err = svc.MoveStage(ctx, deal.ID, proposta.ID, "Proposta enviada ao cliente")
	if err != nil {
		log.Fatal(err)
	}

	summary, err := svc.Summary(ctx, pip.ID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"Abertos: %d | Total: %d centavos | Ponderado: %d centavos | Transições: %d\n",
		summary.OpenCount,
		summary.OpenValueCents,
		summary.WeightedValueCents,
		len(deal.History),
	)
}
```

---

## Referência da API

### Tipos Principais

- `DealStatus`: estado do ciclo de vida do deal (`StatusOpen`, `StatusWon`, `StatusLost`).
- `Pipeline`: funil multi-tenant com `ID`, `TenantID`, `Name`, `Currency` (padrão `"BRL"`) e `CreatedAt`.
- `Stage`: estágio ordenado de um funil com `ID`, `TenantID`, `PipelineID`, `Name`, `Position` e `Probability` (`0..100`).
- `Transition`: registro de movimentação ou fechamento com `FromStageID`, `ToStageID`, `ActorID`, `Note` e `MovedAt`.
- `Deal`: oportunidade com `ID`, `TenantID`, `PipelineID`, `StageID`, `Title`, `ValueCents` (`int64`), `Currency`, `Status`, `OwnerID`, `LostReason`, `ClosedAt`, `History`, `Metadata`, `CreatedAt` e `UpdatedAt`. Possui `Clone()` para cópia defensiva.
- `StageSummary`: métricas de deals abertos por estágio (`StageID`, `StageName`, `Position`, `Probability`, `OpenCount`, `OpenValueCents`, `WeightedValueCents`).
- `Summary`: consolidado do funil (`PipelineID`, `OpenCount`, `WonCount`, `LostCount`, `OpenValueCents`, `WeightedValueCents`, `WonValueCents`, `ByStage`).

### Serviço (`Service`)

- `NewService(store Store, opts ...Option) *Service`: cria o serviço (usa `NewMemoryStore()` se `store` for `nil`).
- `WithClock(fn func() time.Time)`: substitui o relógio UTC em testes.
- `WithIDGenerator(fn func(prefix string) string)`: substitui o gerador de IDs (`pip_`, `stg_`, `dl_`).
- `CreatePipeline(ctx, CreatePipelineInput) (Pipeline, error)`: cria um funil no tenant do contexto.
- `AddStage(ctx, AddStageInput) (Stage, error)`: adiciona um estágio validando posição (`>= 0`) e probabilidade (`0..100`).
- `CreateDeal(ctx, CreateDealInput) (Deal, error)`: cria um deal aberto (`ValueCents >= 0`), herdando moeda do funil e `OwnerID` do ator quando omitidos.
- `GetDeal(ctx, dealID string) (Deal, error)`: recupera um deal isolado ao tenant do contexto.
- `MoveStage(ctx, dealID, toStageID, note string) (Deal, error)`: move um deal aberto para outro estágio do mesmo funil e registra `Transition` em `History`. Retorna `ErrDealClosed` se o deal já estiver fechado.
- `Win(ctx, dealID, note string) (Deal, error)`: marca o deal como `StatusWon`, define `ClosedAt` e registra a transição. Retorna `ErrDealClosed` se já fechado.
- `Lose(ctx, dealID, reason string) (Deal, error)`: marca o deal como `StatusLost`, grava `LostReason`, define `ClosedAt` e registra a transição. Retorna `ErrDealClosed` se já fechado.
- `Summary(ctx, pipelineID string) (Summary, error)`: calcula totais e valores ponderados em aritmética inteira exata: `(ValueCents * int64(Probability)) / 100`.

### Migrations SQL & SQLStore

- `Migrations() fs.FS`: retorna os arquivos SQL embarcados (`0001_create_pipeline_tables.sql`) compatíveis com `infra/db.Migrator` (PostgreSQL e SQLite).
- `NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`: implementa `Store` sobre `*sql.DB` (stdlib pura, zero CGO) com isolamento estrito por `TenantID`.
- `WithPostgresPlaceholders()`: reescreve placeholders `?` para `$1, $2, ...` no PostgreSQL.

### Persistência (`Store` e `MemoryStore`)

- `Store`: interface de persistência isolada por `tenantID` para pipelines, estágios e deals.
- `NewMemoryStore() *MemoryStore`: implementação em memória thread-safe (`sync.RWMutex`), particionada por `TenantID` e com cópia defensiva de deals.

### Erros Sentinelas

- `ErrPipelineNotFound`: funil não encontrado no tenant.
- `ErrStageNotFound`: estágio não encontrado no tenant.
- `ErrDealNotFound`: deal não encontrado no tenant.
- `ErrDealClosed`: tentativa de mover, ganhar ou perder um deal já fechado.
- `ErrInvalidName`: nome de funil ou estágio vazio.
- `ErrInvalidTitle`: título do deal vazio.
- `ErrInvalidProbability`: probabilidade fora do intervalo `0..100`.
- `ErrInvalidValue`: valor em centavos negativo.
- `ErrInvalidPosition`: posição do estágio negativa.
- `ErrStageMismatch`: estágio não pertence ao funil do deal.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` exigem um tenant válido no `context.Context`
via `tenant.FromContext`.

### Precisão Monetária e Histórico Imutável

Todos os valores monetários são representados em `int64` centavos. O cálculo
ponderado em `Summary` usa aritmética inteira exata:
`(ValueCents * int64(Probability)) / 100`. Cada mudança de estágio ou
fechamento grava uma entrada em `Deal.History`.

---

## Testes Offline

```bash
cd modules/pipeline && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules pipeline --format laravel
```

---

## Licença

Licenciado sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


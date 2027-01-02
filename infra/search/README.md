# `infra/search`: Busca Global Unificada e Full-Text Search Multi-Tenant em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/search.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/search)

O pacote `search` (`github.com/promovaweb/go-sdk/infra/search`) entrega busca global unificada instantânea (`Ctrl+K` / Command Palette) e *Full-Text Search* multi-tenant *fail-closed* em biblioteca padrão pura do Go (`go 1.27`), construído sobre `core/tenant`, `core/identity` e `runtime/events`.

## Visão Geral

Em sistemas SaaS modulares (CRM, Helpdesk, Tarefas, Contatos, Catálogo, Base de Conhecimento, Comentários e Tabelas Dinâmicas), o usuário espera pressionar `Ctrl+K`, digitar termos com ou sem acento (ou com pequenos erros de digitação) e encontrar imediatamente qualquer registro ao qual tenha permissão de leitura, com trechos destacados e contagem por tipo de entidade.

O `infra/search` resolve esse problema sem exigir infraestrutura externa pesada desde o primeiro dia:

1. **Modelo Polimórfico (`Document`):** indexa qualquer entidade (`deal`, `ticket`, `task`, `contact`, `product`, `article`) com `Title`, `Body`, `Tags`, `Metadata`, `AllowedRoles`, `Visibility` e `UpdatedAt`.
2. **Motor BM25 PT-BR em Stdlib Pura (`MemoryIndex`):** normalização Unicode/PT-BR (remove acentos e cedilha, *case-insensitive*, tokenização limpa), ranking **BM25** com pesos por campo (`Title` > `Tags` > `Body`), *autocomplete* por prefixo e tolerância a erros de digitação (distância Levenshtein ≤ 1 para termos ≥ 5 caracteres com `Fuzzy: true`).
3. **Highlight Seguro Anti-XSS:** escapa todo HTML bruto com `html.EscapeString` antes de envolver apenas os termos casados em `<mark>...</mark>`, preservando a acentuação original do texto sem abrir brecha para `<script>` ou atributos `onerror`.
4. **Segurança *Fail-Closed* e Facetas Limpas:** isolamento obrigatório por `tenant.Require(ctx)`, checagem nativa de `AllowedRoles` integrada ao `identity.Actor` do contexto e filtro programável `AccessFilter(ctx, actor, doc)` (integrável ao `core/authz`). Documentos sem permissão jamais vazam nos `Hits` nem inflam as contagens de `Facets`.
5. **Persistência SQL Portável (`SQLIndex` + `Migrations() fs.FS`):** funciona com qualquer `*sql.DB` sem CGO (`?` para SQLite, MySQL e Cloudflare D1; `$1, $2...` para PostgreSQL via `WithPostgresPlaceholders()` ou `WithDialect(DialectPostgres)`).
6. **Auto-Indexação em Tempo Real (`EventIndexer`):** escuta tópicos e wildcards no `runtime/events.Bus` (`crm.deal.*`, `tickets.ticket.*`, `trash.item.deleted`) e mantém o índice sincronizado automaticamente a cada criação, edição ou exclusão.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/search
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/search`
- **Pacote Go:** `search`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas biblioteca padrão Go + `core/identity v0.40.0`, `core/tenant v0.40.0` e `runtime/events v0.40.0`. Zero dependências externas, zero `replace` e zero CGO.

---

## Arquitetura de Ranking BM25, Normalização PT-BR e Segurança

| Camada | Comportamento |
| --- | --- |
| **Normalização PT-BR** | `NormalizeText` e `Tokenize` convertem letras maiúsculas e removem acentos latinos/portugueses (`á, à, â, ã -> a`, `é, ê -> e`, `í -> i`, `ó, ô, õ -> o`, `ú, ü -> u`, `ç -> c`, além de marcas combinantes Unicode NFD). |
| **Pesos de Campo BM25** | `Title` (peso `5.0`) domina `Tags` (peso `2.5`), que domina `Body` (peso `1.0`), com saturação `k1 = 1.2` e normalização por comprimento médio do campo `b = 0.75`. |
| **Prefixo e Fuzzy** | Casamento exato (`1.00`), prefixo para *autocomplete* enquanto o usuário digita (`0.80`) e distância de edição Levenshtein ≤ 1 para tokens com 5 ou mais caracteres quando `Query.Fuzzy == true` (`0.65`). |
| **Highlight Anti-XSS** | `HighlightText` e `HighlightSnippet` mapeiam os offsets originais no texto, escapam cada trecho com `html.EscapeString` e envolvem apenas o token casado em `<mark>...</mark>`. |
| **Isolamento e ACL** | `tenant.Require(ctx)` rejeita chamadas sem tenant. `AllowedRoles` cruza os papéis do `identity.Actor` (e `Query.ActorRoles`), seguido por `AccessFilter(ctx, actor, doc)` antes da pontuação e das facetas. |

---

## Exemplos de Uso

### 1. Busca Global `Ctrl+K` com BM25 PT-BR, Prefixo, Fuzzy, Facetas e Highlight Anti-XSS

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/search"
)

func main() {
	svc := search.NewService(search.NewMemoryIndex())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = svc.IndexBatch(ctx, []search.Document{
		{
			EntityType: "deal",
			EntityID:   "deal_101",
			Title:      "Implantação Kubernetes Multi-Região",
			Body:       "Proposta comercial para migração dos clusters de produção.",
			Tags:       []string{"devops", "enterprise"},
		},
		{
			EntityType: "ticket",
			EntityID:   "tkt_88",
			Title:      "Dúvida sobre cobrança e faturamento <script>alert(1)</script>",
			Body:       "Cliente pediu segunda via da nota fiscal da implantação.",
			Tags:       []string{"financeiro"},
		},
	})

	// Busca sem acentos, com erro de digitação ("implantacao kubernetis") e highlight seguro.
	res, err := svc.Search(ctx, search.Query{
		Text:      "implantacao",
		Highlight: true,
		Fuzzy:     true,
		Limit:     10,
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total: %d | Facetas: %v\n", res.Total, res.Facets)
	for _, hit := range res.Hits {
		fmt.Printf("[%s/%s] score=%.2f titulo=%s\n",
			hit.Document.EntityType,
			hit.Document.EntityID,
			hit.Score,
			hit.TitleHighlight,
		)
	}
}
```

### 2. Controle de Acesso por Papéis (`AllowedRoles`) e `AccessFilter` Fino

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/search"
)

func main() {
	svc := search.NewService(
		search.NewMemoryIndex(),
		search.WithAccessFilter(func(_ context.Context, actor *identity.Actor, doc search.Document) bool {
			// Regra extra ABAC: documentos com metadata["squad"] exigem o mesmo squad no ator.
			if reqSquad := doc.Metadata["squad"]; reqSquad != "" {
				return actor != nil && actor.Metadata["squad"] == reqSquad
			}
			return true
		}),
	)

	baseCtx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.IndexDocument(baseCtx, search.Document{
		EntityType:   "knowledge",
		EntityID:     "kb_fin_2027",
		Title:        "Planejamento Orçamentário Confidencial 2027",
		Body:         "Metas de margem bruta e expansão internacional.",
		AllowedRoles: []string{"finance_manager", "cfo"},
		Metadata:     map[string]string{"squad": "board"},
	})

	// Usuário autenticado com papel CFO e squad "board" enxerga o documento.
	cfoCtx := identity.WithActor(baseCtx, identity.Actor{
		ID:       "usr_cfo",
		Type:     identity.TypeUser,
		Roles:    []string{"cfo"},
		Metadata: map[string]string{"squad": "board"},
	})

	res, err := svc.Search(cfoCtx, search.Query{Text: "orcamentario"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Resultados autorizados para CFO: %d\n", res.Total)
}
```

### 3. Auto-Indexação em Tempo Real via `runtime/events` (`EventIndexer`)

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/search"
	"github.com/promovaweb/go-sdk/runtime/events"
)

type TicketEvent struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Message string   `json:"message"`
	Tags    []string `json:"tags"`
}

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := search.NewService(search.NewMemoryIndex())
	indexer := search.NewEventIndexer(svc)
	defer indexer.Close()

	indexer.RegisterEventMapper("tickets.ticket.*", func(_ context.Context, ev events.Event) (search.EventAction, error) {
		var p TicketEvent
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return search.IgnoreAction(), err
		}
		if ev.Topic == "tickets.ticket.deleted" {
			return search.DeleteEntityAction("ticket", p.ID), nil
		}
		return search.UpsertAction(search.Document{
			EntityType: "ticket",
			EntityID:   p.ID,
			Title:      p.Subject,
			Body:       p.Message,
			Tags:       p.Tags,
		}), nil
	})

	if err := indexer.Attach(bus, "acme"); err != nil {
		panic(err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_, _ = bus.Publish(ctx, "tickets.ticket.created", TicketEvent{
		ID:      "tkt_500",
		Subject: "Integração WhatsApp via Orkesio",
		Message: "Configurar webhook de recebimento de mensagens.",
		Tags:    []string{"whatsapp", "webhook"},
	})

	time.Sleep(25 * time.Millisecond)

	res, _ := svc.Search(ctx, search.Query{Text: "orkesio whatsapp"})
	fmt.Printf("Tickets auto-indexados encontrados: %d\n", res.Total)
}
```

### 4. Persistência Portável com `SQLIndex` e `Migrations()`

```go
package main

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/search"
)

func bootstrapSearchSQL(ctx context.Context, db *sql.DB) (*search.Service, error) {
	ddl, err := fs.ReadFile(search.Migrations(), "0001_create_search_tables.sql")
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, string(ddl)); err != nil {
		return nil, err
	}

	// Use search.WithPostgresPlaceholders() ou search.WithDialect(search.DialectPostgres) no PostgreSQL.
	// Para SQLite, MySQL ou Cloudflare D1, o padrão (?) já está pronto.
	sqlIdx, err := search.NewSQLIndex(
		db,
		search.WithDialect(search.DialectPostgres),
		search.WithPostgresPlaceholders(),
	)
	if err != nil {
		return nil, err
	}

	svc := search.NewService(sqlIdx)
	tenantCtx := tenant.MustWithTenant(ctx, "acme")
	_, err = svc.IndexDocument(tenantCtx, search.Document{
		EntityType: "contact",
		EntityID:   "cnt_1",
		Title:      "Mariana Albuquerque",
		Body:       "Diretora de Operações em São Paulo",
		Tags:       []string{"cliente", "sp"},
	})
	return svc, err
}
```

---

## Migrations SQL Embutidas (`Migrations() fs.FS`)

O pacote embute `migrations/0001_create_search_tables.sql` via `//go:embed migrations/*.sql`:

- Tabela `search_documents` com chave primária composta `(tenant_id, id)`.
- Índice único `idx_search_documents_tenant_entity` sobre `(tenant_id, entity_type, entity_id)` garantindo unicidade polimórfica por entidade dentro do tenant.
- Índice `idx_search_documents_tenant_type_updated` sobre `(tenant_id, entity_type, updated_at DESC)`.
- Coluna `normalized_text` pré-computada com `NormalizeText` para pré-filtragem SQL rápida em consultas exatas e por prefixo antes do ranqueamento BM25.

---

## Referência Rápida da API

- **Tipos Principais:** `Document`, `Query`, `Hit`, `SearchResult`, `AccessFilter`, `Index`.
- **Serviço Multi-Tenant:**
  - `NewService(index Index, opts ...Option) *Service` (`WithAccessFilter`, `WithClock`)
  - `IndexDocument(ctx, doc) (Document, error)` / `Upsert(ctx, doc) error` / `IndexBatch(ctx, docs) error`
  - `Delete(ctx, id) error` / `DeleteByEntity(ctx, entityType, entityID) error`
  - `Search(ctx, query) (SearchResult, error)`
- **Índices:**
  - `NewMemoryIndex() *MemoryIndex`
  - `NewSQLIndex(db *sql.DB, opts ...SQLOption) (*SQLIndex, error)` (`WithPostgresPlaceholders()`, `WithDialect(...)`)
  - `Migrations() fs.FS`
- **Auto-Indexação (`runtime/events`):**
  - `NewEventIndexer(service *Service, opts ...EventIndexerOption) *EventIndexer`
  - `RegisterEventMapper(topic string, mapper EventMapperFunc)`
  - `Attach(bus *events.Bus, tenantIDs ...string) error` / `AttachTenant(ctx, bus) error` / `HandleEvent(ctx, ev) error` / `Close()`
  - Helpers de ação: `UpsertAction(doc)`, `DeleteEntityAction(entityType, entityID)`, `DeleteIDAction(id)`, `IgnoreAction()`
- **Utilitários de Texto e Highlight:**
  - `NormalizeText(s string) string`, `Tokenize(s string) []string`
  - `HighlightText(text string, queryTokens []string, fuzzy bool) string`
  - `HighlightSnippet(body string, queryTokens []string, fuzzy bool, maxRunes int) string`
- **Erros Sentinela:** `ErrNotFound`, `ErrInvalidDocument`, `ErrNilDB` (além de `tenant.ErrMissingTenant` quando o contexto não possui tenant válido).

---

## Testes Offline

```bash
go vet ./...
go test -race -v ./...
```

Toda a suíte roda 100% offline, sem CGO e sem rede, validando normalização PT-BR sem acentos, pesos BM25 (`Title` > `Tags` > `Body`), *autocomplete* por prefixo, *fuzzy* Levenshtein ≤ 1, *highlighting* anti-XSS com `<script>` escapado, facetas por `EntityType`, `AllowedRoles` + `AccessFilter`, `EventIndexer` integrado ao `runtime/events.Bus`, `Migrations() fs.FS`, `SQLIndex` nos modos `?` e `$1`, isolamento multi-tenant *fail-closed* e execução concorrente sob `-race`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

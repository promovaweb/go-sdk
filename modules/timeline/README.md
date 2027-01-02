# `modules/timeline`

O módulo `modules/timeline` fornece feeds cronológicos de eventos, notas e interações por entidade com isolamento multi-tenant para aplicações Go (como CRM, chamados, projetos e prontuários).

Ele exige tenant válido no `context.Context` via `tenant.FromContext` (comportamento fail-closed) e captura automaticamente o ator em execução via `identity.FromContext`.

---

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/timeline
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/timeline`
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
	"github.com/promovaweb/go-sdk/modules/timeline"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := timeline.NewService(timeline.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "usr_01",
		Type: identity.TypeUser,
	})

	item, err := svc.Append(ctx, timeline.Item{
		SubjectType: "ticket",
		SubjectID:   "tkt_42",
		Kind:        "note",
		Title:       "Contato realizado",
		Body:        "Cliente confirmou o recebimento da proposta.",
		Metadata:    map[string]any{"channel": "whatsapp"},
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.Pin(ctx, item.ID); err != nil {
		log.Fatal(err)
	}

	feed, err := svc.List(ctx, timeline.ListOptions{
		SubjectType: "ticket",
		SubjectID:   "tkt_42",
		PinnedFirst: true,
		Limit:       20,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range feed {
		fmt.Printf("[%s] %s (pinned=%v, actor=%s)\n", entry.Kind, entry.Title, entry.Pinned, entry.ActorID)
	}
}
```

---

## Referência da API

### Tipos Exportados

- **`Item`**
  - `ID string`: identificador único do item (gerado automaticamente no formato `tl_<hex>` quando omitido).
  - `TenantID string`: identificador do tenant proprietário (preenchido pelo `Service` a partir do contexto).
  - `SubjectType string`: tipo da entidade associada (ex.: `"ticket"`, `"deal"`, `"project"`).
  - `SubjectID string`: identificador da entidade associada.
  - `Kind string`: categoria do evento (ex.: `"note"`, `"call"`, `"email"`, `"status_change"`).
  - `Title string`: título resumido do evento.
  - `Body string`: conteúdo detalhado opcional.
  - `ActorID string`: identificador do ator que gerou o item.
  - `ActorType identity.ActorType`: categoria do ator (`user`, `service`, `agent`, `system`, `anonymous`).
  - `Pinned bool`: indica se o item está fixado no topo do feed.
  - `Archived bool`: indica se o item está arquivado.
  - `Metadata map[string]any`: metadados arbitrários clonados defensivamente.
  - `OccurredAt time.Time`: instante em que o evento ocorreu (UTC).
  - `CreatedAt time.Time`: instante em que o registro foi criado (UTC).
  - `(i Item) Clone() Item`: retorna cópia profunda com clonagem defensiva de `Metadata`.

- **`ListOptions`**
  - `SubjectType string`: filtra por tipo de entidade.
  - `SubjectID string`: filtra por identificador da entidade.
  - `Kinds []string`: filtra por lista de categorias permitidas.
  - `IncludeArchived bool`: inclui itens arquivados quando `true` (padrão `false`).
  - `PinnedFirst bool`: ordena itens fixados antes dos demais mantendo ordem cronológica decrescente em cada grupo.
  - `Before *time.Time`: retorna apenas itens com `OccurredAt` anterior ao instante informado.
  - `After *time.Time`: retorna apenas itens com `OccurredAt` posterior ao instante informado.
  - `Limit int`: limita a quantidade máxima de itens retornados.

### Armazenamento (`Store` e `MemoryStore`)

- **`Store`**: interface de persistência com os métodos `Append`, `Get`, `List`, `Update` e `Delete`.
- **`NewMemoryStore() *MemoryStore`**: implementação em memória, thread-safe (`sync.RWMutex`) e isolada por `TenantID`.

### Migrations SQL & SQLStore

- **`Migrations() fs.FS`**: retorna os arquivos SQL embarcados (`0001_create_timeline_tables.sql`) compatíveis com `infra/db.Migrator` (PostgreSQL e SQLite).
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: implementação de `Store` sobre `*sql.DB` em stdlib pura (zero CGO), com isolamento por `TenantID`.
- **`WithPostgresPlaceholders() SQLOption`**: reescreve placeholders `?` para `$1, $2, ...` quando usado com PostgreSQL.

### Serviço (`Service` e `Option`)

- **`NewService(store Store, opts ...Option) *Service`**: cria o serviço de timeline.
- **`WithClock(fn func() time.Time) Option`**: substitui o relógio UTC (útil em testes determinísticos).
- **`WithIDGenerator(fn func() string) Option`**: substitui o gerador padrão de IDs.
- **`Append(ctx, item) (Item, error)`**: valida, preenche `TenantID`, `ActorID`/`ActorType`, `CreatedAt`/`OccurredAt` e persiste o item.
- **`Get(ctx, id) (Item, error)`**: busca um item pelo ID dentro do tenant do contexto.
- **`List(ctx, opts) ([]Item, error)`**: lista itens do tenant aplicando filtros e ordenação.
- **`Pin(ctx, id) (Item, error)`**: marca o item como fixado.
- **`Unpin(ctx, id) (Item, error)`**: remove a marcação de fixado do item.
- **`Archive(ctx, id) (Item, error)`**: marca o item como arquivado.
- **`Delete(ctx, id) error`**: remove permanentemente o item do tenant.

### Erros Sentinela

- `ErrNilStore`: `Service` criado sem `Store`.
- `ErrNotFound`: item não encontrado no tenant atual.
- `ErrDuplicateID`: já existe item com o mesmo `ID` no tenant.
- `ErrEmptyID`: `ID` vazio em operações de leitura, atualização ou exclusão.
- `ErrEmptySubject`: `SubjectType` ou `SubjectID` ausentes em `Append`.
- `ErrEmptyKind`: `Kind` ausente em `Append`.
- `ErrEmptyTitle`: `Title` ausente em `Append`.
- `tenant.ErrMissingTenant`: contexto sem tenant válido (fail-closed).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` exigem um tenant válido no `context.Context`
via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.

### Ordenação e Clonagem Defensiva

`ListOptions.PinnedFirst` mantém itens fixados no topo preservando ordem
cronológica decrescente em cada grupo. `Item.Clone()` copia `Metadata`
defensivamente em leituras e escritas.

---

## Testes Offline

```bash
cd modules/timeline && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules timeline --format laravel
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


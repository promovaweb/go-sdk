# `modules/comments`: Comentários Polimórficos Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/comments.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/comments)

O módulo `modules/comments` oferece um motor completo de comentários polimórficos multi-tenant, com renderização Markdown segura anti-XSS em stdlib pura, threads com rastreamento de `ParentID`/`RootID` e `ReplyCount`, extração de menções `@usuario`, reações idempotentes, histórico de edições (`EditHistory`), exclusão lógica (`SoftDelete`) preservando threads, anexos de mídia com `AttachmentUploader`, migrações SQL embarcadas (`Migrations() fs.FS`) e persistência em memória (`MemoryStore`) ou SQL (`SQLStore` sobre `*sql.DB`, zero CGO).

Todas as operações de `Service` são fail-closed em relação ao tenant: sem um identificador válido no `context.Context` via `tenant.Require`, o serviço retorna `tenant.ErrMissingTenant`.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/comments
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/comments`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `core/identity`, `core/tenant` e `runtime/events`

---

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/comments"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := comments.NewService(
		comments.NewMemoryStore(),
		comments.WithEventBus(bus),
		comments.WithMaxAttachmentBytes(10*1024*1024),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "user-1",
		Type: identity.TypeUser,
		Name: "Ana",
	})

	root, err := svc.Create(ctx, comments.CreateInput{
		Target: comments.Target{Type: "task", ID: "task-42"},
		Body:   "Olá @carlos, revise o **relatório**!",
	})
	if err != nil {
		log.Fatal(err)
	}

	reply, err := svc.Reply(ctx, root.ID, comments.CreateInput{
		Body: "Revisado e aprovado!",
	})
	if err != nil {
		log.Fatal(err)
	}

	_, _ = svc.AddReaction(ctx, root.ID, "👍", "user-2")
	_, _ = svc.Resolve(ctx, root.ID)

	fmt.Println("Root:", root.ID, "HTML:", root.BodyHTML)
	fmt.Println("Reply:", reply.ID, "Parent:", reply.ParentID)
}
```

---

## Referência da API

### Tipos Principais

- `Target`: entidade polimórfica alvo (`Type`, `ID`).
- `Attachment` e `AttachmentKind`: anexos de mídia (`image`, `audio`, `video`, `document`) com `ByteSize`, `StorageKey`, `URL`, `Width`, `Height`, `DurationSec` e `ChecksumSHA256`.
- `AttachmentUploader`: interface plugável para persistência de uploads (`Upload(ctx, tenantID, AttachmentUpload) (Attachment, error)`).
- `Comment`: inclui `ID`, `TenantID`, `Target`, `ParentID`, `RootID`, `AuthorID`, `AuthorName`, `BodyMarkdown`, `BodyHTML`, `Attachments`, `Mentions`, `Reactions`, `Internal`, `Pinned`, `Resolved`, `EditHistory`, `ReplyCount`, `DeletedAt`, `CreatedAt`, `UpdatedAt`.
- `EditRecord`, `ReactionSummary` e `Filter`.

### Markdown Seguro e Menções

- `RenderMarkdownHTML(md string) string`: escapa HTML cru (bloqueia `<script>` e atributos inline), suporta headings, `**bold**`, `*italic*`, `~~strike~~`, inline code, blocos cercados, blockquotes, listas, links seguros (bloqueando `javascript:`, `data:` e `vbscript:`) e imagens.
- `ExtractMentions(md string) []string`: extrai menções `@usuario` únicas ignorando e-mails e blocos de código.

### Serviço e Eventos

- Opções de `NewService`: `WithEventBus`, `WithUploader`, `WithMaxAttachmentBytes`, `WithClock`, `WithIDGenerator`.
- Operações: `Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`, `AddReaction`, `RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.
- Tópicos no `runtime/events.Bus`: `comment.created`, `comment.updated`, `comment.deleted`, `comment.mentioned`, `comment.reaction.changed` e `comment.resolved`.

### Persistência e Migrações

- `Store`: contrato de persistência isolado por `tenantID`.
- `MemoryStore`: implementação thread-safe em memória para testes offline.
- `SQLStore`: implementação sobre `*sql.DB` (zero CGO), com suporte opcional a placeholders PostgreSQL via `WithPostgresPlaceholders()`.
- `Migrations() fs.FS`: retorna os arquivos SQL embarcados (`0001_create_comments_tables.sql`) compatíveis com `infra/db.Migrator`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

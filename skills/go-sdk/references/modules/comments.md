# Referência: `modules/comments`

Motor de comentários polimórficos multi-tenant fail-closed para qualquer entidade (`Target{Type, ID}`), com Markdown seguro anti-XSS em stdlib pura, threads, menções `@usuario`, reações idempotentes, histórico de edições, anexos de mídia e migrações SQL embarcadas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/comments
```

- **Pacote:** `comments`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para discussões em chamados, tarefas, artigos, faturas, cards de Kanban ou documentos.

- **`modules/medialibrary`**: implemente `AttachmentUploader` sobre `medialibrary.Service` para anexos de mídia.
- **`runtime/events`**: escute `comment.mentioned` e `comment.created` para disparar notificações.
- **`modules/tickets` / `modules/kanban`**: associe via `Target{Type: "ticket", ID: id}`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/comments"
)

func main() {
	svc := comments.NewService(comments.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	c, err := svc.Create(ctx, comments.CreateInput{
		Target: comments.Target{Type: "ticket", ID: "tkt_1"},
		Body:   "Revisar com @ana antes de enviar ao cliente.",
	})
	if err != nil {
		log.Fatal(err)
	}

	reply, err := svc.Reply(ctx, c.ID, comments.CreateInput{
		Body: "Revisado e aprovado!",
	})
	if err != nil {
		log.Fatal(err)
	}

	_ = svc.AddReaction(ctx, reply.ID, "👍")
	_, err = svc.Resolve(ctx, c.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(c.ID, comments.ExtractMentions(c.Body))
}
```

## Principais tipos, opções e métodos

- **Alvo e anexos:**
  - `Target`: `{Type, ID}` (validado em `Create`).
  - `AttachmentKind`: `image`, `audio`, `video`, `document`.
  - `Attachment`: `ByteSize`, `StorageKey`, `URL`, `Width`, `Height`, `DurationSec`, `ChecksumSHA256`.
  - `AttachmentUploader`: `Upload(ctx, tenantID, AttachmentUpload) (Attachment, error)`.
- **Entidade e filtros:**
  - `Comment`: `ID`, `TenantID`, `Target`, `ParentID`, `RootID`, `AuthorID`, `AuthorName`, `BodyMarkdown`, `BodyHTML`, `Attachments`, `Mentions`, `Reactions`, `Internal`, `Pinned`, `Resolved`, `EditHistory`, `ReplyCount`, `DeletedAt`, `CreatedAt`, `UpdatedAt`.
  - `Filter`: `Target`, `ParentID`, `RootID`, `AuthorID`, `IncludeInternal`, `IncludeDeleted`, `OnlyPinned`, `Resolved`, `Limit`, `Offset`.
  - `CreateInput`, `EditInput`, `EditRecord`, `ReactionSummary`, `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções `Service`:** `WithEventBus`, `WithUploader`, `WithMaxAttachmentBytes`, `WithClock`, `WithIDGenerator`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders`.
- **Funções utilitárias:** `RenderMarkdownHTML`, `ExtractMentions`, `NewMemoryStore`, `NewService`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - CRUD e threads: `Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`.
  - Reações e estado: `AddReaction`, `RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.

## Eventos (`runtime/events.Bus`)

- `comment.created`
- `comment.updated`
- `comment.deleted`
- `comment.mentioned`
- `comment.reaction.changed`
- `comment.resolved`

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrParentNotFound`, `ErrInvalidTarget`, `ErrInvalidComment`
- `ErrInvalidReaction`, `ErrInvalidAttachment`, `ErrAttachmentTooLarge`
- `ErrCommentDeleted`, `ErrUploaderRequired`, `ErrNilDB`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, comments.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := comments.NewSQLStore(sqlDB, comments.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := comments.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules comments --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/comments/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/comments.md

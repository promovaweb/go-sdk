# Referência: `modules/comments`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/comments`
- **Pacote:** `comments`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar

Use `modules/comments` para comentários polimórficos multi-tenant em qualquer entidade (`Target{Type, ID}`), com Markdown seguro anti-XSS, threads, menções `@usuario`, reações idempotentes, histórico de edições, anexos de mídia, migrações embarcadas e persistência em memória ou `*sql.DB`.

## Contrato principal

- `Target`: `{Type, ID}` (validado em `Create`).
- `Attachment` / `AttachmentKind`: `image`, `audio`, `video`, `document`, com `ByteSize`, `StorageKey`, `URL`, `Width`, `Height`, `DurationSec`, `ChecksumSHA256`.
- `AttachmentUploader`: `Upload(ctx, tenantID, AttachmentUpload) (Attachment, error)`.
- `Comment`: `ID`, `TenantID`, `Target`, `ParentID`, `RootID`, `AuthorID`, `AuthorName`, `BodyMarkdown`, `BodyHTML`, `Attachments`, `Mentions`, `Reactions`, `Internal`, `Pinned`, `Resolved`, `EditHistory`, `ReplyCount`, `DeletedAt`, `CreatedAt`, `UpdatedAt`.
- `Filter`: `Target`, `ParentID`, `RootID`, `AuthorID`, `IncludeInternal`, `IncludeDeleted`, `OnlyPinned`, `Resolved`, `Limit`, `Offset`.
- `NewService(store Store, opts ...Option)`: `WithEventBus`, `WithUploader`, `WithMaxAttachmentBytes`, `WithClock`, `WithIDGenerator`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption)`: `WithPostgresPlaceholders`.
- `Migrations() fs.FS`: SQL embarcado (`0001_create_comments_tables.sql`) compatível com `infra/db.Migrator`.

## Métodos de `Service` e Funções

Todos os métodos de `Service` são fail-closed em `tenant.Require(ctx)`:

- **CRUD e Threads:** `Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`.
- **Reações e Estado:** `AddReaction`, `RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.
- **Markdown e Menções:** `RenderMarkdownHTML`, `ExtractMentions`.

## Tópicos no `runtime/events.Bus`

- `comment.created`
- `comment.updated`
- `comment.deleted`
- `comment.mentioned`
- `comment.reaction.changed`
- `comment.resolved`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrParentNotFound`, `ErrInvalidTarget`, `ErrInvalidComment`
- `ErrInvalidReaction`, `ErrInvalidAttachment`, `ErrAttachmentTooLarge`
- `ErrCommentDeleted`, `ErrUploaderRequired`, `ErrNilDB`

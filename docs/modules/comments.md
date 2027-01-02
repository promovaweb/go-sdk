# Módulo `modules/comments`

O módulo `github.com/promovaweb/go-sdk/modules/comments` fornece um motor de comentários polimórficos multi-tenant fail-closed com Markdown seguro anti-XSS, threads, menções `@usuario`, reações idempotentes, histórico de edições, anexos de mídia, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/comments
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/comments`
- **Go:** `1.27+`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

---

## Visão Geral

O módulo desacopla as regras de comentários da persistência por meio da interface `Store`, oferecendo `MemoryStore` thread-safe para testes offline e `SQLStore` sobre `*sql.DB` (zero CGO), além de `Migrations() fs.FS` compatível com `infra/db.Migrator`.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.Require`.
- **Markdown anti-XSS em stdlib pura:** `RenderMarkdownHTML` escapa HTML cru e bloqueia esquemas perigosos (`javascript:`, `data:`, `vbscript:`) em links e imagens.
- **Threads e `SoftDelete`:** `Reply` rastreia `ParentID`, `RootID` e `ReplyCount`; `SoftDelete` marca `DeletedAt` preservando a árvore de respostas.
- **Menções, reações e histórico:** `ExtractMentions` extrai `@usuario` únicos, `AddReaction`/`RemoveReaction` são idempotentes e `Edit` grava versões anteriores em `EditHistory`.
- **Anexos de mídia:** suporte a `Attachment` (`image`, `audio`, `video`, `document`), `AttachmentUploader` plugável e limite configurável via `WithMaxAttachmentBytes`.

---

## Referência Rápida

- **Tipos:** `Target`, `Attachment`, `AttachmentKind`, `AttachmentUpload`, `AttachmentUploader`, `Comment`, `EditRecord`, `ReactionSummary`, `Filter`, `CreateInput`, `EditInput`, `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:** `WithEventBus`, `WithUploader`, `WithMaxAttachmentBytes`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Funções:** `RenderMarkdownHTML`, `ExtractMentions`, `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:** `Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`, `AddReaction`, `RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.
- **Tópicos no `runtime/events.Bus`:** `comment.created`, `comment.updated`, `comment.deleted`, `comment.mentioned`, `comment.reaction.changed`, `comment.resolved`.

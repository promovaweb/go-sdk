# Módulo `modules/comments`

O módulo `github.com/promovaweb/go-sdk/modules/comments` fornece um motor de comentários polimórficos multi-tenant fail-closed com Markdown seguro anti-XSS, threads, menções `@usuario`, reações idempotentes, histórico de edições, anexos de mídia, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Visão Geral e Casos de Uso

Escolha `modules/comments` quando sua aplicação precisar de:

- **Discussões em qualquer entidade**: associe comentários a tarefas, artigos, faturas, chamados ou documentos via `Target`.
- **Threads e resolução**: responda comentários com `Reply` (`ParentID`, `RootID`, `ReplyCount`), fixe (`Pin`/`Unpin`) e resolva/reabra (`Resolve`/`Reopen`).
- **Markdown seguro nativo**: `RenderMarkdownHTML` escapa HTML cru e bloqueia esquemas perigosos (`javascript:`, `data:`, `vbscript:`).
- **Colaboração rica**: menções `@usuario`, reações idempotentes, histórico de edições e anexos de mídia (`image`, `audio`, `video`, `document`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/comments
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/comments`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **Proteção XSS em stdlib pura**: `RenderMarkdownHTML` sanitiza HTML e URLs sem dependências externas.
- **Soft delete não destrutivo**: `SoftDelete` marca `DeletedAt` preservando a estrutura da árvore de respostas.
- **Limite de anexos configurável**: `WithMaxAttachmentBytes` evita uploads excessivos.

## Exemplos Completos de Código

### 1. Setup básico e criação de comentário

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

	fmt.Println(c.ID, comments.ExtractMentions(c.Body))
}
```

### 2. Resposta em thread, reação e resolução

```go
reply, err := svc.Reply(ctx, c.ID, comments.CreateInput{
	Body: "Revisado e aprovado!",
})
if err != nil {
	return err
}

_ = svc.AddReaction(ctx, reply.ID, "👍")
_, err = svc.Resolve(ctx, c.ID)
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/comments"
)

func setupCommentsSQL(ctx context.Context, sqlDB *sql.DB) (*comments.Service, error) {
	migrator := db.NewMigrator(sqlDB, comments.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := comments.NewSQLStore(sqlDB, comments.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return comments.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules comments --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Target`, `Attachment`, `AttachmentKind`, `AttachmentUpload`, `AttachmentUploader`.
  - `Comment`, `EditRecord`, `ReactionSummary`, `Filter`, `CreateInput`, `EditInput`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithEventBus`, `WithUploader`, `WithMaxAttachmentBytes`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Funções utilitárias:**
  - `RenderMarkdownHTML`, `ExtractMentions`, `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:**
  - `Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`, `AddReaction`, `RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `comment.created`
  - `comment.updated`
  - `comment.deleted`
  - `comment.mentioned`
  - `comment.reaction.changed`
  - `comment.resolved`

## Testes Offline

```bash
cd modules/comments && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/comments/README.md)
- [Código-fonte](../../modules/comments/)

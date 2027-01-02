# `modules/comments`: Comentários Polimórficos Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/comments.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/comments)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O módulo `modules/comments` oferece um motor completo de comentários
polimórficos multi-tenant em Go puro. Inclui renderização Markdown segura
anti-XSS em stdlib pura, threads com rastreamento de `ParentID`/`RootID` e
`ReplyCount`, extração de menções `@usuario`, reações idempotentes, histórico
de edições (`EditHistory`), exclusão lógica (`SoftDelete`) preservando threads,
anexos de mídia com `AttachmentUploader`, migrações SQL embarcadas e
persistência em memória ou `*sql.DB` (zero CGO).

Use este módulo quando sua aplicação precisar de:

- Discussões encadeadas anexadas a qualquer entidade (`task`, `deal`, `post`, etc.).
- Renderização Markdown segura sem risco de XSS em comentários de usuários.
- Notificações por menção `@usuario` via `runtime/events.Bus`.
- Resolução, fixação (`Pin`) e histórico auditável de edições.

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

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/comments
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/comments`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` são fail-closed: sem um identificador de
tenant válido no `context.Context` via `tenant.Require`, o serviço retorna
`tenant.ErrMissingTenant`.

### Markdown Seguro Anti-XSS

`RenderMarkdownHTML(md)` escapa HTML cru (bloqueando `<script>` e atributos
inline), suporta headings, `**bold**`, `*italic*`, `~~strike~~`, inline code,
blocos cercados, blockquotes, listas e links seguros (bloqueando `javascript:`,
`data:` e `vbscript:`).

### Menções e Threads

`ExtractMentions(md)` extrai menções `@usuario` únicas ignorando e-mails e
blocos de código. Respostas criadas via `Reply` mantêm `ParentID` e `RootID`
atualizando o `ReplyCount` de forma consistente.

### Arquitetura do Pacote

```text
modules/comments/
  types.go       -> Comment, Target, Attachment, Filter, payloads, erros
  markdown.go    -> RenderMarkdownHTML e ExtractMentions
  service.go     -> Service, opções With*, threads, reações, resolução
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go  -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Thread com Menção, Reação e Resolução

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

### 2. Edição com Histórico e Exclusão Lógica

```go
// Edição preserva o texto anterior em EditHistory
updated, err := svc.Edit(ctx, root.ID, comments.EditInput{
	Body: "Olá @carlos, revise o **relatório final**!",
})
if err != nil {
	return err
}
fmt.Println("Revisões:", len(updated.EditHistory))

// Exclusão lógica preserva a estrutura da thread
_, err = svc.SoftDelete(ctx, reply.ID)
```

### 3. Reação ao Evento de Menção via `runtime/events`

```go
bus.Subscribe(comments.TopicCommentMentioned, func(ctx context.Context, ev events.Event) {
	p, ok := ev.Payload.(comments.MentionEventPayload)
	if ok {
		log.Printf("Menções %v no comentário %s", p.Mentions, p.CommentID)
	}
})
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(comments.Migrations()); err != nil {
	return err
}
store, err := comments.NewSQLStore(
	database,
	comments.WithPostgresPlaceholders(),
)
if err != nil {
	return err
}
svc := comments.NewService(store)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules comments --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio. |
| `WithUploader(u AttachmentUploader)` | Habilita upload de anexos de mídia. |
| `WithMaxAttachmentBytes(n int64)` | Define o tamanho máximo por anexo. |
| `WithClock(fn func() time.Time)` | Substitui o relógio em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Métodos de `Service`

`Create`, `Reply`, `Get`, `List`, `Edit`, `SoftDelete`, `AddReaction`,
`RemoveReaction`, `Pin`, `Unpin`, `Resolve`, `Reopen`.

### Eventos Publicados (`runtime/events`)

| Constante | Tópico |
| --- | --- |
| `TopicCommentCreated` | `comment.created` |
| `TopicCommentUpdated` | `comment.updated` |
| `TopicCommentDeleted` | `comment.deleted` |
| `TopicCommentMentioned` | `comment.mentioned` |
| `TopicCommentReactionChanged` | `comment.reaction.changed` |
| `TopicCommentResolved` | `comment.resolved` |

### Erros Sentinela

| Erro | Significado |
| --- | --- |
| `ErrNotFound` | Comentário não encontrado. |
| `ErrParentNotFound` | Comentário pai não encontrado. |
| `ErrInvalidTarget` | Alvo polimórfico inválido. |
| `ErrInvalidComment` | Corpo ou campos inválidos. |
| `ErrInvalidReaction` | Emoji ou usuário inválido. |
| `ErrInvalidAttachment` | Metadados de anexo inválidos. |
| `ErrAttachmentTooLarge` | Anexo excede o limite configurado. |
| `ErrCommentDeleted` | Operação em comentário removido. |
| `ErrUploaderRequired` | Upload sem `AttachmentUploader`. |
| `ErrNilDB` | `*sql.DB` nulo em `NewSQLStore`. |

---

## Testes Offline

```bash
cd modules/comments && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.

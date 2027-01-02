# Usar `notify`

O módulo `github.com/promovaweb/go-sdk/infra/notify` oferece roteamento desacoplado de notificações multi-canal com persistência in-app (sino de notificações) usando apenas a biblioteca padrão do Go (zero dependências externas e zero CGO).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

Drivers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/mail
go get github.com/promovaweb/go-sdk/infra/notify/driver/orkesio
go get github.com/promovaweb/go-sdk/infra/notify/driver/discord
go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat
```

## Quando usar e integrações recomendadas

Use `infra/notify` quando precisar centralizar alertas in-app (`ReadAt`/`UnreadCount`) e disparar o mesmo evento para múltiplos canais (e-mail, WhatsApp via Orkesio, Discord, Google Chat, webhook) com histórico de entrega por canal.

- **`infra/db`**: aplique as migrations embutidas de `notify.Migrations()` usando `db.Migrator` ou exporte via `gosdk`.
- **`infra/jobs` e `infra/queue`**: despache notificações de forma assíncrona em workers para não bloquear requisições HTTP.
- **`core/tenant`**: todas as operações de leitura e marcação no `Store` isolam estritamente por `tenantID` e `recipientID`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func main() {
	ctx := context.Background()
	store := notify.NewMemoryStore()

	emailCh := notify.NewFuncChannel("mail", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("enviando email para %s: %s\n", r.Email, n.Subject)
		return nil
	})

	router, err := notify.NewRouter(emailCh)
	if err != nil {
		log.Fatal(err)
	}
	router.WithStore(store)

	report, err := router.Dispatch(
		ctx,
		notify.Recipient{ID: "usr_1", TenantID: "acme", Email: "ana@acme.com"},
		notify.Notification{
			ID:       "ntf_1",
			Category: "deploy",
			Subject:  "Deploy concluído",
			Body:     "Release publicada com sucesso.",
			Severity: notify.SeveritySuccess,
		},
	)
	if err != nil {
		log.Printf("falha parcial (%d ok / %d falhas): %v", report.Succeeded(), report.Failed(), err)
	}

	unread, _ := router.UnreadCount(ctx, "acme", "usr_1")
	fmt.Println("não lidas:", unread)
	_ = router.MarkRead(ctx, "acme", "usr_1", "ntf_1")
	_ = router.MarkAllRead(ctx, "acme", "usr_1")
}
```

## Principais tipos, opções `With*` e métodos

- **Severidade / nível**: `Severity` (`SeverityInfo`, `SeveritySuccess`, `SeverityWarning`, `SeverityError`), `Level` (`LevelInfo`, `LevelSuccess`, `LevelWarning`, `LevelError`).
- **Modelo**: `Recipient`, `Notification`, `DeliveryResult`, `NotificationRecord`, `Filter`.
- **Canais**: `Channel`, `NewFuncChannel`, `NewMemoryChannel`, `NewWebhookChannel`.
- **Roteamento**: `Router`, `NewRouter(channels...)`, `(*Router).WithStore(store)`, `Register(ch)`, `Channels()`, `Dispatch(ctx, recipient, notification) (DispatchReport, error)`.
- **Relatório**: `DispatchReport` (`NotificationID`, `Results`, `Succeeded()`, `Failed()`, `AllSucceeded()`), `ChannelResult`.
- **Store in-app**: `Store` (`Save`, `Get`, `List`, `MarkRead`, `MarkAllRead`, `UnreadCount`), `NewMemoryStore()`.
- **SQLStore**: `NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)`, `WithTableName(table)`, `WithPlaceholderStyle(PlaceholderQuestion | PlaceholderDollar)`.

## Migrations SQL & SQLStore

- `notify.Migrations() fs.FS` expõe `migrations/0001_create_notifications_tables.sql`.
- `notify.NewSQLStore(db, opts...)` usa `*sql.DB` puro (zero CGO), com tabela padrão `"notifications"` e placeholders `?` (`PlaceholderQuestion`) ou `$1, $2` (`PlaceholderDollar`).
- Exportação de migrations via CLI: `gosdk migrations export --modules notify --format laravel`.

## Erros sentinela

`ErrInvalidNotification`, `ErrInvalidChannel`, `ErrDuplicateChannel`, `ErrUnknownChannel`, `ErrNoChannels`, `ErrNotFound`, `ErrStoreNotConfigured`.

## Regras práticas e testes offline

- Se `n.Channels` estiver vazio, `Router.Dispatch` envia para todos os canais registrados na ordem de cadastro.
- Falhas em um canal não abortam os demais; os erros são agregados com `errors.Join` e registrados em `DispatchReport.Results` e `NotificationRecord.Deliveries`.
- Sem `WithStore`, os métodos in-app do `Router` retornam `ErrStoreNotConfigured`.
- Valide concorrência e isolamento offline com `go test -race ./infra/notify/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/notify/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/notify.md

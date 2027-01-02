# Módulo `notify`

O módulo `github.com/promovaweb/go-sdk/infra/notify` fornece roteamento desacoplado de notificações multi-canal com persistência in-app pronta para sino de notificações, escrito exclusivamente com a biblioteca padrão do Go (zero CGO).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/notify`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (stdlib pura).

---

## Visão Geral

1. **Contrato simples (`Channel`):** qualquer transporte implementa `Name() string` e `Send(ctx, recipient, notification) error`.
2. **Isolamento de falhas parciais:** `Router.Dispatch` continua entregando para os demais canais mesmo quando um canal falha ou não existe, retornando `DispatchReport` detalhado e erros agregados via `errors.Join`.
3. **Persistência In-App (`Store`):** ao configurar `router.WithStore(store)`, toda notificação despachada é salva automaticamente como `NotificationRecord` com o mapa `Deliveries` por canal (sucesso e falha parcial).
4. **Sino In-App Multi-Tenant:** `ListNotifications`, `MarkRead`, `MarkAllRead` e `UnreadCount` operam com isolamento estrito por `TenantID` e `RecipientID`.
5. **SQL puro + Migrations embarcadas:** `SQLStore` opera sobre `*sql.DB` com placeholders `?` ou `$1` e `Migrations() fs.FS` entrega o schema SQL via `//go:embed`.

---

## Exemplo Prático

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func main() {
	ctx := context.Background()
	email := notify.NewFuncChannel("email", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("enviando e-mail para %s: %s\n", r.Email, n.Subject)
		return nil
	})

	store := notify.NewMemoryStore()
	router, err := notify.NewRouter(email)
	if err != nil {
		panic(err)
	}
	router.WithStore(store)

	_, _ = router.Dispatch(
		ctx,
		notify.Recipient{ID: "usr_10", TenantID: "acme", Email: "ana@acme.com"},
		notify.Notification{
			ID:       "ntf_10",
			Category: "alerts",
			Subject:  "Alerta de cota",
			Body:     "Uso atingiu 80% do limite mensal.",
			Severity: notify.SeverityWarning,
		},
	)

	unread, _ := router.UnreadCount(ctx, "acme", "usr_10")
	fmt.Println("nao lidas:", unread)
	_ = router.MarkRead(ctx, "acme", "usr_10", "ntf_10")
}
```

---

## Referência da API

### Severidade (`Severity`) e Níveis (`Level`)

- `SeverityInfo` (`"info"`), `SeveritySuccess` (`"success"`), `SeverityWarning` (`"warning"`), `SeverityError` (`"error"`).
- `LevelInfo`, `LevelSuccess`, `LevelWarning`, `LevelError` (retrocompatíveis).

### Estruturas Principais

- `Recipient`: `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Address map[string]string` + `Clone()`.
- `Notification`: `ID`, `TenantID`, `Category`, `Subject`, `Body`, `Level`, `Severity`, `Channels []string`, `Metadata map[string]string`, `CreatedAt time.Time` + `Validate()` e `Clone()`.
- `DeliveryResult`: `Channel`, `Sent`, `Error`, `SentAt`.
- `NotificationRecord`: `ID`, `TenantID`, `RecipientID`, `Category`, `Title`, `Body`, `Severity`, `Channels`, `Deliveries map[string]DeliveryResult`, `Metadata`, `ReadAt *time.Time`, `CreatedAt` + `Clone()`.
- `Filter`: `TenantID`, `RecipientID`, `Category`, `Severity`, `UnreadOnly`, `Limit`, `Offset`.
- `ChannelResult` e `DispatchReport`: `Succeeded()`, `Failed()`, `AllSucceeded()`.

### Persistência e Migrations

- `Store`: `Save`, `Get`, `List`, `MarkRead`, `MarkAllRead`, `UnreadCount`.
- `NewMemoryStore() *MemoryStore`: implementação thread-safe em memória.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)`: implementação SQL pura (`WithTableName`, `WithPlaceholderStyle`).
- `Migrations() fs.FS`: retorna `migrations/0001_create_notifications_tables.sql`.

### Erros Sentinela

- `ErrInvalidNotification`, `ErrInvalidChannel`, `ErrDuplicateChannel`, `ErrUnknownChannel`, `ErrNoChannels`, `ErrNotFound`, `ErrStoreNotConfigured`.

# Usar `notify`

O módulo `github.com/promovaweb/go-sdk/infra/notify` oferece roteamento desacoplado de
notificações multi-canal com persistência in-app (sino de notificações) usando apenas
a biblioteca padrão do Go (zero dependências externas e zero CGO).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

## Modelo de dados

- `notify.Severity`: `SeverityInfo`, `SeveritySuccess`, `SeverityWarning`, `SeverityError`.
- `notify.Level`: `LevelInfo`, `LevelSuccess`, `LevelWarning`, `LevelError` (retrocompatível).
- `notify.Recipient`: `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Address map[string]string`.
- `notify.Notification`: `ID`, `TenantID`, `Category`, `Subject`, `Body`, `Level`, `Severity`, `Channels []string`, `Metadata map[string]string`, `CreatedAt time.Time`.
- `notify.DeliveryResult`: `Channel`, `Sent`, `Error`, `SentAt`.
- `notify.NotificationRecord`: `ID`, `TenantID`, `RecipientID`, `Category`, `Title`, `Body`, `Severity`, `Channels`, `Deliveries map[string]DeliveryResult`, `Metadata`, `ReadAt *time.Time`, `CreatedAt`.
- `notify.Filter`: `TenantID`, `RecipientID`, `Category`, `Severity`, `UnreadOnly`, `Limit`, `Offset`.

## Canais e Persistência

- `notify.Channel`: `NewFuncChannel`, `NewMemoryChannel`, `NewWebhookChannel`.
- `notify.Store`: interface com `Save`, `Get`, `List`, `MarkRead`, `MarkAllRead`, `UnreadCount`.
- `notify.NewMemoryStore()`: store thread-safe em memória.
- `notify.NewSQLStore(db, opts...)`: store sobre `*sql.DB` (`WithTableName`, `WithPlaceholderStyle`).
- `notify.Migrations() fs.FS`: arquivos SQL embarcados em `migrations/*.sql`.

## Roteamento + Sino In-App

```go
store := notify.NewMemoryStore()
router, err := notify.NewRouter(emailChannel)
if err != nil {
	return err
}
router.WithStore(store)

report, err := router.Dispatch(
	ctx,
	notify.Recipient{ID: "usr_1", TenantID: "acme", Email: "ana@acme.com"},
	notify.Notification{
		ID:       "ntf_1",
		Category: "deploy",
		Subject:  "Deploy concluído",
		Body:     "Release publicada.",
		Severity: notify.SeveritySuccess,
	},
)

unread, _ := router.UnreadCount(ctx, "acme", "usr_1")
items, _ := router.ListNotifications(ctx, notify.Filter{
	TenantID:    "acme",
	RecipientID: "usr_1",
	UnreadOnly:  true,
})
_ = router.MarkRead(ctx, "acme", "usr_1", "ntf_1")
_ = router.MarkAllRead(ctx, "acme", "usr_1")
```

## Regras práticas

- Se `n.Channels` estiver vazio, `Router.Dispatch` envia para todos os canais registrados na ordem de cadastro.
- Falhas em um canal não abortam os demais; os erros são agregados com `errors.Join` e registrados tanto em `DispatchReport.Results` quanto em `NotificationRecord.Deliveries`.
- Sem `WithStore`, os métodos in-app do `Router` retornam `ErrStoreNotConfigured`.
- Todas as operações de leitura/marcação isolam estritamente por `tenantID` e `recipientID`.

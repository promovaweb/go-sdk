# Módulo `notify`

O módulo `github.com/promovaweb/go-sdk/infra/notify` fornece roteamento desacoplado de notificações multi-canal escrito exclusivamente com a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/notify`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (stdlib pura).

---

## Visão Geral

Aplicações modernas precisam notificar usuários e equipes por canais diferentes (e-mail, WhatsApp, Discord, Slack, webhooks HTTP) sem acoplar regras de negócio ao SDK de cada provedor. O pacote `notify` resolve isso com:

1. **Contrato simples (`Channel`):** qualquer transporte implementa apenas `Name() string` e `Send(ctx, recipient, notification) error`.
2. **Isolamento de falhas parciais:** `Router.Dispatch` continua entregando para os demais canais mesmo quando um canal falha ou não existe, retornando `DispatchReport` detalhado e erros agregados via `errors.Join`.
3. **Testabilidade offline:** `MemoryChannel` e `FuncChannel` permitem testar fluxos completos sem rede; `WebhookChannel` funciona nativamente com `net/http/httptest`.
4. **Segurança concorrente:** `Router` e `MemoryChannel` usam `sync.RWMutex` e cópias defensivas (`Clone`) de slices e mapas para evitar data races.

---

## Exemplos Práticos

### Roteamento Multi-Canal com Tratamento de Falha Parcial

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func main() {
	email := notify.NewFuncChannel("email", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("enviando e-mail para %s: %s\n", r.Email, n.Subject)
		return nil
	})

	whatsapp := notify.NewFuncChannel("whatsapp", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		if r.Phone == "" {
			return errors.New("telefone ausente")
		}
		fmt.Printf("enviando WhatsApp para %s: %s\n", r.Phone, n.Body)
		return nil
	})

	router, err := notify.NewRouter(email, whatsapp)
	if err != nil {
		panic(err)
	}

	report, err := router.Dispatch(
		context.Background(),
		notify.Recipient{ID: "usr_10", Email: "ana@acme.com"},
		notify.Notification{
			ID:       "ntf_10",
			Subject:  "Alerta de cota",
			Body:     "Uso atingiu 80% do limite mensal.",
			Level:    notify.LevelWarning,
			Channels: []string{"email", "whatsapp"},
		},
	)
	if err != nil {
		fmt.Printf("entrega parcial (%d ok, %d falhas): %v\n",
			report.Succeeded(), report.Failed(), err)
	}
}
```

### Integração com `WebhookChannel`

```go
ch, err := notify.NewWebhookChannel(
	"discord-ops",
	"https://hooks.example.com/notify",
	notify.WithHeader("Authorization", "Bearer token"),
)
if err != nil {
	return err
}
```

O payload JSON enviado por `WebhookChannel` segue o formato `WebhookPayload`:

```json
{
  "channel": "discord-ops",
  "recipient": {
    "id": "usr_10",
    "tenant_id": "acme"
  },
  "notification": {
    "id": "ntf_10",
    "subject": "Deploy",
    "body": "Versão v0.8.0 no ar",
    "level": "success",
    "created_at": "2027-01-01T19:45:00Z"
  }
}
```

---

## Referência da API

### Níveis (`Level`)

- `LevelInfo` (`"info"`): padrão aplicado pelo `Router` quando `n.Level` está vazio.
- `LevelSuccess` (`"success"`): operação concluída com êxito.
- `LevelWarning` (`"warning"`): aviso operacional.
- `LevelError` (`"error"`): falha crítica.

### Estruturas Principais

- `Recipient`: `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Address map[string]string` + `Clone()`.
- `Notification`: `ID`, `TenantID`, `Subject`, `Body`, `Level`, `Channels []string`, `Metadata map[string]string`, `CreatedAt time.Time` + `Validate()` e `Clone()`.
- `ChannelResult`: `Channel`, `Duration`, `Err`.
- `DispatchReport`: `NotificationID`, `Results []ChannelResult` + `Succeeded()`, `Failed()`, `AllSucceeded()`.

### Erros Sentinela

- `ErrInvalidNotification`: erro de validação em `Notification.Validate()`.
- `ErrInvalidChannel`: canal nulo, nome vazio, callback nulo em `FuncChannel` ou URL inválida em `WebhookChannel`.
- `ErrDuplicateChannel`: canal já registrado no `Router`.
- `ErrUnknownChannel`: canal solicitado em `n.Channels` não existe no `Router`.
- `ErrNoChannels`: `Router.Dispatch` chamado sem canais registrados.

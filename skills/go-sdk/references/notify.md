# Usar `notify`

O módulo `github.com/promovaweb/go-sdk/infra/notify` oferece roteamento desacoplado de
notificações multi-canal usando apenas a biblioteca padrão do Go (stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

## Modelo de dados

- `notify.Level`: `LevelInfo`, `LevelSuccess`, `LevelWarning`, `LevelError`.
- `notify.Recipient`: `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Address map[string]string`.
- `notify.Notification`: `ID`, `TenantID`, `Subject`, `Body`, `Level`, `Channels []string`, `Metadata map[string]string`, `CreatedAt time.Time`.
- `Notification.Validate()` exige `Subject` ou `Body` não vazio, nível válido (quando preenchido) e nenhum nome de canal vazio.

## Canais disponíveis

- `notify.Channel`: interface com `Name() string` e `Send(ctx, recipient, n) error`.
- `notify.NewFuncChannel(name, fn)`: adaptador funcional para provedores customizados (SMTP, WhatsApp/Orkesio, Discord, Slack).
- `notify.NewMemoryChannel(name)`: canal thread-safe em memória para testes (`Deliveries()`, `Reset()`, `SetError(err)`).
- `notify.NewWebhookChannel(name, endpoint, opts...)`: envia `WebhookPayload` em JSON via HTTP `POST` (`WithHTTPClient`, `WithHeader`, `WithHeaders`).

## Roteamento com `Router`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func dispatch(ctx context.Context) error {
	email := notify.NewFuncChannel("email", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Println("email:", r.Email, n.Subject)
		return nil
	})
	audit := notify.NewMemoryChannel("audit")

	router, err := notify.NewRouter(email, audit)
	if err != nil {
		return err
	}

	report, err := router.Dispatch(
		ctx,
		notify.Recipient{ID: "usr_1", TenantID: "acme", Email: "ana@acme.com"},
		notify.Notification{
			ID:      "ntf_1",
			Subject: "Deploy concluído",
			Body:    "Release publicada.",
			Level:   notify.LevelSuccess,
		},
	)
	if err != nil {
		fmt.Printf("falha parcial: ok=%d falhas=%d\n", report.Succeeded(), report.Failed())
		return err
	}
	return nil
}
```

## Regras práticas

- Se `n.Channels` estiver vazio, `Router.Dispatch` envia para todos os canais registrados na ordem de cadastro.
- Falhas em um canal (ou canal inexistente, que gera `ErrUnknownChannel`) não abortam os demais canais; todos os erros são agregados com `errors.Join` e registrados em `DispatchReport.Results`.
- Para testar `WebhookChannel` offline, use `httptest.NewServer` com `notify.WithHTTPClient(srv.Client())`.
- Para testar falhas parciais e concorrência, combine `MemoryChannel.SetError` com `go test -race`.

# Módulo `notify-discord` (`infra/notify/driver/discord`)

O módulo `github.com/promovaweb/go-sdk/infra/notify/driver/discord` (pacote `notifydiscord`) implementa o contrato `notify.Channel` sobre Discord Webhooks com embeds ricos, usando exclusivamente a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/discord
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/notify/driver/discord`
- **Pacote:** `notifydiscord`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/notify` (sem dependências externas).

---

## Configuração (`Config`)

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `WebhookURL` | `string` | Sim | URL do webhook do Discord (`http://` ou `https://`). |
| `Username` | `string` | Não | Nome de exibição customizado para o webhook. |
| `AvatarURL` | `string` | Não | URL do avatar customizado para o webhook. |
| `HTTPClient` | `*http.Client` | Não | Cliente HTTP customizado. Quando omitido, cria um cliente com `Timeout`. |
| `Timeout` | `time.Duration` | Não | Timeout do cliente HTTP padrão (padrão: `15s`). |
| `Name` | `string` | Não | Nome do canal no `notify.Router` (padrão: `"discord"`). |

---

## Exemplo Prático

```go
discordCh, err := notifydiscord.New(notifydiscord.Config{
	WebhookURL: os.Getenv("DISCORD_WEBHOOK_URL"),
	Username:   "Alertas",
})
if err != nil {
	return err
}

router, err := notify.NewRouter(discordCh)
if err != nil {
	return err
}

_, err = router.Dispatch(
	ctx,
	notify.Recipient{ID: "ops"},
	notify.Notification{
		Subject:  "Falha no worker de faturamento",
		Body:     "Taxa de erro acima de 5% nos últimos 5 minutos.",
		Severity: notify.SeverityError,
		Metadata: map[string]string{
			"service": "billing-worker",
			"region":  "sa-east-1",
		},
	},
)
```

---

## Comportamento e Segurança

- **Embeds por severidade:** `info` (azul `#3498DB`), `success` (verde `#2ECC71`), `warning` (amarelo `#F1C40F`) e `error` (vermelho `#E74C3C`).
- **Campos de metadados:** `Notification.Metadata` é convertido em `embed.fields` ordenados alfabeticamente pela chave, com `inline: true`, e `timestamp` em RFC3339 UTC.
- **Redação de segredos:** a `WebhookURL` (especialmente o token do webhook em `/api/webhooks/<id>/<token>`) é redigida como `[REDACTED]` em qualquer erro retornado (validação, transporte HTTP ou status HTTP não-2xx).
- **Erros sentinela:** `ErrMissingWebhookURL`, `ErrInvalidWebhookURL` e `ErrHTTPStatus`.

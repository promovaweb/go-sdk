# Módulo `notify-googlechat` (`infra/notify/driver/googlechat`)

O módulo `github.com/promovaweb/go-sdk/infra/notify/driver/googlechat` (pacote `notifygooglechat`) implementa o contrato `notify.Channel` sobre **Google Chat Incoming Webhooks**, suportando **Cards v2** ricos e **texto simples**, sem nenhuma dependência externa além de `infra/notify`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/notify/driver/googlechat`
- **Pacote:** `notifygooglechat`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/notify` (biblioteca padrão pura).

---

## Configuração (`Config`)

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `WebhookURL` | `string` | Sim | URL do Incoming Webhook do Google Chat. |
| `UseCards` | `bool` | Não | Quando `true` (padrão em `DefaultConfig`), envia Cards v2 com header, subtitle e widgets de `Metadata`; quando `false`, envia texto simples. |
| `ThreadKey` | `string` | Não | Chave de thread padrão para agrupar mensagens no Google Chat (sobrescrita por `Metadata["thread_key"]`). |
| `HTTPClient` | `*http.Client` | Não | Cliente HTTP customizado. |
| `Timeout` | `time.Duration` | Não | Timeout padrão do cliente HTTP quando `HTTPClient` é `nil` (padrão: `15s`). |
| `Name` | `string` | Não | Nome do canal no `notify.Router` (padrão: `"googlechat"`). |

---

## Exemplo Prático

```go
cfg := notifygooglechat.DefaultConfig(os.Getenv("GOOGLE_CHAT_WEBHOOK_URL"))
cfg.ThreadKey = "billing-alerts"

gchatCh, err := notifygooglechat.New(cfg)
if err != nil {
	return err
}

router, err := notify.NewRouter(gchatCh)
if err != nil {
	return err
}

_, err = router.Dispatch(
	ctx,
	notify.Recipient{ID: "ops_01", Name: "Financeiro"},
	notify.Notification{
		ID:       "ntf_1042",
		Category: "billing",
		Subject:  "Fatura confirmada",
		Body:     "Pagamento da fatura #1042 processado.",
		Severity: notify.SeveritySuccess,
		Metadata: map[string]string{
			"fatura": "#1042",
			"valor":  "R$ 299,00",
		},
	},
)
```

---

## Comportamento e Segurança

- **Redação automática da `WebhookURL`:** parâmetros sensíveis (`key`, `token`, `secret`, `auth`, `access_token`) são substituídos por `REDACTED` em qualquer erro retornado por `New` ou `Send`.
- **Threads:** quando `ThreadKey` está definido (na `Config` ou em `Metadata["thread_key"]`), o driver envia tanto o campo `thread.threadKey` no JSON quanto os query params `threadKey` e `messageReplyOption=REPLY_MESSAGE_FALLBACK_TO_NEW_THREAD`.
- **Erros sentinela:** `ErrMissingWebhookURL`, `ErrInvalidWebhookURL` e `ErrUnexpectedStatus`.

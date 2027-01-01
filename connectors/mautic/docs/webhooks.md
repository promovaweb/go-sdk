# Webhooks

O Mautic envia webhooks via `POST` em JSON com o cabeçalho `Webhook-Signature`
contendo `base64(HMAC-SHA256(corpo_bruto, segredo))` sem prefixo.

## Verificação e leitura

Use `ReadWebhook` (a partir de `r.Body`, com limite padrão de 1 MiB em
`DefaultMaxWebhookBytes`) ou `ParseWebhook` / `VerifyWebhook` (a partir de
`[]byte`):

```go
payload, err := mautic.ReadWebhook(r.Body, r.Header, mautic.NewSecret(webhookSecret))
if err != nil {
	if errors.Is(err, mautic.ErrInvalidSignature) {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
		return
	}
	http.Error(w, "payload inválido", http.StatusBadRequest)
	return
}

for _, ev := range payload.AllEvents() {
	switch ev.Type {
	case mautic.WebhookEventLeadPostSaveNew:
		// ev.Payload contém o JSON bruto da ocorrência.
	case mautic.WebhookEventEmailOnOpen:
		// processa abertura de e-mail
	}
}
```

## Múltiplos eventos por entrega

No Mautic, um único corpo JSON pode agrupar vários tipos de evento e várias
ocorrências por tipo (especialmente no modo fila). `WebhookPayload.Events`
preserva o mapa por `WebhookEventType` e `WebhookPayload.AllEvents()` devolve
todas as ocorrências em ordem determinística.

O SDK define as 14 constantes documentadas (`WebhookEventLeadPostSaveNew`,
`WebhookEventLeadPostSaveUpdate`, `WebhookEventLeadPointsChange`,
`WebhookEventLeadPostDelete`, `WebhookEventLeadChannelSubscriptionChanged`,
`WebhookEventLeadCompanyChange`, `WebhookEventCompanyPostSave`,
`WebhookEventCompanySoftDelete`, `WebhookEventCompanyPostDelete`,
`WebhookEventEmailOnSend`, `WebhookEventEmailOnOpen`,
`WebhookEventFormOnSubmit`, `WebhookEventPageOnHit`, `WebhookEventSMSOnSend`)
e aceita quaisquer eventos extras de plugins sem erro.

## Proteção contra repetição (replay)

O Mautic **não envia nem assina um cabeçalho de timestamp** separado: a
assinatura `Webhook-Signature` cobre apenas o corpo JSON bruto. Por isso, a
proteção contra reenvio/repetição fica sob responsabilidade de quem recebe
(por exemplo, validar a janela do campo `payload.Timestamp` e deduplicar pelo
hash do corpo ou pelos IDs dos eventos já processados).

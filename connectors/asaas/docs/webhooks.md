# Webhooks

O Asaas envia eventos HTTP `POST` no modelo de entrega **at-least-once** e
autentica o endpoint com um token fixo no header `asaas-access-token`
(`asaas.WebhookTokenHeader`). Não há assinatura HMAC.

## Gerenciamento de webhooks via API

Use `client.Webhooks` para listar, consultar, criar, atualizar, remover e
reativar webhooks pausados por backoff:

```go
cfg, _, err := client.Webhooks.Create(ctx, asaas.WebhookConfigCreate{
	Name:      "Pagamentos",
	URL:       "https://app.example.com/webhooks/asaas",
	Email:     "ops@example.com",
	AuthToken: asaas.NewSecret(os.Getenv("ASAAS_WEBHOOK_TOKEN")),
	SendType:  asaas.WebhookSendTypeSequentially,
	Events: []asaas.WebhookEventType{
		asaas.WebhookEventPaymentReceived,
		asaas.WebhookEventPaymentOverdue,
		asaas.WebhookEventInvoiceAuthorized,
	},
})
```

- `AuthToken` é envolvido em `asaas.Secret`: é enviado no corpo HTTP para o Asaas e mascarado em logs e em `json.Marshal` local.
- Se a fila pausar após falhas consecutivas, chame `client.Webhooks.RemoveBackoff(ctx, webhookID)` para retomar entregas.

## Verificação e leitura de eventos

Crie um `WebhookVerifier` com o token configurado no painel ou na API do Asaas:

```go
verifier, err := asaas.NewWebhookVerifier(
	asaas.NewSecret(os.Getenv("ASAAS_WEBHOOK_TOKEN")),
)
if err != nil {
	return err
}

event, _, err := verifier.ParseRequest(r)
if err != nil {
	// Token ausente, vazio ou incorreto retorna ErrInvalidWebhookToken com a mesma mensagem.
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return
}

switch event.Event {
case asaas.WebhookEventPaymentReceived:
	payment, err := event.Payment()
	if err != nil {
		return err
	}
	_ = payment
case asaas.WebhookEventInvoiceAuthorized:
	invoice, err := event.Invoice()
	if err != nil {
		return err
	}
	_ = invoice
default:
	// Eventos novos ou desconhecidos nunca falham na decodificação e preservam event.Raw.
}
```

- A comparação roda em tempo constante sobre digests SHA-256 (`crypto/subtle.ConstantTimeCompare`), sem vazar o tamanho do token esperado.
- O corpo é limitado a `1 MiB` por padrão (`DefaultMaxWebhookBodyBytes`), configurável via `WithWebhookMaxBodyBytes`. Excedendo o limite, retorna `ErrWebhookBodyTooLarge`.
- Todas as 116 constantes documentadas de `WebhookEventType` estão disponíveis no pacote (`WebhookEventPayment*`, `WebhookEventInvoice*`, `WebhookEventTransfer*`, `WebhookEventBill*`, `WebhookEventReceivableAnticipation*`, `WebhookEventMobilePhoneRecharge*`, `WebhookEventAccountStatus*`, `WebhookEventSubscription*`, `WebhookEventCheckout*`, `WebhookEventBalanceValue*`, `WebhookEventInternalTransfer*`, `WebhookEventAccessToken*` e `WebhookEventPixAutomaticRecurring*`).
- Auxiliares tipados em `WebhookEvent`: `Payment()`, `Subscription()`, `Transfer()`, `Invoice()`, `Bill()`, `Anticipation()`, `MobilePhoneRecharge()`, `Checkout()`, `AccountStatus()`, `PixAutomaticAuthorization()`, `PixAutomaticPaymentInstruction()` e `DecodeField(name, &dst)`. Quando o campo não existe no payload, retornam `ErrWebhookPayloadMissing`.

## Rotação de token sem indisponibilidade

Use `WithPreviousWebhookToken` durante a janela de troca de token:

```go
verifier, err := asaas.NewWebhookVerifier(
	asaas.NewSecret(newToken),
	asaas.WithPreviousWebhookToken(asaas.NewSecret(oldToken)),
)
```

## Boas práticas no endpoint

- Persista `event.ID` como chave única para garantir idempotência no processamento.
- Responda `HTTP 200` rapidamente após enfileirar o evento; após 15 falhas consecutivas o Asaas pode pausar a fila do webhook.

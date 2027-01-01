# Webhooks

## Verificação de assinatura (`x-signature`)

A Eduzz assina o corpo bruto (`rawBody`) de cada webhook com **HMAC-SHA256 em hexadecimal** no cabeçalho `x-signature`, sem prefixo e sem cabeçalho de timestamp.

Use `eduzz.ParseWebhookRequest` (ou `eduzz.VerifyWebhook` + `eduzz.ParseWebhook`) com a chave obtida no Console ou via `client.Webhooks.GetSecret(ctx)`:

```go
func handleEduzzWebhook(secret eduzz.Secret) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, err := eduzz.ParseWebhookRequest(r, secret)
		if err != nil {
			if errors.Is(err, eduzz.ErrWebhookPayloadTooLarge) {
				http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		if ev.Event == eduzz.WebhookEventPing {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Deduplique usando ev.ID antes de processar.
		fmt.Println(ev.ID, ev.Event)
		w.WriteHeader(http.StatusOK)
	})
}
```

## Segurança: `x-signature` vs `originSecret`

Payloads de eventos `myeduzz.*` podem incluir `data.producer.originSecret`. O SDK encapsula esse campo em `eduzz.Secret` (`WebhookMyEduzzProducer.OriginSecret`) para que nunca vaze em logs ou JSON, mas **ele não serve como prova de autenticidade**. Valide sempre o header `x-signature` com `VerifyWebhook` / `ParseWebhook` / `ParseWebhookRequest`.

## Eventos suportados (70)

`eduzz.KnownWebhookEvents()` lista todos os 70 eventos documentados: `ping`, 18 eventos `myeduzz.*`, 1 evento `sun.*`, 17 eventos `nutror.*`, 17 eventos `alpaclass.*`, 8 eventos `blinket.*` e 8 eventos `safevideo.*`. Eventos futuros desconhecidos também são preservados em `WebhookEvent.Event`.

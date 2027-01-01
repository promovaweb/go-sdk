# Webhooks

A Brevo **não assina webhooks com HMAC**. Para evitar endpoints abertos, `VerifyWebhook` e `ParseWebhook` exigem ao menos um verificador explícito; sem nenhum verificador configurado, ambos devolvem `ErrWebhookNoVerifier`.

## Verificadores suportados

1. **Bearer Token** (`WithWebhookBearerToken(token Secret)`): compara o cabeçalho `Authorization: Bearer <token>` em tempo constante (`crypto/subtle`).
2. **HTTP Basic** (`WithWebhookBasicAuth(username string, password Secret)`): compara usuário e senha do cabeçalho `Authorization: Basic ...` em tempo constante.
3. **Faixas de IP CIDR** (`WithWebhookAllowedCIDRs(prefixes ...netip.Prefix)` + `WithWebhookRemoteAddr(addr string)`): confere se o IP de origem pertence a uma das faixas informadas por quem usa (sem lista fixa embutida no SDK).

Quando vários verificadores são configurados juntos (por exemplo, Bearer + CIDR), **todos** precisam passar.

> **Atenção atrás de proxy reverso:** quando sua aplicação roda atrás de load balancer ou proxy reverso, `r.RemoteAddr` é o IP do proxy. Só extraia o IP do cliente de `X-Forwarded-For` ou `Forwarded` se o seu proxy substituir ou remover cabeçalhos enviados pelo cliente.

## Exemplo com Bearer Token e CIDR

```go
prefix := netip.MustParsePrefix("185.107.232.0/24")

event, err := brevo.ParseWebhook(
	body,
	r.Header,
	brevo.WithWebhookBearerToken(webhookToken),
	brevo.WithWebhookAllowedCIDRs(prefix),
	brevo.WithWebhookRemoteAddr(r.RemoteAddr),
)
if errors.Is(err, brevo.ErrWebhookUnauthorized) {
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return
}
```

## Eventos tipados e campos desconhecidos

`WebhookEvent` decodifica os campos conhecidos (`Event`, `Email`, `ID`, `Date`, `Timestamp`, `MessageID`, `Tag`, `Tags`, `TemplateID`, `Subject`, `Link`, `Reason`, `SMS`, `CampaignID`, `ListID`), preserva eventos desconhecidos em `Event` (`WebhookEventType`), guarda quaisquer campos adicionais em `Extra` e mantém o JSON original em `Raw`.

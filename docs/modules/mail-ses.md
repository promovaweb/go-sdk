# Módulo `mail/driver/ses`

O submódulo `github.com/promovaweb/go-sdk/infra/mail/driver/ses` implementa a interface `mail.Mailer` sobre a **AWS SES v2 API** (`POST /v2/email/outbound-emails`), com assinatura **AWS SigV4** (`service="ses"`) em biblioteca padrão pura do Go (`go 1.27`) e o módulo `github.com/promovaweb/go-sdk/infra/mail`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/ses
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/mail/driver/ses`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/mail` e biblioteca padrão do Go.

---

## Visão Geral

O driver envia e-mails transacionais diretamente para a AWS SES v2 sem depender do AWS SDK:

- **Assinatura SigV4 nativa:** assina cada requisição com `AWS4-HMAC-SHA256`, `X-Amz-Date`, `X-Amz-Content-Sha256` e, quando configurado, `X-Amz-Security-Token`.
- **Envio `Simple` e `Raw` MIME:** mensagens com anexos ou cabeçalhos customizados são montadas com `mail.BuildMIME` e enviadas em base64 via `Content.Raw`; mensagens simples são enviadas via `Content.Simple`.
- **Destinatários completos:** preenche `Destination` (`ToAddresses`, `CcAddresses`, `BccAddresses`), `ReplyToAddresses`, `ConfigurationSetName` e `DefaultFrom`.
- **Segurança de credenciais:** `AccessKeyID`, `SecretAccessKey` e `SessionToken` são redigidos automaticamente para `[REDACTED]` em `*APIError` e em erros de transporte.
- **Concorrência:** `*Mailer` é imutável após a construção e seguro para chamadas concorrentes em `Send`.

---

## Exemplos Práticos

### Envio Transacional com Anexos

```go
mailer, err := ses.New(ses.Config{
	Region:               "sa-east-1",
	AccessKeyID:          os.Getenv("AWS_ACCESS_KEY_ID"),
	SecretAccessKey:      os.Getenv("AWS_SECRET_ACCESS_KEY"),
	ConfigurationSetName: "faturamento",
	DefaultFrom:          "Faturamento <billing@acme.com>",
})
if err != nil {
	log.Fatal(err)
}

res, err := mailer.Send(context.Background(), mail.Message{
	To:      []string{"cliente@acme.com"},
	Subject: "Fatura de Janeiro",
	Text:    "Sua fatura está em anexo.",
	HTML:    "<p>Sua fatura está em anexo.</p>",
	Attachments: []mail.Attachment{
		{
			Filename:    "fatura.pdf",
			ContentType: "application/pdf",
			Content:     pdfBytes,
		},
	},
})
```

### Tratamento de Erros da API

```go
_, err := mailer.Send(ctx, msg)
if err != nil {
	var apiErr *ses.APIError
	if errors.As(err, &apiErr) {
		log.Printf("erro SES status=%d code=%s req=%s msg=%s", apiErr.StatusCode, apiErr.Code, apiErr.RequestID, apiErr.Message)
	}
}
```

### Testes 100% Offline com `httptest.NewServer`

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"MessageId":"0100018f-test"}`))
}))
defer srv.Close()

mailer, err := ses.New(ses.Config{
	Region:          "us-east-1",
	AccessKeyID:     "AKIA_TEST",
	SecretAccessKey: "SECRET_TEST",
	Endpoint:        srv.URL,
	HTTPClient:      srv.Client(),
})
```

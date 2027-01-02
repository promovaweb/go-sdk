# Módulo `mail/driver/resend`

O submódulo `github.com/promovaweb/go-sdk/infra/mail/driver/resend` implementa a interface `mail.Mailer` sobre a **Resend Emails REST API** (`POST /emails`), utilizando apenas a biblioteca padrão do Go (`go 1.27`) e o módulo `github.com/promovaweb/go-sdk/infra/mail`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/resend
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/mail/driver/resend`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/mail` e biblioteca padrão do Go.

---

## Visão Geral

O driver converte `mail.Message` para o contrato JSON da Resend Emails API sem adicionar SDKs de terceiros:

- **Validação prévia:** executa `msg.Validate()` antes de abrir qualquer requisição HTTP, rejeitando endereços inválidos e tentativas de injeção de cabeçalho (`\r`/`\n`).
- **Mapeamento completo:** envia `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Headers` customizados e `Attachments` codificados em base64.
- **Idempotência:** aceita `Idempotency-Key` por mensagem (`msg.Headers["Idempotency-Key"]`), por contexto (`ContextWithIdempotencyKey`) ou padrão no cliente (`WithIdempotencyKey`).
- **Segurança de credenciais:** qualquer ocorrência da `APIKey` em respostas de erro (`*APIError`) ou falhas de transporte é substituída automaticamente por `[REDACTED]`.
- **Concorrência:** `*Mailer` é imutável após a construção e seguro para chamadas concorrentes em `Send`.

---

## Exemplos Práticos

### Envio Transacional com Anexos e Idempotência

```go
mailer, err := resend.New(
	resend.Config{
		APIKey: os.Getenv("RESEND_API_KEY"),
	},
	resend.WithIdempotencyKey("fatura-2027-01"),
)
if err != nil {
	log.Fatal(err)
}

res, err := mailer.Send(context.Background(), mail.Message{
	From:    "Faturamento <billing@acme.com>",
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
	var apiErr *resend.APIError
	if errors.As(err, &apiErr) {
		log.Printf("erro Resend status=%d name=%s msg=%s", apiErr.StatusCode, apiErr.Name, apiErr.Message)
	}
}
```

### Testes 100% Offline com `httptest.NewServer`

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"id":"email_test_123"}`))
}))
defer srv.Close()

mailer, err := resend.New(resend.Config{
	APIKey:     "re_test_key",
	BaseURL:    srv.URL,
	HTTPClient: srv.Client(),
})
```

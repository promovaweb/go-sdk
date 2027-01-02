# Módulo `mail/driver/mailersend`

O submódulo `github.com/promovaweb/go-sdk/infra/mail/driver/mailersend` implementa a interface `mail.Mailer` sobre a **MailerSend Email REST API** (`POST /v1/email`), utilizando apenas a biblioteca padrão do Go (`go 1.27`) e o módulo `github.com/promovaweb/go-sdk/infra/mail`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/mailersend
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/mail/driver/mailersend`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/mail` e biblioteca padrão do Go.

---

## Visão Geral

O driver converte `mail.Message` para o contrato JSON da MailerSend Email API sem adicionar SDKs externos:

- **Validação prévia:** aplica `DefaultFrom` quando `msg.From` está vazio e executa `msg.Validate()` antes de abrir qualquer requisição HTTP.
- **Mapeamento completo:** converte `From`, `To`, `CC`, `BCC` e `ReplyTo` em objetos `{email, name}`, envia `Subject`, `Text`, `HTML`, `Attachments` em base64, `Headers` customizados e `Tags` via cabeçalho `X-MailerSend-Tags`.
- **Captura de `X-Message-Id`:** lê o cabeçalho `X-Message-Id` da resposta `202 Accepted` e preenche `mail.Result.MessageID`.
- **Segurança de credenciais:** qualquer ocorrência da `APIKey` em respostas de erro (`*APIError`) ou falhas de transporte é substituída automaticamente por `[REDACTED]`.
- **Concorrência:** `*Mailer` é imutável após a construção e seguro para chamadas concorrentes em `Send`.

---

## Exemplos Práticos

### Envio Transacional com Anexos e Tags

```go
mailer, err := mailersend.New(mailersend.Config{
	APIKey:      os.Getenv("MAILERSEND_API_KEY"),
	DefaultFrom: "Faturamento <billing@acme.com>",
})
if err != nil {
	log.Fatal(err)
}

res, err := mailer.Send(context.Background(), mail.Message{
	To:      []string{"Cliente <cliente@acme.com>"},
	Subject: "Fatura de Janeiro",
	Text:    "Sua fatura está em anexo.",
	HTML:    "<p>Sua fatura está em anexo.</p>",
	Headers: map[string]string{
		mailersend.TagsHeader: "faturamento, mensal",
	},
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
	var apiErr *mailersend.APIError
	if errors.As(err, &apiErr) {
		log.Printf("erro MailerSend status=%d msg=%s", apiErr.StatusCode, apiErr.Message)
	}
}
```

### Testes 100% Offline com `httptest.NewServer`

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Message-Id", "ms_test_123")
	w.WriteHeader(http.StatusAccepted)
}))
defer srv.Close()

mailer, err := mailersend.New(
	mailersend.Config{
		APIKey:  "mlsn.test_key",
		BaseURL: srv.URL,
	},
	mailersend.WithHTTPClient(srv.Client()),
)
```

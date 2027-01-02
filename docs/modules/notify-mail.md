# Módulo `notify-mail` (`infra/notify/driver/mail`)

O módulo `github.com/promovaweb/go-sdk/infra/notify/driver/mail` (pacote `notifymail`) implementa o contrato `notify.Channel` sobre `infra/mail`, conectando o roteador multi-canal de notificações a qualquer `mail.Mailer` (SMTP, `MemoryMailer` ou drivers externos).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/mail
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/notify/driver/mail`
- **Pacote:** `notifymail`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/notify` e `github.com/promovaweb/go-sdk/infra/mail` (sem dependências externas).

---

## Configuração (`Config`)

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `Mailer` | `mail.Mailer` | Sim | Transporte de envio de e-mail (`infra/mail`). |
| `From` | `string` | Sim | Endereço remetente das mensagens. |
| `DefaultTo` | `[]string` | Não | Destinatários padrão quando a notificação não informar e-mail. |
| `SubjectPrefix` | `string` | Não | Prefixo adicionado antes do assunto (`Subject`). |
| `Name` | `string` | Não | Nome do canal no `notify.Router` (padrão: `"mail"`). |

---

## Exemplo Prático

```go
mailer := mail.NewMemoryMailer()
mailCh, err := notifymail.New(notifymail.Config{
	Mailer:        mailer,
	From:          "noreply@acme.com",
	DefaultTo:     []string{"alerts@acme.com"},
	SubjectPrefix: "[Sistema]",
})
if err != nil {
	return err
}

router, err := notify.NewRouter(mailCh)
if err != nil {
	return err
}

_, err = router.Dispatch(
	ctx,
	notify.Recipient{ID: "usr_01", Email: "ana@acme.com"},
	notify.Notification{
		Subject: "Novo acesso detectado",
		Body:    "Detectamos um login na sua conta.",
	},
)
```

---

## Comportamento e Segurança

- **Prioridade de destinatários:** `Metadata["email"]` → `Recipient.Email` → `Recipient.Address["email"]` → `Config.DefaultTo`.
- **HTML seguro:** além do corpo em texto puro (`Text`), o driver gera um corpo `HTML` básico escapando caracteres especiais com `html.EscapeString` e convertendo quebras de linha em `<br>`.
- **Erros sentinela:** `ErrNilMailer`, `ErrMissingFrom` e `ErrNoRecipients`.

# Primeiros passos

## Requisitos

- Go `1.26.0` ou mais novo.
- Uma chave de API v3 da Brevo (`xkeysib-...`), criada em **SMTP & API → API Keys** no painel da Brevo.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/brevo@latest
```

## Primeira chamada (somente leitura)

```go
package main

import (
	"context"
	"fmt"
	"os"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

func main() {
	client, err := brevo.NewClient(
		brevo.WithAPIKey(brevo.NewSecret(os.Getenv("BREVO_API_KEY"))),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	account, _, err := client.Account.Get(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(account.CompanyName, account.Email)
}
```

## Envio transacional seguro com `IdempotencyKey`

`TransactionalEmails.Send` (`POST /smtp/email`) aceita `IdempotencyKey` (enviada pela biblioteca dentro do campo `headers` do JSON, com validade de 15 a 30 minutos segundo a documentação da Brevo). Sem essa chave, a chamada **nunca** é repetida automaticamente para evitar e-mails duplicados.

> Antes de enviar e-mails, SMS ou WhatsApp para pessoas, garanta o consentimento e a base legal (como a LGPD) e siga as diretrizes na [documentação da Brevo](https://developers.brevo.com/).

Veja exemplos completos em [examples/basic](../examples/basic/main.go) e [examples/webhook](../examples/webhook/main.go).

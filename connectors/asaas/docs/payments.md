# Cobranças, parcelamentos e cartão de crédito

Este guia mostra como criar e operar cobranças (Pix, boleto e cartão),
parcelamentos, splits, documentos anexos e estornos usando o SDK do Asaas para
Go.

## Cobrança via Pix

```go
due, err := asaas.ParseDate("2026-08-15")
if err != nil {
	return err
}
value, err := asaas.NewMoney(12990, asaas.BRL) // R$ 129,90
if err != nil {
	return err
}

payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:          "cus_000005401844",
	BillingType:       asaas.BillingTypePix,
	Value:             value,
	DueDate:           due,
	Description:       new("Assinatura mensal"),
	ExternalReference: new("pedido-1042"),
})
if err != nil {
	return err
}

qr, _, err := client.Payments.PixQRCode(ctx, payment.ID)
if err != nil {
	return err
}
fmt.Println(qr.Payload)
```

## Cobrança via boleto

Crie a cobrança com `BillingTypeBoleto` e consulte a linha digitável ou os dados
de faturamento:

```go
payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:    "cus_000005401844",
	BillingType: asaas.BillingTypeBoleto,
	Value:       value,
	DueDate:     due,
})
if err != nil {
	return err
}

boleto, _, err := client.Payments.IdentificationField(ctx, payment.ID)
if err != nil {
	return err
}
fmt.Println(boleto.IdentificationField, boleto.BarCode)
```

Para estornar um boleto pago, chame `client.Payments.RefundBankSlip(ctx, payment.ID)`.

## Cobrança via cartão de crédito e tokenização

Use `client.CreditCards.Tokenize` para gerar um token reutilizável ou envie o
cartão diretamente em `client.Payments.CreateWithCreditCard` (que chama
`POST /v3/payments/` com barra final). Os tipos `CreditCard`,
`CreditCardHolderInfo`, `CreditCardInfo`, `PaymentCard` e `PaymentCardHolder`
mascaram todos os campos em `String()`, `GoString()` e `slog`.

```go
token, _, err := client.CreditCards.Tokenize(ctx, asaas.CreditCardTokenizeRequest{
	Customer:             "cus_000005401844",
	CreditCard:           card,
	CreditCardHolderInfo: holder,
	RemoteIP:             "198.51.100.10",
})
if err != nil {
	return err
}

payment, _, err := client.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
	Customer:        "cus_000005401844",
	BillingType:     asaas.BillingTypeCreditCard,
	Value:           value,
	DueDate:         due,
	CreditCardToken: &token.CreditCardToken,
	AuthorizeOnly:   new(true),
	RemoteIP:        "198.51.100.10",
})
```

Se usou `AuthorizeOnly: new(true)`, capture depois com
`client.Payments.CaptureAuthorized(ctx, payment.ID)`.

## Parcelamentos e carnê em PDF

Crie o parcelamento com `client.Installments.Create` (ou
`CreateWithCreditCard` para cartão) e baixe o carnê em PDF em stream sem
carregar o arquivo inteiro na memória:

```go
total, _ := asaas.NewMoney(36000, asaas.BRL)
inst, _, err := client.Installments.Create(ctx, asaas.InstallmentCreate{
	InstallmentCount: 12,
	Customer:         "cus_000005401844",
	TotalValue:       &total,
	BillingType:      asaas.BillingTypeBoleto,
	DueDate:          due,
})
if err != nil {
	return err
}

meta, _, err := client.Installments.SavePaymentBook(ctx, inst.ID, asaas.InstallmentPaymentBookOptions{
	Sort:     "dueDate",
	Order:    "asc",
	Download: asaas.DownloadOptions{MaxBytes: 20 << 20},
}, "carne.pdf")
```

Por padrão o limite de download é `DefaultDownloadMaxBytes` (50 MiB) e
`DownloadOptions.Overwrite` é `false`, devolvendo `ErrFileExists` se o arquivo
de destino já existir (passe `Overwrite: true` para substituir). Erros da API,
status 204 ou 206, truncamento ou excesso de tamanho nunca gravam arquivo em
disco.

## Splits, descontos, juros e multa

Valores monetários usam `Money` (centavos exatos em BRL). Percentuais e taxas
que podem ter mais de duas casas decimais usam `Decimal`, que preserva o texto
exato sem passar por `float64`:

```go
pct, err := asaas.ParseDecimal("12.5")
if err != nil {
	return err
}

payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:    "cus_000005401844",
	BillingType: asaas.BillingTypePix,
	Value:       value,
	DueDate:     due,
	Split: []asaas.PaymentSplitRequest{
		{
			WalletID:        "7bafd95a-e783-4a62-9be1-23999af742c6",
			PercentualValue: &pct,
		},
	},
})
```

Consulte splits pagos e recebidos com `client.Payments.ListPaidSplits`,
`AllPaidSplits`, `GetPaidSplit`, `ListReceivedSplits`, `AllReceivedSplits` e
`GetReceivedSplit`.

## Documentos anexos e respostas resumidas

- Para anexar um arquivo a uma cobrança sem carregar o arquivo inteiro em
  memória, use `client.Payments.UploadDocument` com `UploadFileFromPath`,
  `UploadFileFromBytes` ou `UploadFileFromReader`.
- Para payloads reduzidos (`/v3/lean/payments`), use `client.Payments.Lean`.

## Segurança em escrita e erro de decodificação

Escritas (`POST`, `PUT`, `PATCH`, `DELETE`) nunca são repetidas automaticamente
e nunca seguem redirecionamentos (nem 307 nem 308). Se a API responder com
status 2xx mas o corpo JSON não puder ser decodificado, o SDK devolve
`*ResponseDecodeError`: a operação já foi aceita pela API. Não repita a
cobrança; consulte o recurso primeiro para confirmar o estado real.

# Assinaturas, links de pagamento e checkout

Este guia mostra como operar assinaturas recorrentes (`Client.Subscriptions`),
links de pagamento (`Client.PaymentLinks`) e sessões de checkout
(`Client.Checkouts`).

## Criar e gerenciar uma assinatura

```go
nextDue, err := asaas.ParseDate("2026-08-10")
if err != nil {
	return err
}
value, err := asaas.NewMoney(9990, asaas.BRL) // R$ 99,90
if err != nil {
	return err
}

sub, _, err := client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
	Customer:          "cus_000005401844",
	BillingType:       asaas.BillingTypePix,
	Value:             value,
	NextDueDate:       nextDue,
	Cycle:             asaas.SubscriptionCycleMonthly,
	Description:       new("Plano mensal"),
	ExternalReference: new("assinatura-42"),
})
if err != nil {
	return err
}
```

Para assinatura com cartão de crédito, use
`client.Subscriptions.CreateWithCreditCard` (`POST /v3/subscriptions/`) e,
para trocar o cartão depois, `client.Subscriptions.UpdateCreditCard`. Todos os
campos sensíveis de cartão, titular e token são mascarados em `fmt`, `slog` e
`json.Marshal`.

## Carnê em PDF e notas fiscais da assinatura

- Baixe o carnê em PDF em stream com `client.Subscriptions.PaymentBook` ou
  `client.Subscriptions.SavePaymentBook`.
- Configure a emissão automática de notas fiscais com
  `CreateInvoiceSettings`, `GetInvoiceSettings`, `UpdateInvoiceSettings` e
  `DeleteInvoiceSettings` (alíquotas usam `Decimal` exato).
- Liste notas geradas com `ListInvoices` / `AllInvoices` e cobranças geradas
  com `ListPayments` / `AllPayments`.

## Links de pagamento e checkout

- Crie links com `client.PaymentLinks.Create`, envie imagens em stream via
  `UploadImage` (`multipart/form-data`) e defina a imagem principal com
  `SetMainImage`.
- Crie sessões de checkout com `client.Checkouts.Create` e cancele sessões
  abertas com `client.Checkouts.Cancel`.

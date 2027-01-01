# Transferências, pagamento de contas, antecipações e financeiro

Este guia cobre movimentação de saída (`Client.Transfers`, `Client.Bills`),
antecipação de recebíveis (`Client.Anticipations`) e consultas financeiras
(`Client.Finance`).

## Transferências Pix, TED e entre contas Asaas

```go
val, err := asaas.NewMoney(25000, asaas.BRL) // R$ 250,00
if err != nil {
	return err
}

op := asaas.TransferTypePix
keyType := asaas.PixKeyTypeEmail
tr, _, err := client.Transfers.Create(ctx, asaas.TransferCreate{
	Value:             val,
	OperationType:     &op,
	PixAddressKey:     new("destinatario@example.com"),
	PixAddressKeyType: &keyType,
	ExternalReference: new("payout-2026-07-01"),
})
if err != nil {
	return err
}
```

Para transferência entre contas Asaas por `walletId`, use
`client.Transfers.CreateInternal` (`POST /v3/transfers/`).

## Pagamento de contas e antecipações

- Simule e pague boletos com `client.Bills.Simulate`, `client.Bills.Create` e
  `client.Bills.Cancel`.
- Simule, consulte limites, configure antecipação automática e solicite
  antecipação (com upload multipart opcional de documentos) em
  `client.Anticipations`.

## Saldo, estatísticas e extrato

```go
bal, _, err := client.Finance.Balance(ctx)
if err != nil {
	return err
}
fmt.Println(bal.Balance.String())

for entry, err := range client.Finance.AllTransactions(ctx, asaas.FinancialTransactionListOptions{
	StartDate:  start,
	FinishDate: finish,
}) {
	if err != nil {
		return err
	}
	fmt.Println(entry.Date, entry.Type, entry.Value)
}
```

## Segurança em movimentação financeira

`Transfers.Create`, `Transfers.CreateInternal`, `Bills.Create` e
`Anticipations.Create` nunca são repetidos automaticamente em erro 5xx ou queda
de conexão. Dados bancários, chaves Pix e documentos de terceiros são
mascarados em `fmt`, `slog` e `json.Marshal`.

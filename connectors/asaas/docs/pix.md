# Pix, Pix Automático e Pix Recorrente

O serviço `Client.Pix` agrupa chaves Pix, QR Codes estáticos, decodificação e
pagamento de QR Codes, transações Pix, Pix Automático (`Client.Pix.Automatic`)
e Pix Recorrente (`Client.Pix.Recurring`).

## Chaves Pix e QR Code estático

```go
key, _, err := client.Pix.CreateKey(ctx, asaas.PixAddressKeyCreate{
	Type: asaas.PixKeyTypeEVP,
})
if err != nil {
	return err
}

qr, _, err := client.Pix.CreateStaticQRCode(ctx, asaas.PixStaticQRCodeCreate{
	AddressKey:             &key.Key,
	AllowsMultiplePayments: new(true),
	Description:            new("Balcao"),
})
```

Consulte chaves externas no DICT com `client.Pix.LookupExternalKey` e confira
as fichas disponíveis no balde com `client.Pix.TokenBucket`.

## Decodificar e pagar um QR Code Pix

```go
decoded, _, err := client.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{
	Payload: rawPayload,
})
if err != nil {
	return err
}

if decoded.CanBePaid && decoded.TotalValue != nil {
	tx, _, err := client.Pix.PayQRCode(ctx, asaas.PixQRCodePayRequest{
		QRCode: asaas.PixQRCodePayInput{Payload: rawPayload},
		Value:  *decoded.TotalValue,
	})
	if err != nil {
		return err
	}
	fmt.Println(tx.ID, tx.Status)
}
```

`PayQRCode` movimenta dinheiro e nunca é repetido automaticamente em HTTP 500
ou queda de conexão. Em caso de erro ambíguo, consulte `client.Pix.ListTransactions`
antes de tentar novamente.

## Pix Automático e Pix Recorrente

- Use `client.Pix.Automatic` para criar, listar e cancelar autorizações e
  acompanhar ou retentar instruções de pagamento.
- Use `client.Pix.Recurring` para listar e cancelar recorrências ou itens
  agendados individuais.

## Mascaramento de dados sensíveis

Chaves Pix e documentos de terceiros (`PixAddressKey`, `PixExternalKey`,
`PixStaticQRCodeCreate`, `PixQRCodeDecodeResult`, `PixTransaction`,
`PixAutomaticAuthorizationCreate` e contas externas) são mascarados em `fmt`,
`slog` e `json.Marshal`, enquanto a API recebe os valores reais.

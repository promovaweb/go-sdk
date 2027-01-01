# Subcontas, Escrow, Minha Conta e White Label

O SDK oferece suporte completo a marketplaces e operações White Label por meio
de `client.Accounts` e `client.MyAccount`.

## Subcontas (`client.Accounts`)

- `Create(ctx, in)`: cria uma subconta (sem retry automático, para evitar duplicação). A chave de API inicial é retornada uma única vez em `account.AccessToken.APIKey`, já protegida em `asaas.Secret`. Chame `Reveal()` imediatamente para armazenar no cofre da sua aplicação; o Asaas não exibe essa chave novamente e o SDK mascara o valor em logs e `json.Marshal`.
- `Get(ctx, id)` / `List(ctx, opts)` / `All(ctx, opts)`: consulta subcontas por CPF/CNPJ, e-mail, nome ou `walletId`.
- `Delete(ctx, id)` / `ResendActivationLink(ctx, id)`: remove subconta ou reenvia o link de ativação.
- `ListAccessTokens`, `CreateAccessToken`, `UpdateAccessToken`, `DeleteAccessToken`: gerencia múltiplos tokens de acesso por subconta (também retornando `APIKey` em `Secret` na criação).

```go
sub, _, err := client.Accounts.Create(ctx, asaas.AccountCreate{
	Name:          "Parceiro Exemplo Ltda",
	Email:         "financeiro@parceiro.example.com",
	CPFCNPJ:       "12345678000195",
	MobilePhone:   "11999999999",
	IncomeValue:   mustBRL(1000000),
	Address:       "Av Paulista",
	AddressNumber: "1000",
	Province:      "Bela Vista",
	PostalCode:    "01310100",
})
if err != nil {
	return err
}
if sub.AccessToken != nil {
	// Grave a chave única no seu cofre imediatamente.
	_ = saveToVault(sub.ID, sub.AccessToken.APIKey.Reveal())
}
```

## Conta Escrow (`client.Accounts`)

- `GetDefaultEscrowConfig(ctx)` / `SaveDefaultEscrowConfig(ctx, in)`: configura a política padrão de escrow da conta raiz.
- `GetEscrowConfig(ctx, accountID)` / `SaveEscrowConfig(ctx, accountID, in)`: configura escrow por subconta.
- `GetPaymentEscrow(ctx, paymentID)` / `FinishEscrow(ctx, escrowID)`: consulta o estado de custódia de uma cobrança e libera os valores retidos.

## Minha Conta, Taxas, BC Protege+ e Documentos White Label (`client.MyAccount`)

- Dados comerciais e checkout: `GetCommercialInfo`, `UpdateCommercialInfo`, `GetPaymentCheckoutConfig`, `SavePaymentCheckoutConfig` (upload de logo em stream).
- Consulta cadastral e operacional: `GetAccountNumber`, `GetFees` (tabela completa e tipada de taxas de boleto, cartão, Pix, transferências, notificações, Serasa, nota fiscal, antecipação e negativação), `GetStatus`, `ListWallets`, `Delete`.
- BC Protege+ (permissão de abertura): `GetAccountOpeningPermission`, `QueryAccountOpeningPermission`.
- Documentos White Label: `ListDocuments`, `UploadDocument`, `GetDocumentFile`, `UpdateDocumentFile`, `DeleteDocumentFile`.

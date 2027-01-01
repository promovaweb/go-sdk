# Notas Fiscais e Informações Fiscais

O SDK cobre emissão e gestão de notas fiscais de serviço (`client.Invoices`) e
toda a configuração fiscal da conta (`client.FiscalInfo`), incluindo certificado
digital, serviços municipais, Portal Nacional e códigos tributários.

## Notas fiscais (`client.Invoices`)

- `Create(ctx, in)`: agenda ou cria uma nota fiscal vinculada a cobrança, parcelamento ou cliente avulso.
- `Get(ctx, id)` / `List(ctx, opts)` / `All(ctx, opts)`: consulta e pagina notas por data efetiva (`EffectiveDateFrom` / `EffectiveDateTo`), cliente, cobrança, parcelamento, status ou referência externa.
- `Update(ctx, id, in)`: altera descrição, observações, valores, data efetiva ou impostos antes da emissão.
- `Authorize(ctx, id)`: solicita a emissão imediata da nota agendada.
- `Cancel(ctx, id, in)`: cancela a nota (com opção `CancelOnlyOnAsaas`).

Os campos tributários completos de `InvoiceTaxes` (alíquotas `ISS`, `COFINS`, `CSLL`, `INSS`, `IR`, `PIS`, além dos campos da reforma tributária como `OperationPis`, `OperationCofins`, `TaxSituationCode`, `TaxClassificationCode`, `RealEstateInfo`, `EstimatedTaxInfo` e `ReferencedInvoiceAccessKeyList`) são compartilhados com a configuração de notas em assinaturas (`client.Subscriptions`).

```go
effDate, _ := asaas.ParseDate("2026-06-30")
payID := "pay_000005123456"
inv, _, err := client.Invoices.Create(ctx, asaas.InvoiceCreate{
	Payment:              &payID,
	ServiceDescription:   "Assinatura mensal de software",
	Observations:         "Referente a junho/2026",
	Value:                mustBRL(19900),
	EffectiveDate:        effDate,
	MunicipalServiceName: "Desenvolvimento de software",
	Taxes: asaas.InvoiceTaxesInput{
		RetainISS: false,
		ISS:       mustDecimal("2.00"),
	},
})
```

## Informações fiscais (`client.FiscalInfo`)

- `Get(ctx)` / `Save(ctx, in)`: lê e grava as credenciais e parâmetros fiscais da conta via `multipart/form-data`. Senha da prefeitura (`Password`), token (`AccessToken`) e senha do certificado A1 (`CertificatePassword`) usam `asaas.Secret`, e o certificado digital (`CertificateFile`) é enviado em stream via `UploadFile`.
- `GetMunicipalOptions(ctx)`: consulta os requisitos específicos da prefeitura do município da conta.
- `UpdateNationalPortal(ctx, in)`: habilita ou desabilita emissão pelo Portal Nacional de NFS-e.
- `ListServices`, `ListFederalServiceCodes`, `ListNBSCodes`, `ListOperationIndicatorCodes`, `ListTaxClassificationCodes`, `ListTaxSituationCodes`: listas paginadas de tabelas fiscais oficiais.
- `GetPreferences(ctx)` / `UpdatePreferences(ctx, in)`: lê e atualiza preferências padrão de emissão e descrições de retenção.

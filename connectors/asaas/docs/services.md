# Catálogo de Serviços e Métodos

O cliente `asaas.Client` cobre todas as 224 operações documentadas no OpenAPI v3
do Asaas, organizadas nos 26 serviços abaixo.

## Serviços de cobrança e recebimento

- **`client.Customers`** (7 operações): `Get`, `List`, `All`, `Create`, `Update`, `Delete`, `Restore`, `ListNotifications`, `AllNotifications`.
- **`client.Payments`** (34 operações): `Get`, `List`, `All`, `Create`, `CreateWithCreditCard`, `Update`, `Delete`, `Restore`, `Status`, `BillingInfo`, `ViewingInfo`, `IdentificationField`, `PixQRCode`, `Limits`, `Simulate`, `PayWithCreditCard`, `PayWithCard`, `CaptureAuthorized`, `ReceiveInCash`, `UndoReceivedInCash`, `Refund`, `RefundBankSlip`, `ListRefunds`, `ListDocuments`, `UploadDocument`, `GetDocument`, `UpdateDocument`, `DeleteDocument`, `ListPaidSplits`, `AllPaidSplits`, `GetPaidSplit`, `ListReceivedSplits`, `AllReceivedSplits`, `GetReceivedSplit`, `ListContractualEffectRestrictions`, e `client.Payments.Lean` (`Get`, `List`, `All`, `Create`, `Update`, `Delete`, `Restore`, `Status`, `BillingInfo`, `ViewingInfo`, `PayWithCreditCard`, `ReceiveInCash`, `UndoReceivedInCash`, `Refund`).
- **`client.Installments`** (9 operações): `Get`, `List`, `All`, `Create`, `CreateWithCreditCard`, `Delete`, `ListPayments`, `AllPayments`, `DownloadPaymentBook`, `Refund`, `UpdateSplits`, `DeletePayments`.
- **`client.CreditCards`** (3 operações): `Tokenize`, `GetPreAuthorizationConfig`, `UpdatePreAuthorizationConfig`.
- **`client.Subscriptions`** (14 operações): `Get`, `List`, `All`, `Create`, `CreateWithCreditCard`, `Update`, `UpdateCreditCard`, `Delete`, `ListPayments`, `AllPayments`, `DownloadPaymentBook`, `ListInvoices`, `AllInvoices`, `GetInvoiceSettings`, `CreateInvoiceSettings`, `UpdateInvoiceSettings`, `DeleteInvoiceSettings`.
- **`client.PaymentLinks`** (11 operações): `Get`, `List`, `All`, `Create`, `Update`, `Delete`, `Restore`, `ListImages`, `AddImage`, `GetImage`, `DeleteImage`, `SetMainImage`.
- **`client.Checkouts`** (2 operações): `Create`, `Cancel`.

## Pix, transferências e financeiro

- **`client.Pix`** (25 operações incluindo sub-serviços): `ListKeys`, `AllKeys`, `GetKey`, `CreateKey`, `DeleteKey`, `GetExternalKey`, `GetTokenBucket`, `CreateStaticQRCode`, `DeleteStaticQRCode`, `DecodeQRCode`, `PayQRCode`, `ListTransactions`, `AllTransactions`, `CancelTransaction`.
  - **`client.Pix.Automatic`**: `CreateImmediateQRCode`, `CreateAuthorization`, `ListAuthorizations`, `AllAuthorizations`, `GetAuthorization`, `CancelAuthorization`, `ListPaymentInstructions`, `AllPaymentInstructions`, `GetPaymentInstruction`, `CancelPaymentInstruction`, `RetryPaymentInstruction`.
  - **`client.Pix.Recurring`**: `List`, `All`, `Get`, `Cancel`, `ListItems`, `AllItems`, `CancelItem`.
- **`client.Transfers`** (5 operações): `Get`, `List`, `All`, `Create`, `CreateInternal`, `Cancel`.
- **`client.Bills`** (5 operações): `Get`, `List`, `All`, `Create`, `Simulate`, `Cancel`.
- **`client.Anticipations`** (8 operações): `Get`, `List`, `All`, `Create`, `Simulate`, `Cancel`, `GetLimits`, `GetConfiguration`, `UpdateConfiguration`.
- **`client.Finance`** (4 operações): `GetBalance`, `GetPaymentStatistics`, `GetSplitStatistics`, `ListTransactions`, `AllTransactions`.

## Fiscal, contas, webhooks e cobrança judicial

- **`client.Invoices`** (6 operações): `Get`, `List`, `All`, `Create`, `Update`, `Authorize`, `Cancel`.
- **`client.FiscalInfo`** (12 operações): `Get`, `Save`, `GetMunicipalOptions`, `UpdateNationalPortal`, `ListServices`, `ListFederalServiceCodes`, `ListNBSCodes`, `ListOperationIndicatorCodes`, `ListTaxClassificationCodes`, `ListTaxSituationCodes`, `GetPreferences`, `UpdatePreferences`.
- **`client.Accounts`** (15 operações): `Get`, `List`, `All`, `Create`, `Delete`, `ResendActivationLink`, `ListAccessTokens`, `CreateAccessToken`, `UpdateAccessToken`, `DeleteAccessToken`, `GetDefaultEscrowConfig`, `SaveDefaultEscrowConfig`, `GetEscrowConfig`, `SaveEscrowConfig`, `GetPaymentEscrow`, `FinishEscrow`.
- **`client.MyAccount`** (16 operações): `GetCommercialInfo`, `UpdateCommercialInfo`, `GetPaymentCheckoutConfig`, `SavePaymentCheckoutConfig`, `GetAccountNumber`, `GetFees`, `GetStatus`, `Delete`, `ListWallets`, `GetAccountOpeningPermission`, `QueryAccountOpeningPermission`, `ListDocuments`, `UploadDocument`, `GetDocumentFile`, `UpdateDocumentFile`, `DeleteDocumentFile`.
- **`client.Webhooks`** (6 operações): `Get`, `List`, `All`, `Create`, `Update`, `Delete`, `RemoveBackoff`.
- **`client.Notifications`** (2 operações): `Update`, `UpdateBatch`.
- **`client.Dunnings`** (9 operações): `Get`, `List`, `All`, `Create`, `Simulate`, `Cancel`, `ResendDocuments`, `ListAvailablePayments`, `ListHistory`, `ListPartialPayments`.
- **`client.CreditBureau`** (3 operações): `Get`, `List`, `All`, `Create`.
- **`client.Chargebacks`** (3 operações): `List`, `All`, `GetByPayment`, `CreateDispute`.
- **`client.MobileRecharges`** (5 operações): `Get`, `List`, `All`, `Create`, `Cancel`, `FindProvider`.
- **`client.Sandbox`** (10 operações, protegidas por `ErrSandboxOnly` em `Production`): `ApproveAccount`, `UpdateAccountOpeningPermissionStatus`, `ConfirmPayment`, `ForceOverdue`, `SimulateChargeback`, `SimulateChargebackDispute`, `SimulateChargebackDisputeWin`, `SimulateChargebackDisputeLose`, `ConfirmRefund`, `FailRefund`.

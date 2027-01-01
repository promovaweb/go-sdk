# Cobertura dos testes de Sandbox

Este documento classifica todas as **224 operações** do contrato em [PKGSPEC.md](../PKGSPEC.md) quanto à execução nos testes opcionais contra o Sandbox real (`//go:build sandbox`, executados com `make test-sandbox`).

`testada` marca apenas operações cujo subteste obteve `PASS` em execução real no Sandbox.

## Resumo

| Status | Quantidade |
| --- | --- |
| `testada` | 120 |
| `depende de permissão` | 11 |
| `não executada` | 93 |
| **Total** | **224** |

## Grupos de execução (`-run`)

Cada grupo foi projetado para rodar em até 60 s contra o Sandbox:

- `TestSandboxRead` (`sandbox_test.go`): leituras básicas dos serviços principais.
- `TestSandboxCustomersAndPayments` (`sandbox_customers_payments_test.go`): clientes, cobranças Pix/boleto, lean payments, documentos, simulações do `SandboxService` e estornos.
- `TestSandboxCardsAndInstallments` (`sandbox_cards_installments_test.go`): cartão de teste publicado pelo Asaas, tokenização, parcelamentos, carnê PDF, assinatura com cartão e simulação de chargeback.
- `TestSandboxSubscriptionsLinksCheckout` (`sandbox_subscriptions_links_checkout_test.go`): assinaturas, configurações de nota fiscal, links de pagamento, imagens e checkout.
- `TestSandboxPixAndWebhooks` (`sandbox_pix_webhooks_test.go`): Pix (leitura de chaves, QR Code estático, decodificação), webhooks desligados em `example.com` e notificações.
- `TestSandboxFinanceFiscalMisc` (`sandbox_finance_fiscal_misc_test.go`): financeiro, antecipação (simulação e limites), contas a pagar (simulação e listagem), notas fiscais e informações fiscais (leitura), negativação (simulação e listagem), birô de crédito, chargebacks, recargas e leitura de conta.

## Operações proibidas no Sandbox

Os testes nunca executam: `MyAccount.Delete`, qualquer alteração ou remoção de dados, documentos, tokens, taxas ou configurações da conta principal, criação ou remoção de subcontas, remoção de chaves Pix não criadas pelo teste, transferências, pagamentos de conta, recargas reais ou reenvio de mensagens a pessoas.

## Matriz das 224 operações

| Método e caminho | Função | Status | Motivo |
| --- | --- | --- | --- |
| `DELETE /accounts/{id}` | `AccountsService.Delete` | `não executada` | Remoção de subconta proibida pela política de sandbox. |
| `DELETE /accounts/{id}/accessTokens/{accessTokenId}` | `AccountsService.DeleteAccessToken` | `não executada` | Remoção de token de subconta proibida pela política de sandbox. |
| `DELETE /customers/{id}` | `CustomersService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /installments/{id}` | `InstallmentsService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /installments/{id}/payments` | `InstallmentsService.DeletePayments` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /lean/payments/{id}` | `LeanPaymentsService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /myAccount/` | `MyAccountService.Delete` | `não executada` | Exclui a conta principal (estritamente proibido). |
| `DELETE /myAccount/documents/files/{id}` | `MyAccountService.DeleteDocumentFile` | `não executada` | Remove documento da conta principal (proibido pela política de sandbox). |
| `DELETE /paymentLinks/{id}` | `PaymentLinksService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /paymentLinks/{paymentLinkId}/images/{imageId}` | `PaymentLinksService.DeleteImage` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /payments/{id}` | `PaymentsService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /payments/{id}/documents/{documentId}` | `PaymentsService.DeleteDocument` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /pix/addressKeys/{id}` | `PixService.DeleteKey` | `não executada` | Não executada porque o sandbox rejeita DELETE imediato em chave EVP AWAITING_ACTIVATION e o teste nunca apaga chaves pré-existentes. |
| `DELETE /pix/automatic/authorizations/{id}` | `PixAutomaticService.CancelAuthorization` | `não executada` | Exige ID de autorização Pix Automático criada. |
| `DELETE /pix/qrCodes/static/{id}` | `PixService.DeleteStaticQRCode` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /subscriptions/{id}` | `SubscriptionsService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `DELETE /subscriptions/{id}/invoiceSettings` | `SubscriptionsService.DeleteInvoiceSettings` | `não executada` | Aguardando PASS de Subscriptions.CreateInvoiceSettings na próxima rodada. |
| `DELETE /transfers/{id}/cancel` | `TransfersService.Cancel` | `não executada` | Exige transferência agendada real; o teste não realiza transferências. |
| `DELETE /webhooks/{id}` | `WebhooksService.Delete` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |
| `GET /accounts` | `AccountsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /accounts/{id}` | `AccountsService.Get` | `não executada` | Exige ID de subconta criada; criação de subcontas é proibida pela política de sandbox. |
| `GET /accounts/{id}/accessTokens` | `AccountsService.ListAccessTokens` | `não executada` | Opera sobre tokens de subconta; teste não cria subcontas nem manipula tokens. |
| `GET /accounts/{id}/escrow` | `AccountsService.GetEscrowConfig` | `não executada` | Exige subconta; criação de subconta proibida. |
| `GET /accounts/escrow` | `AccountsService.GetDefaultEscrowConfig` | `não executada` | Condição da conta sandbox: GET /v3/accounts/escrow retornou 404 (conta sem configuração padrão de escrow); teste pula em 404. |
| `GET /anticipations` | `AnticipationsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /anticipations/{id}` | `AnticipationsService.Get` | `não executada` | Exige ID de antecipação real; o teste não contrata antecipações. |
| `GET /anticipations/configurations` | `AnticipationsService.GetConfiguration` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /anticipations/limits` | `AnticipationsService.Limits` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /bill` | `BillsService.List` | `depende de permissão` | Permissão de pagamento de contas (bill) ausente na chave sandbox (403 insufficient_permission). |
| `GET /bill/{id}` | `BillsService.Get` | `não executada` | Exige ID de pagamento de conta criado; o teste não paga contas reais. |
| `GET /chargebacks/` | `ChargebacksService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /creditBureauReport` | `CreditBureauService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /creditBureauReport/{id}` | `CreditBureauService.Get` | `não executada` | Exige ID de consulta Serasa criada. |
| `GET /creditCard/preAuthorization/config` | `CreditCardsService.GetPreAuthorizationConfig` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /customers` | `CustomersService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /customers/{id}` | `CustomersService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /customers/{id}/notifications` | `CustomersService.ListNotifications` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /finance/balance` | `FinanceService.Balance` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /finance/payment/statistics` | `FinanceService.PaymentStatistics` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /finance/split/statistics` | `FinanceService.SplitStatistics` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /financialTransactions` | `FinanceService.ListTransactions` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /fiscalInfo/` | `FiscalInfoService.Get` | `não executada` | Condição da conta sandbox: GET /v3/fiscalInfo/ retornou 404 (conta sem informações fiscais configuradas); teste pula em 404. |
| `GET /fiscalInfo/federalServiceCodes` | `FiscalInfoService.ListFederalServiceCodes` | `não executada` | Falha do Asaas sandbox: GET /v3/fiscalInfo/federalServiceCodes retornou HTTP 500 (caminho/parâmetros conferidos no OpenAPI); teste pula em 500. |
| `GET /fiscalInfo/municipalOptions` | `FiscalInfoService.GetMunicipalOptions` | `não executada` | Falha do Asaas sandbox: GET /v3/fiscalInfo/municipalOptions retornou HTTP 500 (caminho/parâmetros conferidos no OpenAPI); teste pula em 500. |
| `GET /fiscalInfo/nbsCodes` | `FiscalInfoService.ListNBSCodes` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /fiscalInfo/operationIndicatorCodes` | `FiscalInfoService.ListOperationIndicatorCodes` | `não executada` | Falha do Asaas sandbox: GET /v3/fiscalInfo/operationIndicatorCodes retornou HTTP 500 (caminho/parâmetros conferidos no OpenAPI); teste pula em 500. |
| `GET /fiscalInfo/preferences` | `FiscalInfoService.GetPreferences` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /fiscalInfo/services` | `FiscalInfoService.ListServices` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /fiscalInfo/taxClassificationCodes` | `FiscalInfoService.ListTaxClassificationCodes` | `não executada` | Falha do Asaas sandbox: GET /v3/fiscalInfo/taxClassificationCodes retornou HTTP 500 (caminho/parâmetros conferidos no OpenAPI); teste pula em 500. |
| `GET /fiscalInfo/taxSituationCodes` | `FiscalInfoService.ListTaxSituationCodes` | `não executada` | Falha do Asaas sandbox: GET /v3/fiscalInfo/taxSituationCodes retornou HTTP 500 (caminho/parâmetros conferidos no OpenAPI); teste pula em 500. |
| `GET /installments` | `InstallmentsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /installments/{id}` | `InstallmentsService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /installments/{id}/paymentBook` | `InstallmentsService.PaymentBook` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /installments/{id}/payments` | `InstallmentsService.ListPayments` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /invoices` | `InvoicesService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /invoices/{id}` | `InvoicesService.Get` | `não executada` | Exige ID de nota fiscal existente; emissão depende de configuração fiscal da conta principal. |
| `GET /lean/payments` | `LeanPaymentsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /lean/payments/{id}` | `LeanPaymentsService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /mobilePhoneRecharges` | `MobileRechargesService.List` | `depende de permissão` | Permissão de recarga de celular (mobilePhoneRecharge) ausente na chave sandbox (403 insufficient_permission). |
| `GET /mobilePhoneRecharges/{id}` | `MobileRechargesService.Get` | `não executada` | Exige ID de recarga real criada. |
| `GET /mobilePhoneRecharges/{phoneNumber}/provider` | `MobileRechargesService.FindProvider` | `depende de permissão` | Permissão de consulta de operadora (mobilePhoneRecharge) ausente na chave sandbox (403 insufficient_permission). |
| `GET /myAccount/accountNumber` | `MyAccountService.GetAccountNumber` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/accountOpeningPermission/` | `MyAccountService.GetAccountOpeningPermission` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/commercialInfo/` | `MyAccountService.GetCommercialInfo` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/documents` | `MyAccountService.ListDocuments` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/documents/files/{id}` | `MyAccountService.GetDocumentFile` | `não executada` | Exige ID de documento da conta principal; teste não envia nem altera documentos da conta. |
| `GET /myAccount/fees/` | `MyAccountService.GetFees` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/paymentCheckoutConfig/` | `MyAccountService.GetPaymentCheckoutConfig` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /myAccount/status/` | `MyAccountService.GetStatus` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentDunnings` | `DunningsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentDunnings/{id}` | `DunningsService.Get` | `não executada` | Exige ID de negativação criada; o teste não negativa clientes reais. |
| `GET /paymentDunnings/{id}/history` | `DunningsService.ListHistory` | `não executada` | Exige ID de negativação criada. |
| `GET /paymentDunnings/{id}/partialPayments` | `DunningsService.ListPartialPayments` | `não executada` | Exige ID de negativação criada. |
| `GET /paymentDunnings/paymentsAvailableForDunning` | `DunningsService.ListAvailablePayments` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentLinks` | `PaymentLinksService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentLinks/{id}` | `PaymentLinksService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentLinks/{id}/images` | `PaymentLinksService.ListImages` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /paymentLinks/{paymentLinkId}/images/{imageId}` | `PaymentLinksService.GetImage` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments` | `PaymentsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}` | `PaymentsService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/billingInfo` | `PaymentsService.BillingInfo` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/chargeback` | `ChargebacksService.GetByPayment` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/contractualEffectRestrictions` | `PaymentsService.ListContractualEffectRestrictions` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/documents` | `PaymentsService.ListDocuments` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/documents/{documentId}` | `PaymentsService.GetDocument` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/escrow` | `AccountsService.GetPaymentEscrow` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/identificationField` | `PaymentsService.IdentificationField` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/pixQrCode` | `PaymentsService.PixQRCode` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/refunds` | `PaymentsService.ListRefunds` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/status` | `PaymentsService.Status` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/{id}/viewingInfo` | `PaymentsService.ViewingInfo` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/limits` | `PaymentsService.Limits` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/splits/paid` | `PaymentsService.ListPaidSplits` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/splits/paid/{id}` | `PaymentsService.GetPaidSplit` | `não executada` | Exige ID de split pago existente; o teste não cria splits reais com terceiros. |
| `GET /payments/splits/received` | `PaymentsService.ListReceivedSplits` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /payments/splits/received/{id}` | `PaymentsService.GetReceivedSplit` | `não executada` | Exige ID de split recebido existente; o teste não cria splits reais com terceiros. |
| `GET /pix/addressKeys` | `PixService.ListKeys` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /pix/addressKeys/{id}` | `PixService.GetKey` | `não executada` | Não executada porque Pix.CreateKey gera chave em AWAITING_ACTIVATION que não pode ser apagada imediatamente. |
| `GET /pix/addressKeys/external` | `PixService.LookupExternalKey` | `não executada` | Exige chave Pix externa real no DICT; não consulta dados de terceiros. |
| `GET /pix/automatic/authorizations` | `PixAutomaticService.ListAuthorizations` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /pix/automatic/authorizations/{id}` | `PixAutomaticService.GetAuthorization` | `não executada` | Exige ID de autorização Pix Automático criada. |
| `GET /pix/automatic/paymentInstructions` | `PixAutomaticService.ListPaymentInstructions` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /pix/automatic/paymentInstructions/{id}` | `PixAutomaticService.GetPaymentInstruction` | `não executada` | Exige ID de instrução de pagamento Pix Automático existente. |
| `GET /pix/tokenBucket/addressKey` | `PixService.TokenBucket` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /pix/transactions` | `PixService.ListTransactions` | `depende de permissão` | Permissão de leitura de transações Pix (pix:transactions) ausente na chave sandbox (403 insufficient_permission). |
| `GET /pix/transactions/{id}` | `PixService.GetTransaction` | `não executada` | Exige ID de transação Pix real; o teste não executa pagamentos Pix. |
| `GET /pix/transactions/recurrings` | `PixRecurringService.List` | `depende de permissão` | Permissão de recorrências Pix (pix:recurrings) ausente na chave sandbox (403 insufficient_permission). |
| `GET /pix/transactions/recurrings/{id}` | `PixRecurringService.Get` | `não executada` | Exige ID de recorrência Pix existente; o teste não cria transferências Pix. |
| `GET /pix/transactions/recurrings/{id}/items` | `PixRecurringService.ListItems` | `não executada` | Exige ID de recorrência Pix existente. |
| `GET /subscriptions` | `SubscriptionsService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /subscriptions/{id}` | `SubscriptionsService.Get` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `GET /subscriptions/{id}/invoices` | `SubscriptionsService.ListInvoices` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `GET /subscriptions/{id}/invoiceSettings` | `SubscriptionsService.GetInvoiceSettings` | `não executada` | Aguardando PASS de Subscriptions.CreateInvoiceSettings na próxima rodada. |
| `GET /subscriptions/{id}/paymentBook` | `SubscriptionsService.PaymentBook` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `GET /subscriptions/{id}/payments` | `SubscriptionsService.ListPayments` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `GET /transfers` | `TransfersService.List` | `depende de permissão` | Permissão de leitura de transferências (transfer) ausente na chave sandbox (403 insufficient_permission em TestSandboxRead/Transfers.List). |
| `GET /transfers/{id}` | `TransfersService.Get` | `não executada` | Exige ID de transferência criada; o teste não realiza transferências reais. |
| `GET /wallets/` | `MyAccountService.ListWallets` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /webhooks` | `WebhooksService.List` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `GET /webhooks/{id}` | `WebhooksService.Get` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |
| `POST /accounts` | `AccountsService.Create` | `não executada` | Criação de subconta proibida pela política de sandbox. |
| `POST /accounts/{id}/accessTokens` | `AccountsService.CreateAccessToken` | `não executada` | Criação de token de subconta proibida pela política de sandbox. |
| `POST /accounts/{id}/escrow` | `AccountsService.SaveEscrowConfig` | `não executada` | Altera configuração de escrow de subconta. |
| `POST /accounts/{id}/resendActivationLink` | `AccountsService.ResendActivationLink` | `não executada` | Reenvia mensagem de ativação a pessoas (proibido pela política de sandbox). |
| `POST /accounts/escrow` | `AccountsService.SaveDefaultEscrowConfig` | `não executada` | Altera configuração de escrow da conta principal (proibido pela política de sandbox). |
| `POST /anticipations` | `AnticipationsService.Create` | `não executada` | Contrata antecipação real de recebíveis. |
| `POST /anticipations/{id}/cancel` | `AnticipationsService.Cancel` | `não executada` | Exige antecipação real criada. |
| `POST /anticipations/simulate` | `AnticipationsService.Simulate` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /bill` | `BillsService.Create` | `não executada` | Efetiva pagamento de conta real (proibido pela política de sandbox). |
| `POST /bill/{id}/cancel` | `BillsService.Cancel` | `não executada` | Exige pagamento de conta real criado. |
| `POST /bill/simulate` | `BillsService.Simulate` | `depende de permissão` | Permissão de simulação de pagamento de contas (bill) ausente na chave sandbox (403 insufficient_permission). |
| `POST /chargebacks/{id}/dispute` | `ChargebacksService.CreateDispute` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /checkouts` | `CheckoutsService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /checkouts/{id}/cancel` | `CheckoutsService.Cancel` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /creditBureauReport` | `CreditBureauService.Create` | `não executada` | Dispara consulta paga de birô de crédito. |
| `POST /creditCard/preAuthorization/config` | `CreditCardsService.UpdatePreAuthorizationConfig` | `não executada` | Altera configuração da conta principal (proibido pela política de sandbox). |
| `POST /creditCard/tokenizeCreditCard` | `CreditCardsService.Tokenize` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /customers` | `CustomersService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /customers/{id}/restore` | `CustomersService.Restore` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /escrow/{id}/finish` | `AccountsService.FinishEscrow` | `não executada` | Encerra garantia escrow real em cobrança de subconta. |
| `POST /fiscalInfo/` | `FiscalInfoService.Save` | `não executada` | Altera informações fiscais da conta principal (proibido pela política de sandbox). |
| `POST /fiscalInfo/nationalPortal` | `FiscalInfoService.UpdateNationalPortal` | `não executada` | Altera integração fiscal do Portal Nacional na conta principal (proibido pela política de sandbox). |
| `POST /fiscalInfo/preferences` | `FiscalInfoService.UpdatePreferences` | `não executada` | Altera preferências fiscais da conta principal (proibido pela política de sandbox). |
| `POST /installments` | `InstallmentsService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /installments/` | `InstallmentsService.CreateWithCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /installments/{id}/refund` | `InstallmentsService.Refund` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /invoices` | `InvoicesService.Create` | `não executada` | Agenda emissão de NFS-e real e depende de configuração fiscal da conta principal. |
| `POST /invoices/{id}/authorize` | `InvoicesService.Authorize` | `não executada` | Autoriza emissão de nota fiscal real na prefeitura. |
| `POST /invoices/{id}/cancel` | `InvoicesService.Cancel` | `não executada` | Exige nota fiscal emitida pelo teste. |
| `POST /lean/payments` | `LeanPaymentsService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /lean/payments/` | `LeanPaymentsService.CreateWithCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /lean/payments/{id}/captureAuthorizedPayment` | `LeanPaymentsService.CaptureAuthorized` | `depende de permissão` | Depende de permissão de pré-autorização de cartão na conta sandbox. |
| `POST /lean/payments/{id}/receiveInCash` | `LeanPaymentsService.ReceiveInCash` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /lean/payments/{id}/refund` | `LeanPaymentsService.Refund` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /lean/payments/{id}/restore` | `LeanPaymentsService.Restore` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /lean/payments/{id}/undoReceivedInCash` | `LeanPaymentsService.UndoReceivedInCash` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /mobilePhoneRecharges` | `MobileRechargesService.Create` | `não executada` | Efetiva recarga de celular real (proibido pela política de sandbox). |
| `POST /mobilePhoneRecharges/{id}/cancel` | `MobileRechargesService.Cancel` | `não executada` | Exige recarga real criada. |
| `POST /myAccount/accountOpeningPermission/query` | `MyAccountService.QueryAccountOpeningPermission` | `não executada` | Dispara consulta/alteração de estado BC Protege+ na conta principal (proibido). |
| `POST /myAccount/commercialInfo/` | `MyAccountService.UpdateCommercialInfo` | `não executada` | Altera dados comerciais da conta principal (proibido pela política de sandbox). |
| `POST /myAccount/documents/{id}` | `MyAccountService.UploadDocument` | `não executada` | Envia documento para a conta principal (proibido pela política de sandbox). |
| `POST /myAccount/documents/files/{id}` | `MyAccountService.UpdateDocumentFile` | `não executada` | Altera documento da conta principal (proibido pela política de sandbox). |
| `POST /myAccount/paymentCheckoutConfig/` | `MyAccountService.SavePaymentCheckoutConfig` | `não executada` | Altera personalização de checkout da conta principal (proibido pela política de sandbox). |
| `POST /paymentDunnings` | `DunningsService.Create` | `não executada` | Cria negativação real (Serasa/protesto). |
| `POST /paymentDunnings/{id}/cancel` | `DunningsService.Cancel` | `não executada` | Exige negativação criada pelo teste. |
| `POST /paymentDunnings/{id}/documents` | `DunningsService.ResendDocuments` | `não executada` | Exige negativação criada pelo teste. |
| `POST /paymentDunnings/simulate` | `DunningsService.Simulate` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /paymentLinks` | `PaymentLinksService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /paymentLinks/{id}/images` | `PaymentLinksService.UploadImage` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /paymentLinks/{id}/restore` | `PaymentLinksService.Restore` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments` | `PaymentsService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/` | `PaymentsService.CreateWithCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/{id}/bankSlip/refund` | `PaymentsService.RefundBankSlip` | `depende de permissão` | Depende de permissão e saldo de boleto liquidado na conta sandbox. |
| `POST /payments/{id}/captureAuthorizedPayment` | `PaymentsService.CaptureAuthorized` | `depende de permissão` | Depende de permissão de pré-autorização de cartão na conta sandbox. |
| `POST /payments/{id}/documents` | `PaymentsService.UploadDocument` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/{id}/payWithCard` | `PaymentsService.PayWithCard` | `depende de permissão` | Depende de habilitação de pagamento com cartão/token na conta sandbox. |
| `POST /payments/{id}/payWithCreditCard` | `PaymentsService.PayWithCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/{id}/receiveInCash` | `PaymentsService.ReceiveInCash` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/{id}/refund` | `PaymentsService.Refund` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |
| `POST /payments/{id}/restore` | `PaymentsService.Restore` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/{id}/undoReceivedInCash` | `PaymentsService.UndoReceivedInCash` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /payments/simulate` | `PaymentsService.Simulate` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /pix/addressKeys` | `PixService.CreateKey` | `não executada` | Chave EVP criada no sandbox entra em AWAITING_ACTIVATION e a API rejeita DELETE imediato com 400 invalid_action; não executada para evitar chaves órfãs na conta. |
| `POST /pix/automatic/authorizations` | `PixAutomaticService.CreateAuthorization` | `não executada` | Cria autorização real de débito Pix Automático (requer fluxo real de pagador/banco). |
| `POST /pix/automatic/paymentInstructions/{id}/retries` | `PixAutomaticService.RetryPaymentInstruction` | `não executada` | Dispara retentativa real de débito Pix Automático. |
| `POST /pix/qrCodes/decode` | `PixService.DecodeQRCode` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /pix/qrCodes/pay` | `PixService.PayQRCode` | `não executada` | Movimenta pagamento Pix real (proibido pela política de sandbox). |
| `POST /pix/qrCodes/static` | `PixService.CreateStaticQRCode` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /pix/transactions/{id}/cancel` | `PixService.CancelTransaction` | `não executada` | Exige transação Pix agendada real; o teste não executa pagamentos Pix. |
| `POST /pix/transactions/recurrings/{id}/cancel` | `PixRecurringService.Cancel` | `não executada` | Exige ID de recorrência Pix existente. |
| `POST /pix/transactions/recurrings/items/{id}/cancel` | `PixRecurringService.CancelItem` | `não executada` | Exige ID de item de recorrência Pix existente. |
| `POST /sandbox/myAccount/accountOpeningPermission/updateStatus` | `SandboxService.UpdateAccountOpeningPermissionStatus` | `não executada` | Altera permissão de abertura da conta principal (proibido pela política de sandbox). |
| `POST /sandbox/myAccount/approve` | `SandboxService.ApproveAccount` | `não executada` | Altera estado de aprovação da conta principal (proibido pela política de sandbox). |
| `POST /sandbox/payment/{id}/chargeback` | `SandboxService.SimulateChargeback` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /sandbox/payment/{id}/chargeback/dispute` | `SandboxService.SimulateChargebackDispute` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /sandbox/payment/{id}/chargeback/dispute/lose` | `SandboxService.SimulateChargebackDisputeLose` | `não executada` | TestSandboxCardsAndInstallments: simula perda da disputa em chargeback criado pelo teste. |
| `POST /sandbox/payment/{id}/chargeback/dispute/win` | `SandboxService.SimulateChargebackDisputeWin` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /sandbox/payment/{id}/confirm` | `SandboxService.ConfirmPayment` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |
| `POST /sandbox/payment/{id}/overdue` | `SandboxService.ForceOverdue` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /sandbox/payment/{id}/refund/confirm` | `SandboxService.ConfirmRefund` | `não executada` | TestSandboxCustomersAndPayments: confirma estorno pendente em cobrança criada pelo teste. |
| `POST /sandbox/payment/{id}/refund/fail` | `SandboxService.FailRefund` | `não executada` | TestSandboxCustomersAndPayments: simula falha de estorno em cobrança criada pelo teste. |
| `POST /subscriptions` | `SubscriptionsService.Create` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `POST /subscriptions/` | `SubscriptionsService.CreateWithCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /subscriptions/{id}/invoiceSettings` | `SubscriptionsService.CreateInvoiceSettings` | `não executada` | Cliente de teste ajustado com email, endereço e CEP fictícios válidos (notificações desligadas); aguardando nova rodada. |
| `POST /subscriptions/{id}/updateCreditCard` | `SubscriptionsService.UpdateCreditCard` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `POST /transfers` | `TransfersService.Create` | `não executada` | Realiza transferência bancária/Pix real (proibido pela política de sandbox). |
| `POST /transfers/` | `TransfersService.CreateInternal` | `não executada` | Realiza transferência interna real entre contas (proibido pela política de sandbox). |
| `POST /webhooks` | `WebhooksService.Create` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |
| `POST /webhooks/{id}/removeBackoff` | `WebhooksService.RemoveBackoff` | `não executada` | Recusa esperada: a API recusa remoção de backoff em configuração inativa ou sem penalização (400 invalid_object); não contabilizada como testada. |
| `PUT /accounts/{id}/accessTokens/{accessTokenId}` | `AccountsService.UpdateAccessToken` | `não executada` | Alteração de token de subconta proibida pela política de sandbox. |
| `PUT /anticipations/configurations` | `AnticipationsService.UpdateConfiguration` | `não executada` | Altera configuração da conta principal (proibido pela política de sandbox). |
| `PUT /customers/{id}` | `CustomersService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /installments/{id}/splits` | `InstallmentsService.UpdateSplits` | `não executada` | Exige walletId de conta recebedora de split; o teste não cria subcontas nem usa carteiras de terceiros. |
| `PUT /invoices/{id}` | `InvoicesService.Update` | `não executada` | Exige nota fiscal agendada pelo teste. |
| `PUT /lean/payments/{id}` | `LeanPaymentsService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /notifications/{id}` | `NotificationsService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /notifications/batch` | `NotificationsService.UpdateBatch` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /paymentLinks/{id}` | `PaymentLinksService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /paymentLinks/{paymentLinkId}/images/{imageId}/setAsMain` | `PaymentLinksService.SetMainImage` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /payments/{id}` | `PaymentsService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /payments/{id}/documents/{documentId}` | `PaymentsService.UpdateDocument` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9b/A9c). |
| `PUT /subscriptions/{id}` | `SubscriptionsService.Update` | `não executada` | Executada dentro de SubscriptionLifecycle; aguardando PASS do subteste completo após ajuste de InvoiceSettings. |
| `PUT /subscriptions/{id}/invoiceSettings` | `SubscriptionsService.UpdateInvoiceSettings` | `não executada` | Teste ajustado para enviar effectiveDatePeriod (exigido pela API real em PUT /subscriptions/{id}/invoiceSettings); aguardando PASS na próxima rodada. |
| `PUT /webhooks/{id}` | `WebhooksService.Update` | `testada` | Confirmada com PASS em execução real no Sandbox Asaas (A9d). |

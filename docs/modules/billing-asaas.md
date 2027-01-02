# `modules/billing/gateway/asaas` — Gateway Asaas para Billing

O módulo `modules/billing/gateway/asaas` (pacote `asaasbilling`) conecta o motor financeiro `modules/billing` à API do Asaas através do conector oficial `connectors/asaas`, sem dependências externas.

## Recursos Suportados

- **Clientes (`EnsureCustomer`)**: reutiliza o ID salvo em `BillingProfile.GatewayCustomerIDs["asaas"]`, pesquisa por `externalReference` ou CPF/CNPJ e cria/atualiza o cadastro no Asaas.
- **Cobranças Avulsas (`CreateCheckout`)**: cria pagamentos PIX, Boleto, Cartão ou `UNDEFINED`, enriquecendo automaticamente o resultado com `PixPayload`/`PixQRCode` (PIX) ou `BoletoLine` (Boleto) e `PaymentURL`.
- **Assinaturas (`CreateSubscription`, `UpdateSubscription`, `CancelSubscription`)**: mapeia `BillingInterval` (`week`, `month`, `quarter`, `semiannual`, `year`) para os ciclos nativos do Asaas (`WEEKLY`, `MONTHLY`, `QUARTERLY`, `SEMIANNUALLY`, `YEARLY`), suporta período de trial via `NextDueDate`, inativação ao fim do período ou exclusão imediata.
- **Reembolsos (`RefundPayment`)**: executa estorno total ou parcial diretamente em centavos (`int64` -> `asaas.Money`).
- **Webhooks Idempotentes (`WebhookHandler`)**: autentica o cabeçalho `asaas-access-token` em tempo constante, impõe isolamento multi-tenant fail-closed (`403` sem tenant) e atualiza faturas e assinaturas no `billing.Service`.

## Mapeamento de Eventos de Webhook

| Evento Asaas | Ação no `billing.Service` |
| --- | --- |
| `PAYMENT_CONFIRMED`, `PAYMENT_RECEIVED` | `MarkInvoicePaid` (idempotente) |
| `PAYMENT_OVERDUE`, `PAYMENT_FAILED` | `MarkInvoiceFailed` (`past_due`) |
| `PAYMENT_CREDIT_CARD_CAPTURE_REFUSED` | `MarkInvoiceFailed` (`past_due`) |
| `PAYMENT_REFUNDED`, `PAYMENT_PARTIALLY_REFUNDED` | `RefundInvoice` |
| `SUBSCRIPTION_DELETED`, `SUBSCRIPTION_INACTIVATED` | `CancelSubscription` |

## Segurança

- **Redação de credenciais**: prefixos de chave de API do Asaas (`$aact_prod_...` e `$aact_hmlg_...`) são mascarados com `[REDACTED]` em qualquer erro retornado pelo gateway.
- **Validação de webhook**: a comparação do token utiliza hash SHA-256 com `subtle.ConstantTimeCompare`, retornando HTTP `401` em caso de ausência ou divergência.
- **Multi-tenant fail-closed**: requisições sem tenant válido resolvido retornam HTTP `403` antes de ler o corpo da requisição.

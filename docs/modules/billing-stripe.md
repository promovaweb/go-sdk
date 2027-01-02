# `modules/billing/gateway/stripe` — Gateway Stripe para Billing

O módulo `modules/billing/gateway/stripe` (pacote `stripebilling`) conecta o motor financeiro `modules/billing` à API do Stripe através do conector oficial `connectors/stripe`, sem dependências externas.

## Recursos Suportados

- **Clientes (`EnsureCustomer`)**: reutiliza o ID salvo em `BillingProfile.GatewayCustomerIDs["stripe"]`, pesquisa por e-mail e cria ou atualiza o cadastro no Stripe.
- **Checkout (`CreateCheckout`)**: cria Stripe Checkout Sessions em modo `payment` (padrão) ou `subscription`, retornando o ID da sessão e a `PaymentURL`.
- **Customer Portal (`CreatePortalURL`)**: cria uma sessão do Stripe Customer Portal usando a URL de retorno informada ou a configurada via `WithReturnURL`.
- **Assinaturas (`CreateSubscription`, `UpdateSubscription`, `CancelSubscription`)**: mapeia `BillingInterval` (`week`, `month`, `quarter`, `semiannual`, `year`) para recorrências nativas do Stripe, suporta período de trial, cupons e cancelamento imediato ou ao fim do período.
- **Reembolsos (`RefundPayment`)**: executa estorno total ou parcial diretamente em `int64` centavos a partir de um `PaymentIntent` (`pi_...`) ou `Charge` (`ch_...`).
- **Webhooks Idempotentes (`WebhookHandler`)**: valida `Stripe-Signature` com proteção anti-replay via `stripe.VerifyWebhookSignature`, impõe isolamento multi-tenant fail-closed (`403` sem tenant) e atualiza faturas e assinaturas no `billing.Service`.

## Mapeamento de Eventos de Webhook

| Evento Stripe | Ação no `billing.Service` |
| --- | --- |
| `invoice.paid` | `MarkInvoicePaid` (idempotente) |
| `checkout.session.completed` | `MarkInvoicePaid` (idempotente) |
| `invoice.payment_failed` | `MarkInvoiceFailed` (`past_due`) |
| `charge.refunded` | `RefundInvoice` |
| `customer.subscription.deleted` | `CancelSubscription` |

## Segurança

- **Redação de credenciais**: chaves `sk_...`, `rk_...` e `whsec_...` são mascaradas com `[REDACTED]` em qualquer erro retornado pelo gateway.
- **Validação de webhook**: a assinatura HMAC-SHA256 do cabeçalho `Stripe-Signature` é verificada em tempo constante com tolerância anti-replay configurável (`WithTolerance`, padrão `5m`), retornando HTTP `401` para assinaturas inválidas ou expiradas.
- **Multi-tenant fail-closed**: requisições sem tenant válido resolvido retornam HTTP `403` antes de ler o corpo da requisição.

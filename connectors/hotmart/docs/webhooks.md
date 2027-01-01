# Webhooks v2.0.0

## Sem assinatura do corpo

A Hotmart **não assina criptograficamente o corpo** do webhook (não há HMAC sobre o payload). A verificação da Hotmart usa apenas o token compartilhado da conta (**Hottok**) no cabeçalho `X-HOTMART-HOTTOK`.

- `VerifyWebhook`, `ParseWebhook` e `ParseWebhookRequest` comparam `X-HOTMART-HOTTOK` em tempo constante (`hmac.Equal`) contra um `hotmart.Secret`.
- O tamanho do corpo é limitado (padrão 1 MiB, configurável com `WithWebhookMaxBytes`), devolvendo `ErrWebhookPayloadTooLarge` se exceder.
- Use `ev.ID` (UUID v4) para deduplicar entregas no seu banco ou fila.

## Eventos suportados (16 eventos v2.0.0)

- Compras (`ev.PurchaseData()`): `PURCHASE_APPROVED`, `PURCHASE_BILLET_PRINTED`, `PURCHASE_CANCELED`, `PURCHASE_CHARGEBACK`, `PURCHASE_COMPLETE`, `PURCHASE_DELAYED`, `PURCHASE_EXPIRED`, `PURCHASE_PROTEST`, `PURCHASE_REFUNDED`.
- Cancelamento de assinatura (`ev.SubscriptionCancellationData()`): `SUBSCRIPTION_CANCELLATION`.
- Troca de plano (`ev.SwitchPlanData()`): `SWITCH_PLAN`.
- Troca de dia de cobrança (`ev.UpdateChargeDateData()`): `UPDATE_SUBSCRIPTION_CHARGE_DATE`.
- Abandono de carrinho (`ev.CartAbandonmentData()`): `PURCHASE_OUT_OF_SHOPPING_CART`.
- Primeiro acesso no Club (`ev.ClubFirstAccessData()`): `CLUB_FIRST_ACCESS`.
- Módulo completo no Club (`ev.ClubModuleCompletedData()`): `CLUB_MODULE_COMPLETED`.
- Logística de produto físico (`ev.OrderFulfillmentData()`): `ORDER_FULFILLMENT`.

Eventos futuros ou desconhecidos continuam sendo aceitos sem erro com o payload preservado em `ev.Data` (`json.RawMessage`).

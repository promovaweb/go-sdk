# Catálogo de serviços e operações

O `hotmart-sdk-go` 0.1.0 cobre **todas as 55 operações** documentadas da API Hotmart Developers em 11 serviços no `Client`:

| Serviço | Operações | Destaques |
| --- | --- | --- |
| `Client.Sales` | 7 | `History`, `AllHistory`, `Summary`, `Users`, `Commissions`, `PriceDetails`, `Refund`, `GenerateBillet` |
| `Client.Subscriptions` | 11 | `List`, `All`, `Summary`, `Transactions`, `Purchases`, `Cancel`, `CancelBatch`, `Reactivate`, `ReactivateBatch`, `ChangeDueDay`, `ListSwitchPlans`, `SwitchPlan` |
| `Client.Negotiate` | 1 | `Generate` (boleto/Pix para parcelas em atraso) |
| `Client.PaymentLinks` | 6 | `List`, `All`, `Create`, `CreateOffer`, `CreatePlan`, `ChargeByValue`, `ChargeByOffer` |
| `Client.Products` | 4 | `List`, `All`, `Offers`, `Plans`, `UpdateConfiguration` |
| `Client.Coupons` | 3 | `Create`, `List`, `All`, `Delete` |
| `Client.Club` | 5 | `Modules`, `Pages` (v2), `PagesV1` (v1 legado), `Users`, `AllUsers`, `UserLessons` |
| `Client.Tickets` | 2 | `EventInfo`, `Participants`, `AllParticipants` |
| `Client.User` | 1 | `Me` |
| `Client.Accounts` | 1 | `Info` (consulta GraphQL em `/accounts/api/v1/info`) |
| `Client.PhysicalProducts` | 14 | Produtos v1/v2/lote, status, variações, credenciais, webhooks e envios/rastreio (parceiros autorizados) |

## Regras importantes de domínio

- **Reativação com cobrança (`Reactivate` / `ReactivateBatch`)**: exige `Charge *bool` explícito (`new(true)` ou `new(false)`). Passar `nil` retorna erro antes da chamada HTTP, evitando cobrança imediata acidental por padrão.
- **Lotes**: `CancelBatch`, `ReactivateBatch` e `PhysicalProducts.CreateBatch` retornam listas separadas de itens com sucesso e itens com falha.
- **Grafias duplas nos enums**: os enums são strings abertas (preservam valores desconhecidos). A REST usa `CANCELLED_BY_CUSTOMER`, `CANCELLED_BY_SELLER`, `CANCELLED_BY_ADMIN` e `UNDER_ANALISYS`; os Webhooks v2 usam `CANCELED_BY_CUSTOMER`, `CANCELED_BY_VENDOR`, `CANCELED_BY_ADMIN`. Todas as constantes existem no pacote.
- **Objetos tipados vs campos brutos**: todo objeto com propriedades documentadas tem struct Go própria (validado por reflexão contra `openapi/openapi.json` e por `gosdk check openapi-fields`). Permanecem em `json.RawMessage` / `map[string]any` apenas os campos cujo formato a documentação deixa livre: `Coupon.TimeZone`, `ClubPageV2.DripConfig`, `AccountInfoGraphQLRequest.Variables`, `AccountInfoGraphQLResponse.Data`, `AccountInfoGraphQLResponse.Errors`, `PhysicalProductVariant.Attributes`, `WebhookEvent.Data`, `WebhookCartAbandonmentData.Affiliate` e `WebhookOrderFulfillmentData.Shipping`.

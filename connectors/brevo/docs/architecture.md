# Arquitetura

O repositório expõe dois pacotes públicos sem dependências externas:

- `brevo` (raiz): cliente HTTP, autenticação, erros, tipos de valor, webhooks e os 37 serviços da API v3.
- `brevotest`: servidor falso em memória e auxiliares de webhook para testes de aplicações.

## Organização dos arquivos

- `client.go`, `options.go`, `env.go`, `auth.go`, `oauth2.go`: construção do cliente, `WithAPIKey`, `WithPartnerKey` e OAuth 2.0.
- `request.go`, `wire.go`, `retry.go`, `ratelimit.go`, `errors.go`: execução HTTP, codificação segura de `Secret` no fio, redação de credenciais e PII em erros, retry restrito a leituras e `POST /smtp/email` com `IdempotencyKey`, streaming multipart e download.
- `values.go`, `extra.go`, `pagination.go`, `secret.go`, `webhook.go`: `Decimal`, `Nullable[T]`, `ContactIdentifier`, preservação de campos desconhecidos em `Extra`, paginação e verificação de webhooks sem HMAC.
- `models.go`: 584 structs tipados de pedido e resposta correspondentes ao contrato `openapi/openapi.json` (incluindo respostas de `GET /orders` e `GET /webhooks/{webhookId}`), todos com suporte a `null` e `Extra` nas respostas.
- `service_*.go`: 37 arquivos de serviço cobrindo todas as 326 operações (as tags `Companies` e `companies` do OpenAPI são unificadas em `CompaniesService`).

## O que é tipado e o que permanece bruto

- Todo objeto ou lista cujo schema OpenAPI define propriedades possui struct Go próprio (validado por `gosdk check openapi-fields` e `TestOpenAPIFieldsReflection`).
- `map[string]any` e `json.RawMessage` permanecem exclusivamente em campos abertos sem propriedades fixas no contrato (`attributes`, `params`, `metaInfo`, `headers`, `customData`, `linksStats`, `contact_properties`, `event_properties`) e nos campos `Extra` / `Raw` que preservam propriedades futuras da API.

# Arquitetura

## Organização dos arquivos

- **Núcleo HTTP e segurança**: `client.go`, `options.go`, `env.go`, `request.go`, `retry.go`, `ratelimit.go`, `errors.go`, `secret.go`, `values.go`, `pagination.go`.
- **Autenticação OAuth 2.0**: `auth.go`, `oauth2.go` (`TokenStore`, `ClientCredentials`, `AuthorizeURL`, `ExchangeCode`).
- **Webhooks**: `webhook.go` (`VerifyWebhook`, `ParseWebhook`, `ParseWebhookRequest`, 70 eventos) e `webhooks.go` (`WebhooksService`).
- **Serviços de domínio (113 operações)**: `accounts.go`, `myeduzz_sales.go`, `myeduzz_subscriptions.go`, `myeduzz_catalog.go`, `myeduzz_financial.go`, `sun.go`, `nutror.go`, `alpaclass.go`, `blinket.go`, `heycamp.go`, `safevideo.go`.
- **Testes para quem importa o SDK**: `eduzztest/`.
- **Contrato OpenAPI**: `openapi/upstream.json` (arquivo oficial sem edição), `openapi/patches.json` (camada de correções com motivo e link) e `openapi/openapi.json` (contrato normalizado validado por `make openapi-check`, `make openapi-fields` e `TestOpenAPIFieldsReflection`).

## Objetos tipados vs JSON bruto

Todos os objetos cujas propriedades são definidas no OpenAPI possuem structs Go centrais e reutilizadas (`Sale`, `Subscription`, `Product`, `Customer`, `FiscalDocument`, `NutrorCourse`, `NutrorModule`, `BlinketEvent`, `BlinketAttendance`, `HeyCampMember`, `HeyCampPost`, `SafeVideoMedia`, `WebhookSubscription`, etc.). Permanecem em `json.RawMessage` apenas:

- `BlinketAttendance.CustomFields` (objeto aberto sem propriedades no OpenAPI);
- `ErrorItem.Data` (metadados livres de erro);
- `WebhookEvent.Data` (payload polimórfico por evento, com helpers tipados `DecodePing` e `DecodeMyEduzz`).

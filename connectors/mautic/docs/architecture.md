# Arquitetura

O pacote `mautic` é organizado em arquivos focados na raiz do módulo, sem
dependências externas:

- `client.go`, `options.go`, `env.go`: construção do `Client`, normalização de URL base self-hosted e leitura de variáveis `MAUTIC_*`.
- `auth.go`, `oauth2.go`, `secret.go`: `Secret`, Basic/Bearer auth, OAuth 2.0 (`client_credentials`, `authorization_code`, `refresh_token` com rotação, single-flight, `OnToken`, invalidação em 401 e remoção de segredos em erros do endpoint de token).
- `request.go`, `retry.go`, `ratelimit.go`, `errors.go`: transporte HTTP, retries seguros, proteção de redirecionamento, parser dos 3 formatos de erro e `*AcceptedWriteError`.
- `types.go`, `pagination.go`, `crud.go`, `envelopes.go`: tipos tolerantes (`ListMap[T]`, `FlexInt`, `Timestamp`, `EntityFields`, `BatchResult[T]`, objetos aninhados tipados), paginação por offset, base genérica interna `entityCRUD[T, In]` e envelopes tipados.
- `files_io.go`: upload multipart seguro e download em stream com prazo de inatividade.
- `webhook.go`: verificação HMAC-SHA256 base64 e parser multi-evento.
- `contacts.go`, `segments_companies.go`, `campaigns_emails.go`, `forms_points.go`, `webhooks_fields.go`, `content_channels.go`, `reports_admin.go`: os 34 serviços tipados cobrindo todas as 363 rotas da API REST v1.
- `openapi/openapi.json`: contrato em OpenAPI 3.1.0 com links fixos para a tag `7.3.0` do Mautic, validado pelos testes de contrato e reflexão.
- `mautictest/`: servidor falso rigoroso em memória e helpers de assinatura de webhook.

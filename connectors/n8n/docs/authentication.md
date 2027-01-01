# Autenticação

O n8n possui duas superfícies com autenticação independente: a **API Pública** (`/api/v1`) e os **Webhooks** (`/webhook`, `/webhook-test`, `/webhook-waiting`). O SDK mantém essas credenciais isoladas.

## API Pública (`/api/v1`)

- **API Key (padrão recomendado)**: `n8n.WithAPIKey(n8n.NewSecret(key))` envia o header `X-N8N-API-KEY`. Crie a chave no painel da instância em **Settings → n8n API → Create an API key**.
- **Bearer JWT**: `n8n.WithBearerToken(n8n.NewSecret(token))` envia `Authorization: Bearer <token>`.
- **Autenticador customizado**: `n8n.WithAuth(auth)` aceita `APIKeyAuth`, `BearerAuth`, `APIKeyHeader`, `APIKeyQuery`, `BasicAuth` ou `AuthenticatorFunc`.

O `WithHeader` recusa `X-N8N-API-KEY` e `Authorization` para garantir que credenciais sempre passem pelo autenticador e pelo tipo `Secret`.

## Webhooks (`/webhook*`)

Chamadas feitas por `client.Webhooks` **nunca** enviam `X-N8N-API-KEY` nem o autenticador configurado no `Client`. Cada chamada informa sua própria autenticação via `WebhookRequest.Auth`:

- `n8n.WebhookAuthNone()` — nó Webhook público;
- `n8n.WebhookAuthBasic(user, n8n.NewSecret(pass))` — Basic Auth;
- `n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret(val))` — Header Auth;
- `n8n.WebhookAuthBearer(n8n.NewSecret(jwt))` — JWT Auth ou OAuth2 Bearer.

## Proteção de segredos (`Secret`)

Todos os campos sensíveis (API key, dados de credenciais em `CredentialCreate.Data`/`CredentialUpdate.Data`, senhas LDAP, `ClientSecret` OIDC, `SigningPrivateKey` SAML, headers OTel, DSN Sentry, senha Git de promoções e auth de webhook) usam `n8n.Secret`.

- `fmt`, `slog`, `MarshalText` e `json.Marshal` sempre emitem `[REDACTED]`;
- Tags JSON usam `omitzero`, evitando serializar `[REDACTED]` quando o segredo está vazio;
- Se o servidor ecoar uma credencial (crua, URL-escaped ou base64, com 6+ caracteres) ou dado pessoal enviado na resposta de erro, o SDK substitui o valor por `[REDACTED]`. Credenciais menores que 6 bytes não são substituídas para não corromper mensagens comuns.

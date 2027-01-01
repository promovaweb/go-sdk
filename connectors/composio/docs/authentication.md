# Autenticação

A Composio Platform API v3.1 utiliza três esquemas de chave por cabeçalho HTTP. Cada chave é configurada com `composio.Secret` e enviada **apenas nas rotas cujo contrato OpenAPI aceita aquele esquema**:

| Opção | Variável de ambiente | Cabeçalho HTTP | Rotas |
| --- | --- | --- | --- |
| `WithAPIKey` | `COMPOSIO_API_KEY` | `x-api-key` | Rotas de projeto (`ApiKeyAuth` e `ApiKeyAuth \| UserApiKeyAuth`) |
| `WithOrgAPIKey` | `COMPOSIO_ORG_API_KEY` | `x-org-api-key` | Gestão de projetos e uso da organização (`OrgApiKeyAuth`) |
| `WithUserAPIKey` | `COMPOSIO_USER_API_KEY` | `x-user-api-key` | Sessão de usuário e listagem de organizações (`UserApiKeyAuth`) |

## Rotas sem autenticação e URLs pré-assinadas

- `POST /api/v3.1/api_key_revocation` (`no_auth`) nunca recebe cabeçalhos de chave.
- `Files.PutPresigned` nunca envia `x-api-key`, `x-org-api-key`, `x-user-api-key`, `Authorization` nem headers padrão configurados via `WithHeader`, e nunca exibe a URL pré-assinada em erros ou logs.

## Proteção com `Secret`

Todas as chaves e tokens em structs de pedido e resposta usam o tipo `composio.Secret`, que sempre emite `[REDACTED]` em `fmt`, `slog`, `MarshalText` e `MarshalJSON`. Campos opcionais usam `json:"...,omitzero"`. Ao enviar um pedido, o cliente revela os campos `Secret` apenas no corpo HTTP transmitido e os coleta automaticamente para redação caso o servidor os ecôe em um erro.

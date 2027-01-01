# Configuração e ambientes

## Ambientes

| Ambiente | Constante | URL base |
| --- | --- | --- |
| Produção | `hotmart.Production` | `https://developers.hotmart.com` |
| Sandbox | `hotmart.Sandbox` | `https://sandbox.hotmart.com` |

Use `WithSandbox()` ou `WithEnvironment(hotmart.Sandbox)` para apontar para o Sandbox. Um `WithBaseURL(...)` explícito sempre prevalece sobre `WithEnvironment`.

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Função |
| --- | --- |
| `HOTMART_CLIENT_ID` | `client_id` OAuth 2.0 |
| `HOTMART_CLIENT_SECRET` | `client_secret` OAuth 2.0 |
| `HOTMART_BASIC` | Valor `Basic` opcional |
| `HOTMART_ACCESS_TOKEN` | Token Bearer externo (alternativa a client credentials) |
| `HOTMART_TOKEN_URL` | Sobrescreve `DefaultTokenURL` |
| `HOTMART_ENVIRONMENT` | `production` (padrão) ou `sandbox` |
| `HOTMART_BASE_URL` | Sobrescreve a URL base |
| `HOTMART_TIMEOUT` | Prazo por tentativa (ex.: `30s`) |

## Custom Response (`select`)

Todos os endpoints da Hotmart aceitam o parâmetro `select` para retornar apenas campos específicos. Você pode informar `Select` nas structs de filtro ou definir um padrão no cliente via `WithSelect("purchase.transaction", "buyer.email")`.

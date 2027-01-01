# Configuração

## Opções do `NewClient`

| Opção | Padrão | Função |
| --- | --- | --- |
| `WithPersonalToken(Secret)` | — | Personal API Token (`Authorization: pk_...`, sem `Bearer`) |
| `WithOAuthToken(Secret)` | — | Access token OAuth 2.0 (`Authorization: Bearer ...`) |
| `WithAuth(Authenticator)` | — | Autenticador customizado |
| `WithBaseURL(string)` | `https://api.clickup.com` | Sobrescreve a URL base (HTTPS obrigatório; HTTP apenas em loopback) |
| `WithHTTPClient(*http.Client)` | clone de `http.DefaultTransport` | Base de transporte HTTP (copiado sem mutar o original) |
| `WithTimeout(time.Duration)` | `30s` | Prazo por tentativa para requisições JSON |
| `WithUploadIdleTimeout(time.Duration)` | `60s` | Prazo de inatividade para uploads em fluxo de anexos (até 1 GiB) |
| `WithRetry(RetryPolicy)` | 3 tentativas, 200ms..5s | Política de retry para `GET` e `HEAD` |
| `WithMaxResponseBytes(int64)` | `10 MiB` | Limite máximo do corpo de resposta |
| `WithUserAgent(string)` | `clickup-sdk-go/<Version>` | Sobrescreve o header `User-Agent` |
| `WithHeader(name, value)` | — | Header estático extra (recusa `Authorization`, `Host` e `Content-Length`) |
| `WithLogger(*slog.Logger)` | `nil` | Logs em nível `Debug` sem headers, corpos ou query strings |

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Obrigatória | Padrão | Observação |
| --- | --- | --- | --- |
| `CLICKUP_PERSONAL_TOKEN` | sim, sem `CLICKUP_OAUTH_TOKEN` nem option | — | Não pode ser combinada com `CLICKUP_OAUTH_TOKEN` |
| `CLICKUP_OAUTH_TOKEN` | sim, sem `CLICKUP_PERSONAL_TOKEN` nem option | — | Não pode ser combinada com `CLICKUP_PERSONAL_TOKEN` |
| `CLICKUP_BASE_URL` | não | `https://api.clickup.com` | Mesmas regras de `WithBaseURL` |
| `CLICKUP_TIMEOUT` | não | `30s` | Sintaxe de `time.ParseDuration` |

Opções passadas explicitamente em `NewClientFromEnv(opts...)` têm precedência
sobre variáveis de ambiente. O ClickUp não oferece ambiente sandbox dedicado.

# Configuração

## Opções do `Client`

| Opção | Padrão | Descrição |
| --- | --- | --- |
| `WithAPIKey(Secret)` | nenhum | define o cabeçalho `api-key` |
| `WithPartnerKey(Secret)` | nenhum | define o cabeçalho `partner-key` exclusivo para `/corporate/*` |
| `WithAuth(Authenticator)` | nenhum | autenticador customizado (`BearerAuth`, `BasicAuth`, `TokenAuth`, `APIKeyHeader`, `APIKeyQuery`, `AuthenticatorFunc`) |
| `WithBaseURL(string)` | `https://api.brevo.com/v3` | sobrescreve a URL base (exige HTTPS, exceto loopback para testes) |
| `WithHTTPClient(*http.Client)` | cópia segura de `DefaultTransport` | copia o cliente sem mutar o original e impõe política de redirecionamento |
| `WithTimeout(time.Duration)` | `30s` | prazo por tentativa (ou prazo de inatividade em uploads/downloads em fluxo) |
| `WithUserAgent(string)` | `brevo-go/<Version>` | sobrescreve o `User-Agent` |
| `WithHeader(name, value)` | nenhum | cabeçalho extra; recusa `Authorization`, `api-key`, `partner-key`, `Host` e `Content-Length` |
| `WithRetry(RetryPolicy)` | 3 tentativas, 200ms a 5s | política de repetição para leituras e `POST /smtp/email` com `IdempotencyKey` |
| `WithLogger(*slog.Logger)` | `nil` | logs `Debug` com método, caminho, status, duração, tentativa e `request_id` (sem cabeçalhos, query nem corpo) |
| `WithMaxResponseBytes(int64)` | `10 MiB` | limite de bytes por resposta HTTP |

## Variáveis de ambiente (`NewClientFromEnv`)

A Brevo não possui URL separada de sandbox. `NewClientFromEnv` lê apenas:

| Variável | Obrigatória | Padrão |
| --- | --- | --- |
| `BREVO_API_KEY` | sim, sem `BREVO_PARTNER_KEY` ou `WithAuth` | — |
| `BREVO_PARTNER_KEY` | não | — |
| `BREVO_BASE_URL` | não | `https://api.brevo.com/v3` |
| `BREVO_TIMEOUT` | não | `30s` |

Opções passadas explicitamente a `NewClientFromEnv(opts...)` têm precedência sobre as variáveis de ambiente.

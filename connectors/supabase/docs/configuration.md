# Configuração e variáveis de ambiente

## Variáveis de ambiente

| Variável | Construtores | Option equivalente | Padrão |
| --- | --- | --- | --- |
| `SUPABASE_ACCESS_TOKEN` | `NewManagementClientFromEnv` | `WithAccessToken` | — |
| `SUPABASE_MANAGEMENT_BASE_URL` | `NewManagementClientFromEnv` | `WithBaseURL` | `https://api.supabase.com` |
| `SUPABASE_PROJECT_URL` | `NewQueuesClientFromEnv`, `NewFunctionsClientFromEnv` | `WithProjectURL` | — (obrigatória) |
| `SUPABASE_API_KEY` | `NewQueuesClientFromEnv`, `NewFunctionsClientFromEnv` | `WithAPIKey` | — (obrigatória) |
| `SUPABASE_USER_TOKEN` | `NewQueuesClientFromEnv`, `NewFunctionsClientFromEnv` | `WithUserToken` | — |
| `SUPABASE_TIMEOUT` | todos `*FromEnv` | `WithTimeout` | `30s` |

Options passadas explicitamente nos construtores `*FromEnv` sempre têm
precedência sobre as variáveis de ambiente.

## Options compartilhadas (`CommonOption`)

Funcionam em `NewManagementClient`, `NewQueuesClient` e `NewFunctionsClient`:

- `WithBaseURL(rawURL)`: exige HTTPS (HTTP permitido apenas em loopback: `localhost`, `127.0.0.0/8`, `::1`); recusa userinfo, query string e fragment.
- `WithHTTPClient(hc)`: clona o `*http.Client` sem mutar o original e sem usar `http.DefaultClient`.
- `WithTimeout(d)`: prazo por tentativa (ou prazo de inatividade em uploads e downloads em fluxo).
- `WithUserAgent(ua)`: sobrescreve `supabase-sdk-go/<Version>`.
- `WithHeader(name, value)`: adiciona cabeçalho estático (recusa `Authorization`, `apikey`, `Host`, `Content-Length` e caracteres de controle).
- `WithRetry(policy)`: configura `RetryPolicy` para leituras idempotentes.
- `WithLogger(logger)`: registra resumos em nível `Debug` sem cabeçalhos, corpos, SQL ou query strings.
- `WithMaxResponseBytes(n)`: limita o tamanho máximo de resposta (padrão 10 MiB).

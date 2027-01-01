# Configuração

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Obrigatória | Padrão | Option correspondente |
| --- | --- | --- | --- |
| `EDUZZ_ACCESS_TOKEN` | sim, sem `WithAuth` | — | `WithAuth(BearerAuth(...))` |
| `EDUZZ_BASE_URL` | não | `https://api.eduzz.com` | `WithBaseURL` |
| `EDUZZ_TIMEOUT` | não | `30s` | `WithTimeout` |

Options passadas diretamente em `NewClientFromEnv(opts...)` sempre vencem as variáveis de ambiente.

## Options disponíveis

- `WithAuth(auth)` — define `BearerAuth`, `TokenAuth`, etc.
- `WithBaseURL(url)` — exige HTTPS (HTTP permitido apenas em loopback para testes).
- `WithHTTPClient(hc)` — clona o `*http.Client` sem mutar o original.
- `WithTimeout(d)` — prazo por tentativa.
- `WithRetry(policy)` — política de retry para `GET`/`HEAD`/`OPTIONS`.
- `WithUserAgent(ua)` — sobrescreve `eduzz-go/<Version>`.
- `WithHeader(name, value)` — cabeçalho extra (bloqueia `Authorization`, `Host`, `Content-Length`).
- `WithLogger(logger)` — logs `Debug` sem cabeçalhos, corpos ou query strings.
- `WithMaxResponseBytes(n)` — limite máximo do corpo de resposta (padrão 10 MiB).

A Eduzz não oferece ambiente sandbox oficial; para testes locais use o pacote `eduzztest`.

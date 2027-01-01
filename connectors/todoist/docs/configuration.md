# Configuração

## Opções do `NewClient`

| Option | Padrão | Descrição |
| --- | --- | --- |
| `WithToken(Secret)` | nenhum | Personal API Token ou access token Bearer |
| `WithOAuth2(TokenSource)` | nenhum | Autenticação OAuth 2.0 com renovação automática |
| `WithAuth(Authenticator)` | nenhum | Autenticador customizado |
| `WithBaseURL(string)` | `https://api.todoist.com` | Sobrescreve a URL base (HTTPS obrigatório, HTTP apenas em loopback) |
| `WithHTTPClient(*http.Client)` | clone de `http.DefaultTransport` | Copia o cliente HTTP sem mutar o original |
| `WithTimeout(time.Duration)` | `30s` | Prazo por tentativa para chamadas JSON |
| `WithIdleTimeout(time.Duration)` | `60s` | Prazo de inatividade renovado a cada byte em uploads/downloads |
| `WithRetry(RetryPolicy)` | 3 tentativas, 200ms..5s | Política de retry para leituras e Sync com UUID |
| `WithMaxResponseBytes(int64)` | `10 MiB` | Limite de leitura de respostas JSON |
| `WithUserAgent(string)` | `todoist-sdk-go/0.1.0` | Cabeçalho `User-Agent` |
| `WithHeader(name, value)` | nenhum | Cabeçalho extra (bloqueia `Authorization`, `Host`, `Content-Length`) |
| `WithLogger(*slog.Logger)` | `nil` | Log estruturado em nível Debug (sem cabeçalhos, corpos ou query) |

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Obrigatória | Padrão |
| --- | --- | --- |
| `TODOIST_API_TOKEN` | sim (sem `WithToken`/`WithAuth`) | — |
| `TODOIST_BASE_URL` | não | `https://api.todoist.com` |
| `TODOIST_TIMEOUT` | não | `30s` |

O Todoist não oferece ambiente sandbox separado; para testes automatizados use `todoisttest.NewServer(t)` com `WithBaseURL`.

# Configuração

`composio.NewClient(opts ...Option)` aceita opções funcionais seguras para uso concorrente:

- `WithAPIKey(Secret)`: chave de projeto (`x-api-key`).
- `WithOrgAPIKey(Secret)`: chave de organização (`x-org-api-key`).
- `WithUserAPIKey(Secret)`: chave de usuário (`x-user-api-key`).
- `WithAuth(Authenticator)`: autenticador personalizado de fallback.
- `WithBaseURL(string)`: URL base (padrão `https://backend.composio.dev`; HTTPS obrigatório fora de loopback).
- `WithHTTPClient(*http.Client)`: copia o cliente sem mutar o original nem usar `http.DefaultClient`.
- `WithTimeout(time.Duration)`: prazo por tentativa para chamadas padrão (padrão `30s`).
- `WithIdleTimeout(time.Duration)`: prazo de inatividade renovado a cada bloco em `Files.PutPresigned` (padrão `60s`).
- `WithUserAgent(string)`: sobrescreve `composio-sdk-go/<Version>`.
- `WithHeader(name, value)`: adiciona cabeçalho padrão em chamadas à API Composio (rejeita `Authorization`, `Host`, `Content-Length`, `x-api-key`, `x-org-api-key` e `x-user-api-key`, e nunca é enviado para URLs pré-assinadas).
- `WithRetry(RetryPolicy)`: política de repetição para falhas transitórias apenas em requisições de leitura.
- `WithLogger(*slog.Logger)`: logs `Debug` com método, caminho, status, duração, tentativa e `request_id` (sem cabeçalhos, corpos, query strings ou URLs pré-assinadas).
- `WithMaxResponseBytes(int64)`: limite máximo de leitura do corpo de resposta (padrão `10 MiB`).

`NewClientFromEnv` lê `COMPOSIO_API_KEY`, `COMPOSIO_ORG_API_KEY`, `COMPOSIO_USER_API_KEY`, `COMPOSIO_BASE_URL` e `COMPOSIO_TIMEOUT`. Opções explícitas têm precedência sobre variáveis de ambiente.

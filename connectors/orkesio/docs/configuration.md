# Configuração

## Opções de `NewClient`

- `WithBaseURL(rawURL)` (**obrigatória**): Server URL da conta na Orkesio (`https://{subdomain}.orkesio.dev`). Aceita HTTP apenas em endereços loopback (`localhost`, `127.0.0.1`, `::1`) para testes.
- `WithToken(Secret)`: token principal da inbox ou token de acesso.
- `WithInboxID(id)`: identificador `inboxid` alvo.
- `WithAdminToken(Secret)`: `admintoken` para as 11 rotas administrativas.
- `WithTimeout(d)`: prazo por tentativa (padrão `30s`).
- `WithRetry(RetryPolicy)`: política de repetição para métodos seguros (`GET`, `HEAD`, `OPTIONS`).
- `WithHTTPClient(*http.Client)`: clona o cliente sem mutar o original.
- `WithMaxResponseBytes(n)`: limite de bytes por resposta (padrão `10 MiB`).
- `WithUserAgent(ua)`, `WithHeader(k, v)` e `WithLogger(*slog.Logger)`.

## Múltiplas inboxes no mesmo grupo

Use `client.ForInbox(outroInboxID)` para criar uma cópia rasa do cliente
apontando para outra inbox do mesmo grupo sem mutar o cliente original.

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Obrigatória | Padrão | Option |
| --- | --- | --- | --- |
| `ORKESIO_BASE_URL` | sim | | `WithBaseURL` |
| `ORKESIO_TOKEN` | sim, sem `ORKESIO_ADMIN_TOKEN` | | `WithToken` |
| `ORKESIO_INBOX_ID` | sim para rotas da inbox | | `WithInboxID` |
| `ORKESIO_ADMIN_TOKEN` | não | | `WithAdminToken` |
| `ORKESIO_TIMEOUT` | não | `30s` | `WithTimeout` |

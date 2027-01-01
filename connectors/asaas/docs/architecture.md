# Arquitetura

O pacote `asaas` organiza o núcleo HTTP, os tipos de domínio e os serviços de
recurso diretamente na raiz do módulo, sem dependências externas.

## Mapa de arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `client.go` | Struct `Client`, construtor `NewClient` e ligação dos serviços |
| `options.go` | `Option` funcionais, validação de URL, headers, `User-Agent` e concorrência |
| `environment.go` | Ambientes `Production` e `Sandbox` e `ParseEnvironment` |
| `env.go` | `NewClientFromEnv` e variáveis `ASAAS_*` |
| `auth.go` | `Authenticator`, `AuthenticatorFunc` e `APIKeyAuth` (`access_token`) |
| `secret.go` | Tipo `Secret` com redação em logs, `fmt`, JSON e texto |
| `request.go` | Execução interna `Client.do`, timeouts, redirects, decodificação JSON e parsing de erros |
| `retry.go` | `RetryPolicy` (somente leituras seguras `GET`/`HEAD`/`OPTIONS`) |
| `ratelimit.go` | Leitura de `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset` |
| `concurrency.go` | `concurrencyTransport` para o limite opcional de `GET` simultâneos |
| `errors.go` | `*APIError`, `ErrorItem`, `HasCode` e sentinelas HTTP |
| `pagination.go` | `Page[T]`, `ListOptions` (`offset`/`limit` 1 a 100) e iterador `paginate` |
| `money.go` | `Money` (inteiro em centavos, `DefaultCurrency = BRL`, sem `float64`) e `MoneyText` |
| `date.go` | `Date` (data de calendário `AAAA-MM-DD` sem hora e sem fuso) |
| `webhook.go` | `WebhookVerifier` (`asaas-access-token` em tempo constante) e `WebhookEvent` |
| `customers.go` | `CustomersService` e modelos de Clientes (7 operações da API) |
| `asaastest/` | Servidor falso em memória (`NewServer`) e helpers de webhook para testes |
| `openapi/` | Especificação OpenAPI canônica (`openapi.json`), origem (`source.json`) e `CHANGES.md` |
| `pkgspec/` | Especificações numeradas por entrega |

## Padrão de recursos

Cada recurso da API segue o modelo estabelecido em `customers.go`:

- Campos opcionais em structs de criação e atualização usam ponteiros (`*string`, `*bool`, etc.) para diferenciar campo ausente (`nil`) de zero ou string vazia (`new("")`, `new(false)`).
- Enums da API são tipos `string` com constantes conhecidas, aceitando valores novos sem quebrar decodificação.
- IDs no caminho passam sempre por `pathSegments` em `Client.do`, com validação contra vazio, `.` e `..` e escape via `url.PathEscape`.
- Valores monetários usam `Money` e datas sem hora usam `Date`.

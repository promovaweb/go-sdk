# Configuração e ambientes

## Ambientes

| Ambiente | Constante | URL base |
| --- | --- | --- |
| Produção | `asaas.Production` | `https://api.asaas.com/v3` |
| Sandbox | `asaas.Sandbox` | `https://api-sandbox.asaas.com/v3` |

`NewClient` usa `Production` por padrão. Use `WithEnvironment(asaas.Sandbox)`
ou `ASAAS_ENVIRONMENT=sandbox` para apontar ao Sandbox.

`WithBaseURL` (ou `ASAAS_BASE_URL`) sempre vence `WithEnvironment`,
independentemente da ordem das opções. Somente URLs `https://` são aceitas,
exceto endereços de loopback (`localhost`, `127.0.0.0/8`, `::1`) para testes.

## Variáveis de ambiente

Lidas apenas por `NewClientFromEnv`:

| Variável | Padrão | Option equivalente | Função |
| --- | --- | --- | --- |
| `ASAAS_API_KEY` | obrigatória sem `WithAuth` | `WithAuth` | chave enviada no header `access_token` |
| `ASAAS_ENVIRONMENT` | `production` | `WithEnvironment` | seleciona `production` ou `sandbox` |
| `ASAAS_BASE_URL` | URL do ambiente | `WithBaseURL` | sobrescreve a URL base |
| `ASAAS_TIMEOUT` | `30s` | `WithTimeout` | prazo por tentativa (`time.ParseDuration`) |
| `ASAAS_USER_AGENT` | `asaas-go/<Version>` | `WithUserAgent` | sobrescreve o header `User-Agent` |

Opções passadas explicitamente em `NewClientFromEnv(opts...)` têm precedência
sobre as variáveis de ambiente.

## Options disponíveis

- `WithEnvironment(env)`
- `WithBaseURL(rawURL)`
- `WithAuth(auth)`
- `WithApplicationName(name)` e `WithUserAgent(ua)`
- `WithTimeout(d)` (padrão `30s`, por tentativa, cobrindo leitura do corpo)
- `WithRetry(policy)` (padrão: 3 tentativas em leituras seguras; `NoRetry()` desliga)
- `WithMaxConcurrentGETs(limit)` (opcional; `DefaultMaxConcurrentGETs = 50`)
- `WithHTTPClient(hc)` (clonado sem mutar o ponteiro recebido)
- `WithHeader(name, value)` (rejeita `access_token`, `Authorization`, `Host`, `Content-Length`)
- `WithLogger(logger)` (logs `slog` em nível Debug sem headers, corpo ou query)
- `WithMaxResponseBytes(n)` (padrão 10 MiB)

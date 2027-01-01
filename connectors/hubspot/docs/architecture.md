# Arquitetura

O pacote principal fica na raiz do módulo, com zero dependências externas. O que não faz parte do contrato público permanece não exportado.

## Caminho de uma chamada

Toda chamada de recurso (como `client.Customers.Get`) delega ao método interno `Client.do`:

1. Valida o `context.Context` e monta a URL escapando cada segmento de caminho (`url.PathEscape`), recusando IDs vazios, `.` ou `..`.
2. Serializa o corpo JSON uma única vez (quando presente) e verifica se o método ou o header `Idempotency-Key` permite retry.
3. Em cada tentativa (`doAttempt`), cria um subcontexto com `WithTimeout`, clona a URL, aplica headers padrão e executa `Authenticator.Authenticate`.
4. Envia a requisição pelo `*http.Client` privado (com política de redirect somente para leitura na mesma origem e no máximo 5 saltos; escrita nunca segue redirecionamento).
5. Drena e fecha o corpo com limite (`WithMaxResponseBytes` para 2xx; `64 KiB` para erros) e registra resumo em Debug quando `WithLogger` está ativo.
6. Em erro transitório elegível, calcula backoff exponencial com jitter ou respeita `Retry-After` até `MaxDelay` e o deadline do `ctx` do chamador.
7. Em resposta 2xx, decodifica o JSON (campos desconhecidos aceitos; dados extras após o valor viram erro) e devolve `(valor, *Response, nil)`; em erro HTTP, devolve `*APIError`; em erro de transporte, sanitiza `*url.Error` removendo credenciais e query string.

```mermaid
flowchart LR
    A["Aplicação"] --> B["CustomersService"]
    B --> C["Client.do (loop de retry)"]
    C --> D["buildRequestURL + JSON"]
    D --> E["Authenticator"]
    E --> F["http.Client privado"]
    F --> G["Limite de corpo + log Debug"]
    G --> H{"2xx?"}
    H -- "Sim" --> I["decodeStrictJSON + *Response"]
    H -- "Não" --> J{"Elegível a retry?"}
    J -- "Sim" --> K["backoff / Retry-After"]
    K --> C
    J -- "Não" --> L["*APIError / erro sanitizado"]
```

## Organização dos arquivos

| Arquivo / Pacote | Responsabilidade |
| --- | --- |
| `doc.go` | Documentação do pacote exibida no pkg.go.dev |
| `version.go` | Constante `Version` usada no `User-Agent` e conferida no release |
| `client.go` | `Client`, `NewClient` e inicialização dos serviços (`Customers`) |
| `options.go` | `Option`, valores padrão e validação de URL, headers e limites |
| `environment.go` | `Environment` (`Production`, `Sandbox`), `ParseEnvironment` e `WithEnvironment` |
| `env.go` | `NewClientFromEnv`, leitura de `HUBSPOT_*` e `ErrMissingCredentials` |
| `secret.go` | `Secret`, `NewSecret`, `Reveal` e mascaramento em `fmt`, `slog` e JSON |
| `auth.go` | `Authenticator`, `AuthenticatorFunc`, Bearer, API key, Basic e `TokenAuth` |
| `oauth2.go` | `TokenSource`, `Token`, `ClientCredentials` com cache e renovação única |
| `request.go` | `Client.do`, `doAttempt`, redirects, limite de leitura, JSON e `Response` |
| `ratelimit.go` | `RateLimit` e leitura dos headers `RateLimit-*` |
| `retry.go` | `RetryPolicy`, `DefaultRetryPolicy`, `NoRetry`, backoff com jitter e `Retry-After` |
| `errors.go` | `APIError`, `ErrorItem`, `HasCode`, sentinelas HTTP, sanitização de `*url.Error` e filtro de `Set-Cookie` |
| `pagination.go` | `Page[T]`, `ListOptions` e iterador genérico `iter.Seq2` |
| `customers.go` | `CustomersService` (`Get`, `List`, `All`, `Create`, `Update`, `Delete`) e modelos |
| `webhook.go` | `VerifyWebhook`, `ParseWebhook`, `Event`, opções e `ErrInvalidSignature` |
| `sandbox_test.go` | Testes opcionais contra o sandbox real (`//go:build sandbox`, `make test-sandbox`) |
| `hubspottest/` | Subpacote de teste em memória (`Server`, `SignWebhook`), importado apenas em testes |
| `examples/` | Programas executáveis completos (`basic`, `oauth2`, `webhook`) |

## Concorrência

Um `*Client`, seus serviços (`CustomersService`) e o `TokenSource` criado por `ClientCredentials` são imutáveis ou sincronizados internamente após a criação e seguros para uso concorrente por várias goroutines. O `*http.Client` recebido em `WithHTTPClient` nunca é modificado.

# Usar `api`

O módulo `github.com/promovaweb/go-sdk/runtime/api` fornece um cliente HTTP REST construído apenas com a biblioteca padrão do Go (`go 1.27`, sem dependências externas). Use este pacote como base para integrações HTTP e conectores que precisam de autenticação por token, retentativas seguras, erros tipados e paginação genérica.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/api
```

## Construção do cliente

Crie o cliente com `api.NewClient(baseURL, opts...)`. A URL base precisa ter esquema `http` ou `https` e host preenchido.

Opções disponíveis:

- `WithHTTPClient(hc *http.Client)`: copia o cliente fornecido sem mutar a instância original.
- `WithUserAgent(userAgent string)`: define o cabeçalho `User-Agent`.
- `WithBearerToken(token Secret)`: envia `Authorization: Bearer <token>` e redige o valor em erros.
- `WithHeader(key, value string)`: adiciona cabeçalho padrão em todas as requisições.
- `WithMaxRetries(n int)`: número de retentativas automáticas para `GET` e `HEAD` (padrão `3`).
- `WithRetryBaseDelay(d time.Duration)`: atraso inicial do backoff exponencial (padrão `200ms`).
- `WithTimeout(d time.Duration)`: timeout do cliente HTTP (padrão `30s`).
- `WithMaxResponseBytes(n int64)`: teto de leitura do corpo da resposta (padrão `10 MiB`).

## Segredos com `Secret`

Envolva tokens e chaves em `api.Secret`. Os métodos `String()`, `GoString()`, `MarshalText()` e `MarshalJSON()` retornam `"[REDACTED]"`. Use `Value()` apenas no ponto de envio do cabeçalho ou da credencial.

## Métodos e proteção contra duplicidade

- Métodos disponíveis: `Do`, `Get`, `Post`, `Put`, `Patch` e `Delete`.
- Passe apenas caminhos relativos em `path` (com suporte a query string). URLs absolutas são rejeitadas para evitar envio do token para outro host.
- Retentativas automáticas em `429`, `5xx` e falhas transitórias de rede acontecem apenas em `GET` e `HEAD`, respeitando o cabeçalho `Retry-After` e o cancelamento do `context.Context`.
- Operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) nunca repetem automaticamente e nunca seguem redirecionamentos HTTP (`http.ErrUseLastResponse`).

## Erros tipados e paginação

- Respostas fora da faixa `2xx` retornam `*api.APIError` com `StatusCode`, `Code`, `Message`, `RequestID`, `RetryAfter` e `Body` (já redigido).
- Verifique categorias com `errors.Is`: `ErrUnauthorized` (`401`), `ErrForbidden` (`403`), `ErrNotFound` (`404`), `ErrRateLimited` (`429`) e `ErrServer` (`5xx`).
- Use `api.Page[T]` (`Items`, `NextCursor`, `Total`, `HasMore`) para decodificar listas paginadas por cursor.

## Verificação

Teste integrações de forma 100% offline usando `httptest.NewServer` em loopback e valide o módulo com:

```bash
cd api && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

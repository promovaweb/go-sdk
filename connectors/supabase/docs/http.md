# Transporte HTTP, limites e retries

## Retries e segurança de escrita

- **Apenas leitura repete por padrão**: `GET`, `HEAD` e `OPTIONS` sem efeito
  colateral repetem em `408`, `429`, `502`, `503`, `504` e falhas transitórias
  de rede, com backoff exponencial com jitter completo (`DefaultRetryPolicy`:
  até 3 tentativas, `200ms` a `5s`).
- **Escritas nunca se repetem automaticamente**: `POST`, `PUT`, `PATCH`,
  `DELETE`, todas as chamadas de `QueuesClient`, todas as chamadas de
  `FunctionsClient` e todas as operações perigosas da Management API executam
  uma única tentativa.
- **Redirecionamentos**: leituras seguem no máximo 5 redirecionamentos na mesma
  origem (esquema, host e porta). Escritas e operações com efeito colateral
  **nunca** seguem redirecionamentos (nem `307`/`308` para a mesma origem).

## Rate limit (`x-ratelimit-reset`)

A Management API informa limites via `x-ratelimit-limit`,
`x-ratelimit-remaining` e `x-ratelimit-reset` (em segundos). O SDK lê tanto
`RateLimit-*` quanto `X-RateLimit-*` em `Response.RateLimit` e
`APIError.RateLimit`, respeitando `Retry-After` e `x-ratelimit-reset` no
backoff de leituras (desde que não ultrapassem `RetryPolicy.MaxDelay` nem o
deadline do `context.Context`).

## Uploads e downloads em fluxo

- `ManagementClient.Functions.Deploy` envia `multipart/form-data` em fluxo sem
  bufferizar arquivos em memória, valida `Content-Type` com
  `mime.ParseMediaType`, monta `Content-Disposition` com
  `multipart.FileContentDisposition`, renova o prazo de inatividade a cada byte
  e retorna imediatamente se o `ctx` for cancelado mesmo com o `Reader` travado.
- `FunctionsClient.InvokeStream` devolve `io.ReadCloser` protegido por prazo de
  inatividade renovado a cada byte e limite por chamada via `DownloadOptions.MaxBytes`.

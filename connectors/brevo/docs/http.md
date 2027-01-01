# HTTP, retry e logs

## Política de repetição e idempotência

- **Leituras (`GET`, `HEAD`, `OPTIONS`)**: repetem até `RetryPolicy.MaxAttempts` em falhas transitórias (`408`, `429`, `502`, `503`, `504`, timeout por tentativa ou erro de rede), respeitando `Retry-After` e `RateLimit-Reset` / `X-RateLimit-Reset` com backoff exponencial e jitter.
- **Escritas (`POST`, `PUT`, `PATCH`, `DELETE`)**: **nunca** se repetem sozinhas e **nunca** seguem redirecionamentos.
- **Única exceção prevista no contrato**: `TransactionalEmails.Send` (`POST /smtp/email`) aceita `IdempotencyKey` (enviada no campo `headers.idempotencyKey` do JSON, com validade de 15 a 30 minutos na Brevo). Somente quando `IdempotencyKey` está preenchida e válida, falhas transitórias podem repetir com a mesma chave.

## Listas obrigatórias e operações em lote

- Listas marcadas como obrigatórias no contrato JSON nunca saem como `null`: em criação e consulta, slices vazios são serializados como `[]` sem alterar a struct de quem chamou.
- Em métodos de atualização ou substituição (como permissões, cargos, sub-contas, tiers, workflows, campanhas SMS e lembretes de tarefas), um slice `nil` é recusado antes do envio para evitar apagar configurações por esquecimento; passe uma lista vazia explícita (`[]T{}`) quando quiser limpar o campo.
- Métodos em lote (`UpdateBatch`, `UpsertBatch`, `DeleteBatch`, `UpsertCategoriesBatch`, `CreateOrdersBatch`, `UpsertProductsBatch`, `UpsertWishlistsBatch`, `TrackBatch`) devolvem erro claro antes do envio quando o lote está vazio.

## Cotas (`RateLimit`)

`Response.RateLimit` e `APIError.RateLimit` leem os cabeçalhos padrão `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` e também `X-RateLimit-*`.

## Upload multipart e download em fluxo

- Uploads (`Companies.Import`, `Deals.Import`, `Files.Upload`) recebem `UploadFile`, validam `ContentType` com `mime.ParseMediaType`, rejeitam caracteres de controle em `Filename` e `ContentType`, usam `multipart.FileContentDisposition` e renovam o prazo de inatividade (`WithTimeout`) a cada chunk transferido. Se `ctx` for cancelado, a chamada retorna imediatamente mesmo com `Body` bloqueado (se `Body` implementar `io.Closer`, quem chama continua responsável por fechá-lo e não deve reutilizá-lo após cancelamento).
- Downloads (`InboundParsing.DownloadAttachment`) fazem streaming direto para `io.Writer`, renovam o prazo de inatividade a cada chunk e aplicam limite por chamada em `DownloadOptions.MaxBytes`.

## Logs

Com `WithLogger(logger)`, o cliente registra apenas eventos `slog.LevelDebug` com `method`, `path`, `status`, `duration`, `attempt` e `request_id`. Cabeçalhos, query strings, corpos e credenciais nunca são gravados no log.

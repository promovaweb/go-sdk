# Transporte HTTP, retries e arquivos em fluxo

## Política de retries

- **Leituras (`GET`, `HEAD`, `OPTIONS`)**: repetem automaticamente em `408`, `429`, `502`, `503`, `504` e erros transitórios de rede, respeitando `Retry-After`, `RateLimit-Reset` e `error_extra.retry_after` no JSON da Todoist API v1.
- **Sync (`POST /api/v1/sync`)**: repete em falhas transitórias porque cada comando recebe um `uuid` estável gerado uma única vez e reutilizado entre tentativas (janela de idempotência de 14 dias do Todoist).
- **Escritas REST (`POST`, `PUT`, `PATCH`, `DELETE`)**: nunca se repetem automaticamente e nunca seguem redirecionamentos HTTP. Na Todoist API v1, atualizações usam `POST` e também não se repetem.

## Redirecionamentos

Leituras seguem no máximo 5 redirecionamentos na mesma origem (mesmo esquema, host e porta efetiva) e recusam rebaixamento silencioso de método com corpo para `GET`. Escritas nunca seguem redirecionamentos.

## Upload e download em fluxo

- **Validação de anexos**: `FileUpload.ContentType` é validado com `mime.ParseMediaType` (recusando quebras de linha e caracteres de controle), `FileUpload.FileName` recusa caracteres de controle e o cabeçalho `Content-Disposition` é montado com `multipart.FileContentDisposition`.
- **Cancelamento sem travamento**: se o `context.Context` for cancelado enquanto `FileUpload.Reader.Read` estiver bloqueado, o envio fecha o pipe e retorna imediatamente. O chamador continua responsável por fechar `Reader` (se implementar `io.Closer`) e não deve reutilizá-lo após cancelamento.
- **Prazo de inatividade**: uploads (`Uploads.Upload`, `Uploads.UploadRaw`, importações CSV, logo de workspace) e downloads (`Backups.Download`, `Templates.ExportFile`) usam `WithIdleTimeout` renovado a cada byte lido ou escrito, em vez de um timeout fixo que cortaria arquivos grandes.
- **Limite por chamada no download**: passe `DownloadOptions{MaxBytes: ...}` para limitar o total aceito (retornando `ErrResponseTooLarge` ao exceder).

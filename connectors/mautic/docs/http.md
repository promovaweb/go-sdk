# Transporte HTTP

## Retries seguros

- Apenas leituras idempotentes (`GET`, `HEAD`, `OPTIONS`) sem efeito colateral
  usam `RetryPolicy` (padrão: até 3 tentativas com backoff exponencial com
  jitter, respeitando `Retry-After` e `RateLimit-Reset`).
- Escritas (`POST`, `PUT`, `PATCH`, `DELETE`) **nunca** se repetem
  automaticamente.
- `SMSesService.SendToContact` (`GET /api/smses/{id}/contact/{contactId}/send`)
  envia SMS apesar do método `GET`, por isso **nunca** se repete sozinho e
  **nunca** segue redirecionamentos.

## Redirecionamentos

- Escritas e `SMSesService.SendToContact` recusam qualquer redirecionamento.
- Leituras comuns aceitam até 5 redirecionamentos estritamente na mesma origem
  (esquema, host e porta efetiva), garantindo que credenciais nunca sejam
  enviadas a outro endereço.

## Upload multipart e download em stream

- Uploads (`Files.Upload`, `Themes.Upload`, `Campaigns.Import`) validam
  `ContentType` com `mime.ParseMediaType`, rejeitam bytes de controle em
  nomes e campos, montam `Content-Disposition` com
  `multipart.FileContentDisposition`, retornam imediatamente ao cancelar o
  contexto mesmo com `io.Reader` travado e usam prazo de inatividade
  (`UploadInput.IdleTimeout`). Se `Body` implementar `io.Closer`, quem chama
  continua responsável por fechá-lo e não deve reutilizá-lo após cancelamento.
- Downloads (`Campaigns.Export`, `Themes.Download`) usam prazo de inatividade
  renovado a cada byte (`DownloadOptions.IdleTimeout`) e limite de bytes por
  chamada (`DownloadOptions.MaxBytes`).

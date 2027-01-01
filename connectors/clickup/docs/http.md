# Transporte HTTP, retries e anexos

## Retries apenas em `GET` e `HEAD`

A API do ClickUp não possui header de idempotência (`Idempotency-Key`). Por
segurança, o SDK **só repete automaticamente requisições `GET` e `HEAD`** em
falhas transitórias (`408`, `429`, `502`, `503`, `504`, timeout de tentativa ou
erro de rede).

Operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) — incluindo exclusões,
mensagens de chat, comentários, convites de usuários/guests e alterações de
ACLs — **nunca se repetem automaticamente** e trazem aviso explícito nos
comentários GoDoc.

## Rate limits (`X-RateLimit-*`)

O ClickUp aplica limites por token (100 req/min no Free/Unlimited/Business,
1.000 no Business Plus e 10.000 no Enterprise) e devolve:

- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `X-RateLimit-Reset` (**timestamp Unix em segundos**, não intervalo relativo)

O SDK converte `X-RateLimit-Reset` em `RateLimit.ResetAt` (`time.Time` UTC) e
calcula `RateLimit.Reset` (`time.Duration`) relativo ao horário da resposta,
respeitando `RetryPolicy.MaxDelay` e o deadline do `context.Context`.

## Redirecionamentos e corpos travados

- Requisições de escrita nunca seguem redirecionamentos.
- Requisições de leitura seguem até 5 redirecionamentos estritamente na mesma
  origem (esquema, host e porta efetiva) e recusam downgrade de método com
  corpo para `GET`.
- Leituras de corpos de erro e drenagem de conexões têm prazo próprio
  (`errorReadTimeout`), evitando travamento quando o servidor para de enviar
  bytes após os headers.

## Anexos em fluxo (até 1 GiB)

`Attachments.CreateTaskAttachment` (v2) e `Attachments.Create` (v3) enviam
arquivos em fluxo `multipart/form-data` sem carregar o arquivo inteiro em
memória:

- **Prazo de inatividade**: em vez do `WithTimeout` total, usa
  `WithUploadIdleTimeout` (padrão `60s`), renovado a cada bloco lido e enviado,
  combinado com o `context.Context` de quem chama.
- **Proteção contra injeção de cabeçalho**: `ContentType` é validado com
  `mime.ParseMediaType` e caracteres de controle em `Filename` ou `ContentType`
  são recusados; `Content-Disposition` usa `multipart.FileContentDisposition`.
- **Cancelamento seguro**: cancelar `ctx` devolve o controle imediatamente
  mesmo se o `io.Reader` estiver travado. Se o `io.Reader` implementar
  `io.Closer`, quem chama continua responsável por fechá-lo e **não deve
  reutilizar o leitor após o cancelamento**.

# HTTP, retry e logs

## Prazo e cancelamento

Todo método aceita `context.Context` como primeiro argumento. Além do contexto do chamador, o cliente aplica um prazo por tentativa (`WithTimeout`, padrão de 30s) cobrindo envio e leitura completa do corpo.

## Retries e segurança em escritas

- Apenas leituras (`GET`, `HEAD`, `OPTIONS`) repetem automaticamente em falhas transitórias (`408`, `429`, `502`, `503`, `504`, timeout de tentativa ou erro de rede), com backoff exponencial, jitter e respeito a `Retry-After` e `RateLimit-Reset`.
- A API da Eduzz não oferece header de idempotência. Por isso, **nenhuma escrita (`POST`, `PUT`, `PATCH`, `DELETE`) se repete automaticamente** — especialmente cobranças adicionais, cancelamento em lote, reativação, mudança de data de cobrança, e-mail de troca de cartão, exclusões, convites e matrículas.
- **Cancelamento em lote assíncrono (`BulkCancelSubscriptions`)**: a Eduzz responde HTTP `202` apenas com `message` quando enfileira o lote; `BulkCancelResult.Results` permanece vazio quando o servidor não devolve detalhes por item. Confirme o cancelamento consultando cada assinatura com `GetSubscription`.
- Escritas nunca seguem redirecionamentos HTTP.

## Limites e logs

- O corpo de qualquer resposta é limitado por `WithMaxResponseBytes` (padrão 10 MiB), devolvendo `ErrResponseTooLarge` (ou `ErrWriteResponseUnreadable` em escritas 2xx).
- Com `WithLogger`, o cliente emite resumos em nível `Debug` contendo método, caminho, status, duração e `request_id`, sem cabeçalhos, corpos, tokens nem query strings.

# Transporte HTTP, retries e limites

## Escritas nunca se repetem nem seguem redirecionamento

A API da Hotmart não oferece cabeçalho de idempotência (`Idempotency-Key`), e operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) podem mover dinheiro, apagar cupons/credenciais ou enviar e-mails a compradores e assinantes. Por isso:

- Somente `GET`, `HEAD` e `OPTIONS` seguem `RetryPolicy`.
- `POST`, `PUT`, `PATCH` e `DELETE` **nunca** fazem retry automático e **nunca** seguem redirecionamentos HTTP (nem mesmo `307`).

## Listas obrigatórias e operações em lote

- Listas obrigatórias no contrato JSON nunca saem como `null`: quando vazias em criação ou serialização direta, saem como `[]` sem alterar a struct de quem chamou.
- Em métodos de atualização (`PhysicalProducts.UpdateVariants` e `PhysicalProducts.UpdateWebhook`), um slice `nil` é recusado com erro claro antes do envio para evitar apagar variações ou eventos por esquecimento; passe uma lista vazia explícita (`[]PhysicalProductVariant{}` ou `[]string{}`) quando a intenção for limpar o campo.
- Operações em lote (`Subscriptions.CancelBatch`, `Subscriptions.ReactivateBatch` e `PhysicalProducts.CreateBatch`) recusam lotes vazios antes de enviar qualquer requisição HTTP.

## HTTP `502 Bad Gateway` em consultas pesadas

A Hotmart aplica timeout de 30 segundos em consultas ao banco e devolve `502 Bad Gateway` (`internal_server_error`) quando o período consultado é muito amplo. Chamadas `GET` seguem a política de retry configurada; se o `502` persistir, reduza a janela de `StartDate`/`EndDate` e aplique filtros como `ProductID` ou `TransactionStatus`.

## Rate limit

O limite padrão da Hotmart é de 500 requisições por minuto. O SDK lê `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` e os cabeçalhos alternativos `X-RateLimit-Limit-Minute` e `X-RateLimit-Remaining-Minute` em `resp.RateLimit` e `apiErr.RateLimit`, respeitando `Retry-After` e `RateLimit-Reset` em retries de `GET`.

## Timeouts e limite de tamanho

- `WithTimeout` limita cada tentativa (incluindo leitura do corpo de resposta e de erro; corpos de erro parados não travam a chamada nem fazem drenagem sem limite).
- `WithMaxResponseBytes` limita o corpo aceito (padrão 10 MiB), devolvendo `ErrResponseTooLarge` (ou `*WriteResponseError` envolvendo `ErrResponseTooLarge` em escritas 2xx).

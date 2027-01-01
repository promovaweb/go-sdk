# Transporte HTTP, idempotência e retries

## Política de retries

- **Leituras (`GET`, `HEAD`, `OPTIONS`)**: repetem automaticamente em falhas transitórias (`408`, `429`, `502`, `503`, `504`, `io.ErrUnexpectedEOF`, erros de rede e timeouts por tentativa), respeitando `Retry-After` e `RateLimit-Reset` até o teto de `RetryPolicy.MaxDelay`.
- **Escritas (`POST`, `PUT`, `PATCH`, `DELETE`)**: **nunca** se repetem sozinhas. Apenas as **51 operações `POST`** que declaram `Idempotency-Key` no contrato OpenAPI podem repetir quando quem chama informa explicitamente `n8n.WithIdempotencyKey(key)`, reutilizando exatamente a mesma chave em todas as tentativas. `PUT`, `PATCH` e `DELETE` nunca repetem automaticamente.
- **Webhooks (`Client.Webhooks`)**: **nunca** se repetem automaticamente (nem mesmo em `GET`), e não seguem redirecionamentos.

## `WithIdempotencyKey`

O n8n aceita o header `Idempotency-Key` com 1 a 128 caracteres ASCII visíveis (`0x21` a `0x7E`, expressão `^[\x21-\x7E]+$`), exclusivamente nas 51 operações `POST` declaradas no contrato OpenAPI. Em qualquer outra operação (`GET`, `PUT`, `PATCH`, `DELETE` ou `POST` sem suporte no contrato), `WithIdempotencyKey` devolve `n8n.ErrIdempotencyKeyUnsupported` localmente antes de enviar qualquer requisição:

```go
wf, _, err := client.Workflows.Create(ctx, n8n.Workflow{Name: "Faturamento"},
	n8n.WithIdempotencyKey("wf-faturamento-2027-01-01"),
)
```

## Redirecionamentos e limites

- **Escritas e operações com efeito colateral nunca seguem redirecionamentos** (`302`, `307`, `308`, etc.), nem mesmo com `WithIdempotencyKey`.
- Leituras (`GET`, `HEAD`, `OPTIONS` sem efeito colateral) aceitam no máximo 5 saltos **na mesma origem** (esquema, host e porta efetiva).
- O tamanho das respostas JSON é limitado por `WithMaxResponseBytes` (padrão 10 MiB).
- Em transferências em fluxo (`Packages.Export`, `Packages.Import`, `Packages.ImportSelection` e `Webhooks.Call*`), o prazo é **por inatividade** (`IdleTimeout`, renovado a cada leitura) em vez de um prazo total fixo que cortaria arquivos grandes no meio.

# HTTP, retry, redirecionamentos e uploads

## Retries apenas em leitura

A Composio Platform API v3.1 não declara `Idempotency-Key`. Por isso:

- Apenas requisições de leitura (`GET`, `HEAD`, `OPTIONS`) sem efeito colateral são repetidas automaticamente em falhas transitórias (`408`, `429`, `502`, `503`, `504`, erros transitórios de rede e `io.ErrUnexpectedEOF`), com backoff exponencial, jitter e respeito a `Retry-After` e `RateLimit-Reset`.
- Operações de escrita, exclusão e execução de ferramentas (`POST`, `PUT`, `PATCH`, `DELETE`) **nunca se repetem sozinhas**.

## Redirecionamentos

- Requisições de leitura seguem no máximo 5 redirecionamentos na mesma origem.
- Requisições de escrita e uploads pré-assinados recusam qualquer redirecionamento.

## Upload em fluxo (`Files.PutPresigned`)

`Files.PutPresigned(ctx, presignedURL, body, opts)` envia arquivos por `HTTP PUT` diretamente para URLs pré-assinadas (como o S3 da Composio ou URLs de upload de provedores externos):

- Nunca envia chaves da Composio nem headers padrão do cliente.
- Nunca expõe a URL pré-assinada em erros ou logs.
- Valida `ContentType` com `mime.ParseMediaType` e bloqueia caracteres de controle.
- Usa prazo de inatividade (`WithIdleTimeout` ou `PutPresignedOptions.IdleTimeout`) renovado a cada bloco lido.
- Ao cancelar `ctx`, devolve o controle imediatamente mesmo que `body.Read` permaneça bloqueado; quem chama não deve reutilizar o leitor após o cancelamento e segue responsável por fechá-lo caso implemente `io.Closer`.

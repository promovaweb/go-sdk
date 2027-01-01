# Transporte HTTP, retries e limites

## Retries apenas em leitura

A API da Orkesio não oferece header `Idempotency-Key`, e rotas de escrita podem
enviar mensagens a pessoas reais, disparar campanhas, publicar Status, fazer
ligações ou apagar dados. Por isso:

- **Apenas `GET`, `HEAD` e `OPTIONS`** podem ser repetidos automaticamente em
  erros transitórios (`408`, `429`, `502`, `503`, `504` e falhas de rede),
  respeitando `Retry-After` e `RateLimit-Reset`.
- **`POST`, `PUT`, `PATCH` e `DELETE`** nunca se repetem sozinhos.

## Redirecionamentos

- Métodos de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) **nunca** seguem
  redirecionamentos.
- Métodos seguros seguem no máximo 5 redirecionamentos estritamente na mesma
  origem (esquema, host e porta).

## Limites de tamanho e download de mídia

- Toda resposta da API é limitada a `maxResponseBytes` (padrão 10 MiB,
  configurável em `WithMaxResponseBytes`), retornando `ErrResponseTooLarge` se
  ultrapassado.
- Para baixar mídia recebida, chame `client.Messages.DownloadMedia` (que
  retorna uma URL temporária válida por 48 horas) e depois
  `client.DownloadMediaTo(ctx, media.URL, dst, maxBytes)` (streaming direto
  para `io.Writer`, ideal para arquivos de até 500 MB) ou
  `client.DownloadMediaURL(ctx, media.URL, maxBytes)` (em memória). Ambos
  seguem redirecionamentos apenas para HTTPS (ou loopback em testes), nunca
  enviam headers de autenticação, aplicam `WithTimeout` como prazo dos
  cabeçalhos e de inatividade (renovado a cada byte recebido, sem cortar
  downloads longos ativos) e aplicam o limite de tamanho.

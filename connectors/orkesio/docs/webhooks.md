# Webhooks e SSE (`GET /events`)

## Standard Webhooks

Todas as entregas de webhook da Orkesio seguem o padrão Standard Webhooks:

- Headers: `Webhook-Id`, `Webhook-Timestamp` (segundos Unix) e `Webhook-Signature` (`v1,<base64>`, podendo conter múltiplas assinaturas separadas por espaço).
- Segredo: `whsec_<base64 de 24 bytes>`. A chave HMAC são os bytes decodificados de base64 após remover `whsec_`.
- Payload assinado: `<Webhook-Id>.<Webhook-Timestamp>.<corpo_cru>` com HMAC-SHA256 e comparação em tempo constante (`hmac.Equal`).
- Janela padrão: ±5 minutos (`DefaultWebhookTolerance`), ajustável com `WithWebhookTolerance`.

Use `VerifyWebhook` e `ParseWebhook`:

```go
ev, err := orkesio.ParseWebhook(rawBody, req.Header, orkesio.NewSecret(secret))
```

O SDK tipa os **26 eventos** da Orkesio (`EventMessageReceived` até
`EventInboxGroup`) com structs dedicadas e `ev.DecodeData(&dst)`. Eventos
futuros desconhecidos são preservados sem erro em `ev.Data` (`json.RawMessage`).

## Eventos ao vivo via SSE (`GET /events`)

`client.Events.Stream(ctx, opts)` consome `GET /events` enviando `token` e
`inboxid` exclusivamente em headers (nunca na URL):

- Exige `Content-Type: text/event-stream` (aceitando parâmetros como `charset=utf-8`); qualquer outra resposta `2xx` (como HTML) falha definitivamente com `ErrUnexpectedContentType`.
- Aplica prazo de conexão (`WithTimeout`) e prazo de inatividade (`IdleTimeout`, padrão `DefaultSSEIdleTimeout = 90s`, equivalente a três intervalos de `: ping` de 30 s da Orkesio); qualquer byte recebido (inclusive comentários `:`) renova o prazo.
- Ignora comentários SSE iniciados por `:` (`: connected`, `: ping`) e descarta eventos parciais cortados antes da linha em branco no EOF (conforme a especificação SSE).
- Eventos completos com JSON inválido produzem `*EventDecodeError` (compatível com `ErrInvalidEvent`, sem despejar o conteúdo bruto na mensagem) e a leitura continua enquanto o chamador seguir no `range`.
- Limita o tamanho total de cada evento (`MaxEventBytes`, padrão 4 MiB, retornando `ErrEventTooLarge`) e respeita o campo `retry:` dentro dos limites configurados.
- Deduplica eventos repetidos pelo `id` em buffer circular O(1) (`DedupWindow`).
- Cancelar `ctx` ou interromper o `range` com `break` cancela a requisição e fecha o corpo imediatamente sem drenar o stream aberto nem deixar goroutine presa; respostas de erro com corpo travado respeitam `WithTimeout`, e respostas `2xx` não SSE (como HTML) são encerradas imediatamente com `ErrUnexpectedContentType`. Quando `Reconnect: false` e o servidor encerra a conexão, o `range` entrega `ErrStreamClosed` (ou `ErrStreamIdleTimeout` por silêncio).
- Quando `Reconnect: true`, reconecta com backoff (zerando a contagem apenas após receber evento ou conexão saudável; se `Retry-After` exceder `MaxReconnectDelay`, devolve o erro) e marca `StreamEvent.Reconnected = true` no primeiro evento seguinte.

Como a Orkesio **não reenvia eventos perdidos** durante uma desconexão SSE,
sempre que `item.Reconnected` for `true` consulte `client.Messages.List` com
`After` para ressincronizar mensagens perdidas.

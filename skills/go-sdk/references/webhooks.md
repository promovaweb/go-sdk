# Usar `webhooks`

O módulo `github.com/promovaweb/go-sdk/runtime/webhooks` fornece recebimento seguro (inbound) e envio confiável (outbound) de webhooks usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

## Assinatura HMAC-SHA256

- Formato da assinatura: `v1=<hex>` sobre `<id>.<unix_timestamp>.<payload>`.
- `Sign(secret, id, ts, payload)` gera a assinatura.
- `Verify(secret, id, ts, payload, sig, tolerance)` valida em tempo constante (`hmac.Equal`) com janela contra replay (`ErrTimestampExpired`, `ErrInvalidSignature`).
- `VerifyAny(secrets, id, ts, payload, sig, tolerance)` suporta rotação de segredos.

## Inbound (`NewHandler`)

- `NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler`.
- Exige `POST` (`405`), headers `X-Webhook-Id`, `X-Webhook-Timestamp` e `X-Webhook-Signature` (`400`), respeita `MaxBodyBytes` com padrão 1 MiB (`413`) e valida assinatura/timestamp (`401`).
- Aceita `Deduper` opcional (`NewMemoryDeduper()` thread-safe incluído) para responder `200 OK` idempotente em entregas duplicadas.

## Outbound (`Dispatcher`)

- `NewDispatcher(opts ...DispatcherOption)` aceita `WithHTTPClient`, `WithMaxAttempts`, `WithInitialBackoff`, `WithMaxBackoff`, `WithTimeout` e `WithUserAgent`.
- `Send(ctx, target, event)` assina os headers automaticamente e executa retry com backoff exponencial em `5xx`, `429` e erros de rede.
- Falhas `4xx` definitivas (como `400`) não sofrem retry e retornam `ErrDeliveryFailed`.

## Verificação

Teste inbound, outbound, rotação de segredos, deduplicação e retries 100% offline com `httptest`:

```bash
cd webhooks && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

# `webhooks`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/webhooks`, Go 1.27, biblioteca padrão pura) para recebimento seguro (inbound), assinatura/verificação HMAC-SHA256 com proteção contra replay e envio confiável (outbound) com retry exponencial.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

## Quando usar e integrações

Use `runtime/webhooks` para proteger rotas `POST /webhooks/*` contra falsificação, replay, duplicidade e payloads grandes, ou para disparar eventos assinados para clientes.

- **`runtime/router`**: registre `webhooks.NewHandler(...)` em rota dedicada com limite de tamanho explícito.
- **`runtime/events`**: ao processar um webhook inbound válido, publique o evento no barramento do tenant.
- **`infra/workflow`**: dispare workflows Saga assíncronos a partir de eventos recebidos.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	// Receptor HTTP (inbound) com rotação de segredos e deduplicação
	handler := webhooks.NewHandler(webhooks.ReceiverConfig{
		Secret:       "whsec_atual",
		Secrets:      []string{"whsec_anterior"},
		Tolerance:    5 * time.Minute,
		MaxBodyBytes: webhooks.DefaultMaxBodyBytes, // 1 MiB
		Deduper:      webhooks.NewMemoryDeduper(),
	}, func(_ context.Context, ev webhooks.Event) error {
		fmt.Printf("inbound id=%s type=%s bytes=%d\n", ev.ID, ev.Type, len(ev.Payload))
		return nil
	})

	// Emissor HTTP (outbound) com retry exponencial
	dispatcher := webhooks.NewDispatcher(
		webhooks.WithMaxAttempts(3),
		webhooks.WithInitialBackoff(200*time.Millisecond),
		webhooks.WithMaxBackoff(5*time.Second),
		webhooks.WithTimeout(10*time.Second),
	)

	_, err := dispatcher.Send(context.Background(), webhooks.Target{
		URL:    "https://cliente.example.com/webhooks",
		Secret: "whsec_atual",
	}, webhooks.Event{
		ID:      "evt_1001",
		Type:    "order.paid",
		Payload: []byte(`{"order_id":"1001"}`),
	})
	if err != nil {
		log.Printf("falha no envio: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/webhooks", handler)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

## API principal

### Assinatura HMAC-SHA256

Formato: `v1=<hex>` sobre `<id>.<unix_timestamp>.<payload>`.

- `Sign(secret, id string, ts time.Time, payload []byte) string`
- `Verify(secret, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error` — comparação em tempo constante (`hmac.Equal`).
- `VerifyAny(secrets []string, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error` — suporta rotação de segredos sem downtime.

### Constantes e erros sentinela

- `DefaultMaxBodyBytes = 1 << 20` (1 MiB), `DefaultTolerance` (`5m`), `DefaultDedupeTTL` (`24h`).
- Headers padrão: `HeaderID` (`X-Webhook-Id`), `HeaderTimestamp` (`X-Webhook-Timestamp`), `HeaderSignature` (`X-Webhook-Signature`), `HeaderEventType`.
- Erros: `ErrMissingHeaders`, `ErrBodyTooLarge`, `ErrTimestampExpired`, `ErrInvalidSignature`, `ErrDeliveryFailed`.

### Inbound (`NewHandler`) e Deduplicação

- `NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler`:
  1. Exige `POST` (`405 Method Not Allowed`).
  2. Valida headers obrigatórios e timestamp Unix (`400 Bad Request`).
  3. Limita o corpo via `MaxBodyBytes` (`413 Request Entity Too Large`).
  4. Verifica assinatura/timestamp com `VerifyAny` (`401 Unauthorized`).
  5. Deduplica via `Deduper` respondendo `200 OK` idempotente sem reexecutar `fn`.
- `ReceiverConfig`: `{Secret, Secrets, Tolerance, MaxBodyBytes, Deduper, DedupeTTL, IDHeader, TimestampHeader, SignatureHeader, TypeHeader}`.
- `Event`: `{ID, Type, Timestamp, Payload, Headers}`.
- `Deduper` / `NewMemoryDeduper()` (`Seen`, `Cleanup`, `Len`).

### Outbound (`Dispatcher`) e opções `With*`

- `NewDispatcher(opts ...DispatcherOption) *Dispatcher`:
  - `WithHTTPClient(client *http.Client)`
  - `WithMaxAttempts(n int)`
  - `WithInitialBackoff(delay time.Duration)`
  - `WithMaxBackoff(delay time.Duration)`
  - `WithTimeout(timeout time.Duration)`
  - `WithUserAgent(ua string)`
- `(d *Dispatcher) Send(ctx context.Context, target Target, event Event) (DeliveryResult, error)` — faz retry com backoff exponencial em `5xx`, `429` e erros de rede; falhas `4xx` definitivas não sofrem retry.

## Persistência e verificação

Sem migrations SQL próprias (`NewMemoryDeduper()` incluso; implemente `Deduper` para persistir em banco).

```bash
cd runtime/webhooks && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/webhooks/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/webhooks.md

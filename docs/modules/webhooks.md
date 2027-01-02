# `runtime/webhooks` — Recepção, Assinatura HMAC-SHA256 e Dispatch Outbound

## Visão Geral e Casos de Uso

O pacote `runtime/webhooks` implementa assinatura e verificação HMAC-SHA256 em tempo constante, proteção contra replay por janela de timestamp, rotação de segredos sem downtime (`Secrets []string`), deduplicação plugável (`Deduper`), handler HTTP `NewHandler` e `Dispatcher` outbound. É **stdlib pura**.

- **Termfy Go**: recebe eventos assinados de provedores externos ou dispara notificações autenticadas em CLIs e automações.
- **Full-Stack Go**: protege rotas `POST /webhooks/*` contra payload gigante (`MaxBodyBytes`), replay e duplicatas com `200 OK` idempotente.
- **Laravel Go**: padroniza o envelope `Event` e cabeçalhos assinados entre microserviços.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

A ordem de validação em `NewHandler` é estrita:

1. **Método HTTP**: aceita apenas `POST` (`405 Method Not Allowed` para outros).
2. **Cabeçalhos obrigatórios**: verifica `HeaderID`, `HeaderTimestamp` e `HeaderSignature` (ou overrides em `ReceiverConfig`), exigindo timestamp Unix inteiro (`400 Bad Request`).
3. **Limite de corpo**: aplica `http.MaxBytesReader` com `DefaultMaxBodyBytes` (`1 MiB`), retornando `413 Request Entity Too Large` se excedido.
4. **Verificação HMAC-SHA256 + janela de replay**: `VerifyAny` testa `Secret` e `Secrets` em tempo constante dentro de `Tolerance` (padrão `5m`; valor negativo desabilita replay check). Falha retorna `401 Unauthorized`.
5. **Deduplicação idempotente**: se `Deduper` estiver configurado e retornar `seen == true`, responde `200 OK` sem reexecutar `fn`.
6. **Execução do handler**: monta `Event{ID, Type, Timestamp, Payload, Headers}` e invoca `fn(r.Context(), ev)`.

## Exemplos Completos de Código em Go

### Exemplo 1: Receptor HTTP com rotação de segredos e deduplicação

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	handler := webhooks.NewHandler(webhooks.ReceiverConfig{
		Secret:       "whsec_atual",
		Secrets:      []string{"whsec_anterior"},
		Tolerance:    5 * time.Minute,
		MaxBodyBytes: 1 << 20,
		Deduper:      webhooks.NewMemoryDeduper(),
	}, func(_ context.Context, ev webhooks.Event) error {
		fmt.Printf("evento recebido id=%s type=%s bytes=%d\n", ev.ID, ev.Type, len(ev.Payload))
		return nil
	})

	http.Handle("/webhooks", handler)
	_ = http.ListenAndServe(":8080", nil)
}
```

### Exemplo 2: Assinar e verificar payload em memória

```go
package main

import (
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	secret := "whsec_demo"
	id := "evt_123"
	ts := time.Now().UTC()
	body := []byte(`{"status":"paid"}`)

	sig := webhooks.Sign(secret, id, ts, body)
	err := webhooks.VerifyAny([]string{secret}, id, ts, body, sig, 5*time.Minute)
	fmt.Println("assinatura válida:", err == nil)
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `DefaultMaxBodyBytes = 1 << 20` (1 MiB).
- `DefaultTolerance` (5 minutos), `DefaultDedupeTTL` (24 horas).
- `HeaderID`, `HeaderTimestamp`, `HeaderSignature`, `HeaderEventType`.
- `ErrMissingHeaders`, `ErrBodyTooLarge`.

### Tipos e funções principais

- `ReceiverConfig`: `{Secret, Secrets, Tolerance, MaxBodyBytes, Deduper, DedupeTTL, IDHeader, TimestampHeader, SignatureHeader, TypeHeader}`.
- `NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler`.
- `Event`: `{ID, Type, Timestamp, Payload, Headers}`.
- `Deduper` / `NewMemoryDeduper()`.
- `Sign`, `Verify`, `VerifyAny`.
- `Dispatcher` (outbound).

## Testes Offline

```bash
cd runtime/webhooks && go test -race ./...
```

- Use `httptest.NewRecorder()` e `httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewReader(body))` assinando os headers com `webhooks.Sign`.
- Teste payload acima de `MaxBodyBytes` (`413`), timestamp expirado (`401`), segredo rotacionado (`200`) e ID duplicado (`200` sem chamar `fn` duas vezes).

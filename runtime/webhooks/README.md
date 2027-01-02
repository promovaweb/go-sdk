# `webhooks` — Recebimento Seguro (Inbound) e Envio Confiável (Outbound)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/webhooks.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/webhooks)

O módulo `webhooks` fornece primitivos de produção para receber e enviar webhooks em Go, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele resolve de ponta a ponta os requisitos críticos de segurança e confiabilidade de webhooks: assinatura e verificação HMAC-SHA256 em tempo constante (`hmac.Equal`), proteção contra replay por janela de timestamp, rotação de segredos sem indisponibilidade, limite de tamanho de corpo, deduplicação idempotente e envio outbound com backoff exponencial.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/webhooks`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplo Inbound (`NewHandler`)

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	deduper := webhooks.NewMemoryDeduper()

	handler := webhooks.NewHandler(webhooks.ReceiverConfig{
		Secret:       "whsec_atual",
		Secrets:      []string{"whsec_anterior"}, // rotação sem downtime
		Tolerance:    5 * time.Minute,
		MaxBodyBytes: 1 << 20, // 1 MiB
		Deduper:      deduper,
		DedupeTTL:    24 * time.Hour,
	}, func(ctx context.Context, ev webhooks.Event) error {
		log.Printf("evento=%s tipo=%s bytes=%d", ev.ID, ev.Type, len(ev.Payload))
		return nil
	})

	http.Handle("/webhooks/payments", handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

---

## Exemplo Outbound (`Dispatcher`)

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	dispatcher := webhooks.NewDispatcher(
		webhooks.WithMaxAttempts(4),
		webhooks.WithInitialBackoff(200*time.Millisecond),
		webhooks.WithMaxBackoff(5*time.Second),
		webhooks.WithTimeout(10*time.Second),
	)

	res, err := dispatcher.Send(context.Background(), webhooks.Target{
		URL:    "https://cliente.exemplo.com/webhooks",
		Secret: "whsec_compartilhado",
	}, webhooks.Event{
		ID:      "evt_01J9X7",
		Type:    "invoice.paid",
		Payload: json.RawMessage(`{"invoice_id":"inv_42","amount":19900}`),
	})
	if err != nil {
		log.Fatalf("falha após %d tentativas (status %d): %v", res.Attempts, res.StatusCode, err)
	}

	log.Printf("entregue em %v (status %d, tentativas %d)", res.Duration, res.StatusCode, res.Attempts)
}
```

---

## Referência da API

### Constantes de Headers e Padrões

- **`HeaderID`**: `"X-Webhook-Id"` (identificador único do evento).
- **`HeaderTimestamp`**: `"X-Webhook-Timestamp"` (timestamp Unix em segundos).
- **`HeaderSignature`**: `"X-Webhook-Signature"` (assinatura no formato `v1=<hex>`).
- **`HeaderEventType`**: `"X-Webhook-Type"` (tipo opcional do evento).
- **`DefaultTolerance`**: `5 * time.Minute` (janela padrão de proteção contra replay).
- **`DefaultMaxBodyBytes`**: `1 << 20` (1 MiB, limite padrão do corpo inbound).
- **`DefaultDedupeTTL`**: `24 * time.Hour` (TTL padrão para deduplicação).

### Assinatura e Verificação

- **`Sign(secret, id string, ts time.Time, payload []byte) string`**: calcula a assinatura HMAC-SHA256 versionada (`v1=<hex>`) sobre `<id>.<unix_timestamp>.<payload>`.
- **`Verify(secret, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error`**: valida janela de replay e compara a assinatura em tempo constante (`hmac.Equal`).
- **`VerifyAny(secrets []string, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error`**: valida a assinatura contra múltiplos segredos ativos para suportar rotação.

### Tipos e Deduplicação

- **`Event`**: representa o evento de webhook com `ID`, `Type`, `Timestamp`, `Payload json.RawMessage` e `Headers http.Header`.
- **`Deduper`**: interface `Seen(ctx context.Context, id string, ttl time.Duration) (bool, error)` para garantir processamento idempotente.
- **`MemoryDeduper`**: implementação thread-safe em memória (`NewMemoryDeduper()`) com limpeza de entradas expiradas (`Cleanup()`, `Len()`).

### Receiver Inbound

- **`ReceiverConfig`**: configura `Secret`, `Secrets`, `Tolerance`, `MaxBodyBytes`, `Deduper`, `DedupeTTL` e overrides opcionais dos nomes de headers.
- **`NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler`**: retorna um `http.Handler` que exige `POST`, valida headers, aplica `MaxBodyBytes` (`413`), verifica assinatura/timestamp (`401`), aplica deduplicação (`200` idempotente em duplicatas) e invoca `fn` (`500` em caso de erro).

### Dispatcher Outbound

- **`Target`**: define `URL`, `Secret` e `Headers` extras opcionais.
- **`DeliveryResult`**: reporta `StatusCode`, `Attempts`, `Duration` e `ResponseBody` (limitado a 64 KiB).
- **`NewDispatcher(opts ...DispatcherOption) *Dispatcher`**: cria um dispatcher configurável com `WithHTTPClient`, `WithMaxAttempts`, `WithInitialBackoff`, `WithMaxBackoff`, `WithTimeout` e `WithUserAgent`.
- **`(d *Dispatcher) Send(ctx context.Context, target Target, event Event) (DeliveryResult, error)`**: assina e envia o evento com retry automático em erros de rede, `429` e `5xx`, sem retry em `4xx` definitivos.

### Erros Sentinela

- **`ErrInvalidSignature`**: assinatura não corresponde a nenhum segredo configurado.
- **`ErrTimestampExpired`**: timestamp fora da janela de tolerância permitida.
- **`ErrMissingHeaders`**: headers obrigatórios ausentes ou timestamp inválido.
- **`ErrBodyTooLarge`**: corpo da requisição excedeu `MaxBodyBytes`.
- **`ErrEmptySecret`**: nenhum segredo não vazio foi informado.
- **`ErrInvalidTarget`**: URL de destino vazia ou inválida.
- **`ErrDeliveryFailed`**: entrega outbound falhou definitivamente ou esgotou as tentativas.

---

## Licença

Licenciado sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


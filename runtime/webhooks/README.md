# `runtime/webhooks`: Recebimento Seguro (Inbound) e Envio Confiável (Outbound)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/webhooks.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/webhooks)

O módulo `webhooks` fornece primitivos de produção para receber e enviar webhooks em Go, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele resolve de ponta a ponta os requisitos críticos de segurança e confiabilidade de webhooks: assinatura e verificação HMAC-SHA256 em tempo constante (`hmac.Equal`), proteção contra replay por janela de timestamp, rotação de segredos sem indisponibilidade, limite de tamanho de corpo, deduplicação idempotente e envio outbound com backoff exponencial.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/webhooks`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Comparação em tempo constante:** `Verify` e `VerifyAny` utilizam `hmac.Equal` para mitigar *timing attacks*.
- **Janela anti-replay:** rejeita timestamps fora de `Tolerance` (padrão `5m`) com `ErrTimestampExpired`.
- **Rotação de segredos sem downtime:** `ReceiverConfig.Secrets` permite manter segredo atual e anterior válidos simultaneamente.
- **Deduplicação idempotente:** `Deduper` evita reprocessamento de eventos duplicados (retorna `200 OK` sem reexecutar o handler).
- **Retry inteligente no `Dispatcher`:** faz backoff exponencial apenas em falhas de rede, `429` e `5xx`, sem repetir erros `4xx` definitivos.

---

## Exemplos de Uso

### 1. Receiver Inbound (`NewHandler`)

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

### 2. Dispatcher Outbound (`NewDispatcher`)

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

## Referência Completa da API

### Constantes de Headers e Padrões

| Constante | Valor | Descrição |
| --- | --- | --- |
| `HeaderID` | `"X-Webhook-Id"` | Identificador único do evento |
| `HeaderTimestamp` | `"X-Webhook-Timestamp"` | Timestamp Unix em segundos |
| `HeaderSignature` | `"X-Webhook-Signature"` | Assinatura no formato `v1=<hex>` |
| `HeaderEventType` | `"X-Webhook-Type"` | Tipo opcional do evento |
| `DefaultTolerance` | `5 * time.Minute` | Janela anti-replay |
| `DefaultMaxBodyBytes` | `1 << 20` (1 MiB) | Limite do corpo inbound |
| `DefaultDedupeTTL` | `24 * time.Hour` | TTL padrão de deduplicação |

### Assinatura, Deduplicação, Receiver e Dispatcher

- **`Sign(secret, id string, ts time.Time, payload []byte) string`**: HMAC-SHA256 `v1=<hex>` sobre `<id>.<unix_timestamp>.<payload>`.
- **`Verify(secret, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error`**.
- **`VerifyAny(secrets []string, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error`**.
- **`Deduper`** / **`NewMemoryDeduper()`**: `Seen(ctx, id, ttl) (bool, error)`, `Cleanup()`, `Len()`.
- **`NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler`**.
- **`NewDispatcher(opts ...DispatcherOption) *Dispatcher`**: `WithHTTPClient`, `WithMaxAttempts`, `WithInitialBackoff`, `WithMaxBackoff`, `WithTimeout`, `WithUserAgent`.

### Erros Sentinela

- `ErrInvalidSignature`, `ErrTimestampExpired`, `ErrMissingHeaders`, `ErrBodyTooLarge`, `ErrEmptySecret`, `ErrInvalidTarget`, `ErrDeliveryFailed`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd runtime/webhooks && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `runtime/webhooks` (`github.com/promovaweb/go-sdk/runtime/webhooks`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Deduper`, `MemoryDeduper`, `Target`, `DeliveryResult`, `DispatcherOption`, `Dispatcher`, `Event`, `ReceiverConfig`.
- **Opções `With*`:** `WithHTTPClient`, `WithMaxAttempts`, `WithInitialBackoff`, `WithMaxBackoff`, `WithTimeout`, `WithUserAgent`.
- **Construtores e funções:** `NewMemoryDeduper`, `NewDispatcher`, `NewHandler`, `Sign`, `Verify`, `VerifyAny`.
- **Métodos principais:** `Seen`, `Cleanup`, `Len`, `Send`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/runtime/webhooks`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd runtime/webhooks && GOWORK=off go vet ./...
cd runtime/webhooks && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licenciado sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

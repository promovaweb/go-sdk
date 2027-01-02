# `queue/store/cloudflare` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/queue/store/cloudflare`, que implementa `queue.Queue` sobre a **Cloudflare Queues REST API** (Pull Consumer API) sem dependências externas além de `github.com/promovaweb/go-sdk/infra/queue`.

---

## Arquitetura e Mapeamento de Endpoints

Todas as requisições utilizam `Authorization: Bearer <APIToken>`, `Content-Type: application/json` e `Accept: application/json` contra `BaseURL` (padrão `https://api.cloudflare.com/client/v4`).

- **`Enqueue` (`POST /accounts/{account_id}/queues/{queue_id}/messages`)**
  - Valida o `queue.Job`, aplica defaults (`ID`, `CreatedAt`, `RunAt`, `MaxAttempts`) e calcula `delay_seconds` quando `RunAt > now` (arredondado para cima em segundos inteiros).
  - Envia `{"body": job, "content_type": "json", "delay_seconds": ...}`.
- **`EnqueueBatch` (`POST /accounts/{account_id}/queues/{queue_id}/messages/batch`)**
  - Publica múltiplos jobs em uma única chamada HTTP com `{"messages": [...]}`.
- **`Dequeue` (`POST /accounts/{account_id}/queues/{queue_id}/messages/pull`)**
  - Solicita `{"batch_size": 1, "visibility_timeout_ms": ...}`.
  - Quando `result.messages` está vazio, retorna `(nil, queue.ErrEmpty)`, compatível com o loop de polling do `queue.WorkerPool`.
  - Quando há mensagem, decodifica `body` para `queue.Job`, sincroniza `Attempts` com o contador da Cloudflare e armazena o `lease_id` em um mapa `inflight` protegido por `sync.Mutex`.
- **`Ack` (`POST /accounts/{account_id}/queues/{queue_id}/messages/ack`)**
  - Localiza o `lease_id` pelo `jobID` (retornando `queue.ErrJobNotFound` se não estiver em andamento), envia `{"acks": [{"lease_id": "..."}]}` e remove o registro de `inflight`.
- **`Nack` (`POST /accounts/{account_id}/queues/{queue_id}/messages/ack`)**
  - **Retry:** quando `job.Attempts < job.MaxAttempts` (e o erro não é `queue.ErrUnknownHandler`), calcula `delay_seconds` a partir de `retryAt` e envia `{"retries": [{"lease_id": "...", "delay_seconds": ...}]}`.
  - **Dead-Letter:** quando as tentativas se esgotam (ou o handler é desconhecido), envia `acks` na fila principal para evitar reentrega infinita, publica o job (com `LastError` preenchido) em `DeadLetterQueueID` se configurado e registra uma cópia defensiva para consulta via `DeadLetters`.

---

## Segurança e Redação de Credenciais

Qualquer falha retornada pela camada HTTP ou no envelope de erro da Cloudflare (`success: false` ou status `>= 400`) passa pela função interna de redação antes de ser encapsulada em `*APIError` ou `error`. Se o valor de `APIToken` aparecer no corpo da resposta ou na mensagem de erro de transporte, ele é substituído por `[REDACTED]`.

---

## Estratégia de Testes Offline

A suíte em `queue/store/cloudflare/store_test.go` utiliza `httptest.NewServer` em loopback para simular os endpoints `/messages`, `/messages/batch`, `/messages/pull`, `/messages/ack` e a fila de DLQ:

- Validação de `Config` e opções funcionais (`WithBaseURL`, `WithHTTPClient`, `WithClock`, `WithVisibilityTimeout`, `WithDefaultMaxAttempts`).
- Verificação do header `Authorization: Bearer ...`, cálculo de `delay_seconds`, envio de `visibility_timeout_ms` e ciclo `Enqueue -> Dequeue -> Ack`.
- Verificação de `Nack` com retry (`retries` + `delay_seconds`) e exaustão de tentativas (`acks` + encaminhamento para DLQ + `DeadLetters`).
- Verificação de `*APIError` garantindo que o `APIToken` nunca vaza na mensagem de erro.
- Teste de integração ponta a ponta com `queue.NewWorkerPool` sob `-race`.

Para executar a validação localmente:

```bash
cd queue/store/cloudflare
go vet ./...
go test -race -v ./...
```

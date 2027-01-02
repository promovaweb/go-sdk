# `queue/store/supabase` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/queue/store/supabase`, que implementa `queue.Queue` sobre **Supabase Queues (`pgmq`)** nos modos **API PostgREST RPC** e **Postgres SQL** usando apenas a biblioteca padrão do Go além de `github.com/promovaweb/go-sdk/infra/queue` (zero CGO e zero dependências externas).

---

## Arquitetura dos Dois Modos

O pacote compartilha o mesmo conjunto de opções funcionais (`Option`), validação de nomes de fila (`ValidateQueueName`) e normalização de `queue.Job` entre as duas implementações:

### 1. Modo API (`APIStore` via PostgREST RPC)

Todas as requisições são enviadas via `POST <ProjectURL>/rest/v1/rpc/<fn>` com os headers:

- `apikey: <APIKey>`
- `Authorization: Bearer <BearerToken>` (usa `APIKey` quando `BearerToken` não é informado)
- `Content-Profile: <ContentProfile>` e `Accept-Profile: <ContentProfile>` (padrão `pgmq_public`)
- `Content-Type: application/json` e `Accept: application/json`

Mapeamento das operações de `queue.Queue`:

- **`Enqueue` (`POST /rest/v1/rpc/send`)**: valida o `queue.Job`, aplica defaults (`ID`, `CreatedAt`, `RunAt`, `MaxAttempts`), calcula `sleep_seconds` arredondado para cima quando `RunAt > now` e envia `{"queue_name", "message", "sleep_seconds"}`.
- **`Dequeue` (`POST /rest/v1/rpc/read`)**: solicita `{"queue_name", "sleep_seconds", "n": 1}`. Quando a resposta está vazia, retorna `(nil, queue.ErrEmpty)`. Quando retorna mensagem, decodifica `message` em `queue.Job`, incrementa `Attempts` com base em `read_ct` e guarda o `msg_id` em um mapa `inflight` protegido por `sync.Mutex`.
- **`Ack` (`POST /rest/v1/rpc/delete`)**: localiza o `msg_id` pelo `jobID` (ou retorna `queue.ErrJobNotFound`), envia `{"queue_name", "message_id"}` e remove a entrada de `inflight`.
- **`Nack`**:
  - **Dead-letter** (`Attempts >= MaxAttempts` ou `errors.Is(cause, queue.ErrUnknownHandler)`): quando `DeadLetterQueue` está configurada, publica o job atualizado via `send` na DLQ e remove o `msg_id` da fila principal via `delete`; caso contrário, arquiva na fila principal via `POST /rest/v1/rpc/archive`. Em ambos os casos registra uma cópia defensiva em memória para `DeadLetters`.
  - **Retry**: calcula `sleep_seconds` a partir de `retryAt`, publica o job atualizado (preservando `Attempts` e `LastError`) via `send` e remove o `msg_id` anterior via `delete`.
- **`DeadLetters`**: retorna cópias defensivas dos jobs movidos para DLQ/arquivo por esta instância.

### 2. Modo Postgres SQL (`SQLStore` sobre `*sql.DB`)

Opera diretamente sobre as funções SQL da extensão `pgmq` em qualquer conexão `*sql.DB` (compatível com `db/driver/supabase.OpenPostgres`):

- **`EnsureQueue`**: executa `SELECT pgmq.create($1)` para a fila principal e, se definida, para a `DeadLetterQueue`.
- **`Enqueue`**: executa `SELECT pgmq.send($1, $2::jsonb, $3)`.
- **`Dequeue`**: executa `SELECT msg_id, read_ct, enqueued_at, vt, message FROM pgmq.read($1, $2, $3)`, retornando `(nil, queue.ErrEmpty)` quando `sql.ErrNoRows`.
- **`Ack`**: executa `SELECT pgmq.delete($1, $2::bigint)`.
- **`Nack`**:
  - **Dead-letter**: executa `pgmq.send` na DLQ + `pgmq.delete` na fila principal (quando `DeadLetterQueue` está configurada) ou `SELECT pgmq.archive($1, $2::bigint)`.
  - **Retry**: executa `pgmq.send` com `sleep_seconds` e `pgmq.delete` do `msg_id` anterior.
- **`DeadLetters`**: consulta diretamente a tabela de arquivo (`SELECT message FROM pgmq.a_<queue> ORDER BY msg_id ASC`) ou a tabela da DLQ dedicada (`SELECT message FROM pgmq.q_<dlq> ORDER BY msg_id ASC`), enriquecendo `LastError` e `Attempts` quando o job foi descartado pela instância atual.

---

## Segurança

- **Redação automática de credenciais (`APIStore`)**: qualquer falha de transporte HTTP ou erro retornado pelo PostgREST (`*APIError`) tem todas as ocorrências de `APIKey` e `BearerToken` substituídas por `[REDACTED]` em `Message`, `Details`, `Hint`, `Code` e `Error()`.
- **Prevenção contra SQL Injection (`SQLStore` e `APIStore`)**: `ValidateQueueName` aceita exclusivamente caracteres ASCII `[a-zA-Z0-9_]` para nomes de fila principal e DLQ, garantindo segurança ao referenciar tabelas gerenciadas pelo `pgmq` (`pgmq.a_<queue>` e `pgmq.q_<dlq>`).

---

## Estratégia de Testes Offline

A suíte em `queue/store/supabase/` executa 100% offline, sem acesso à rede e sem CGO:

- `api_store_test.go`: simula `/rest/v1/rpc/send`, `/read`, `/delete` e `/archive` via `httptest.NewServer`, validando headers (`apikey`, `Authorization`, `Content-Profile`, `Accept-Profile`), agendamento futuro, `Ack`, `Nack` com retry, archive e DLQ dedicada, redação de credenciais em `*APIError` e integração ponta a ponta com `queue.NewWorkerPool`.
- `sql_store_test.go`: implementa um driver `database/sql/driver` em memória simulando `pgmq.create`, `pgmq.send`, `pgmq.read`, `pgmq.delete`, `pgmq.archive`, `pgmq.a_<queue>` e `pgmq.q_<dlq>`, validando proteção contra nomes inválidos, ciclo completo de jobs e integração com `queue.NewWorkerPool` sob `-race`.

Para validar localmente:

```bash
cd queue/store/supabase
go vet ./...
go test -race -v ./...
```

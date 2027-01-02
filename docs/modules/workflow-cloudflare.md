# `workflow/store/cloudflare` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`, que implementa `workflow.StateStore` sobre a **Cloudflare Workers KV REST API** e disponibiliza um cliente HTTP puro para a **Cloudflare Workflows REST API**, sem dependências externas além de `github.com/promovaweb/go-sdk/infra/workflow`.

---

## Arquitetura e Mapeamento de Endpoints

Todas as requisições autenticam com `Authorization: Bearer <APIToken>` contra `BaseURL` (padrão `https://api.cloudflare.com/client/v4`) usando `*http.Client` com timeout padrão de `30s` (customizável via `WithHTTPClient`).

### `KVStateStore` (`workflow.StateStore`)

As chaves gravadas no Workers KV seguem o formato `<prefix>:<id>` (com prefixo padrão `"workflow"`, ajustável por `KVConfig.KeyPrefix` ou `WithKeyPrefix`), aplicando `url.PathEscape` em todos os segmentos de rota.

- **`Save` (`PUT /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/values/{prefix}:{id}`)**
  - Valida `report.ID` (`ErrInvalidID` se vazio).
  - Serializa `workflow.ExecutionReport` em JSON (`Content-Type: application/json`).
  - Verifica o status HTTP e o envelope JSON da Cloudflare (`success: false`) caso presente.
- **`Get` (`GET /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/values/{prefix}:{id}`)**
  - Valida `id` (`ErrInvalidID` se vazio).
  - Converte HTTP `404` em `workflow.ErrNotFound`, mantendo compatibilidade total com `workflow.StateStore`.
  - Decodifica o corpo JSON diretamente para `workflow.ExecutionReport`.

### `WorkflowsClient`

- **`CreateInstance` (`POST /accounts/{account_id}/workflows/{workflow_name}/instances`)**
  - Envia `{"params": params}` (ou `{}` quando `params == nil`) e decodifica o campo `result` do envelope Cloudflare em `Instance`.
- **`GetInstance` (`GET /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}`)**
  - Consulta o estado atual (`status`, `version_id`, `params`, `output`, `error`, timestamps `queued`, `start`, `end`) e retorna `Instance`.
- **`SendEvent` (`POST /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}/events/{event_type}`)**
  - Envia o `payload` serializado em JSON (ou `{}` quando `nil`) para despertar ou sinalizar uma instância em espera.

---

## Segurança e Redação de Credenciais

Qualquer falha HTTP (`status < 200 || status >= 300`), envelope Cloudflare com `success: false` ou erro de transporte passa pela função interna `redactToken` antes de retornar `*APIError` ou `error`. Se o valor de `APIToken` aparecer na resposta da API ou na mensagem de erro, ele é substituído por `[REDACTED]`.

---

## Estratégia de Testes Offline

A suíte em `workflow/store/cloudflare/store_test.go` usa `httptest.NewServer` em loopback para validar o submódulo 100% offline:

- Validação de `KVConfig`, `WorkflowsConfig` e parâmetros obrigatórios (`ErrMissingAccountID`, `ErrMissingNamespaceID`, `ErrMissingAPIToken`, `ErrInvalidID`, `ErrMissingWorkflowName`, `ErrMissingInstanceID`, `ErrMissingEventType`).
- Integração direta de `KVStateStore` com `workflow.NewEngine(workflow.WithStore(store))`, validando `Save`, `Get`, prefixo de chave e `404 -> workflow.ErrNotFound`.
- Ciclo completo de `WorkflowsClient`: `CreateInstance`, `GetInstance` e `SendEvent`.
- Redação de `APIToken` em `*APIError` tanto no `KVStateStore` quanto no `WorkflowsClient`.
- Teste concorrente sob `-race` executando múltiplas goroutines simultâneas no store e no cliente.

Para executar a validação localmente:

```bash
cd workflow/store/cloudflare
go vet ./...
go test -race -v ./...
```

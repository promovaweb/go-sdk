# `workflow/store/cloudflare`: Cloudflare Workers KV `StateStore` e Cliente Cloudflare Workflows

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare)

O submódulo `workflow/store/cloudflare` fornece duas integrações oficiais para o módulo `workflow` utilizando **apenas a biblioteca padrão do Go** e `github.com/promovaweb/go-sdk/infra/workflow` (zero dependências externas):

- **`KVStateStore`**: implementa `workflow.StateStore` (`Save` e `Get`) persistindo `workflow.ExecutionReport` em JSON na **Cloudflare Workers KV REST API**.
- **`WorkflowsClient`**: cliente leve para disparar, consultar e enviar eventos para instâncias na **Cloudflare Workflows REST API**.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/workflow` + standard library.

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

## Exemplo 1: `KVStateStore` integrado ao `workflow.Engine`

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/infra/workflow"
	wfcf "github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare"
)

func main() {
	store, err := wfcf.NewStateStore(
		wfcf.KVConfig{
			AccountID:   os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
			NamespaceID: os.Getenv("CLOUDFLARE_KV_NAMESPACE_ID"),
			APIToken:    os.Getenv("CLOUDFLARE_API_TOKEN"),
		},
		wfcf.WithKeyPrefix("orders"),
	)
	if err != nil {
		panic(err)
	}

	engine := workflow.NewEngine(workflow.WithStore(store))

	def := workflow.New("order-checkout").
		Step(workflow.Step{
			Name: "reserve-stock",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("reserved", true)
				return nil
			},
		})

	ctx := workflow.WithTenantID(context.Background(), "acme")
	report, err := engine.Execute(ctx, def, map[string]any{"order_id": "ord_42"})
	if err != nil {
		panic(err)
	}

	saved, err := store.Get(ctx, report.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Execução %s salva no KV com status %s\n", saved.ID, saved.Status)
}
```

---

## Exemplo 2: Disparo, Consulta e Eventos com `WorkflowsClient`

```go
package main

import (
	"context"
	"fmt"
	"os"

	wfcf "github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare"
)

func main() {
	client, err := wfcf.NewClient(wfcf.WorkflowsConfig{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	inst, err := client.CreateInstance(ctx, "invoice-sync", map[string]any{
		"invoice_id": "inv_1001",
	})
	if err != nil {
		panic(err)
	}

	status, err := client.GetInstance(ctx, "invoice-sync", inst.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Instância %s em status %s\n", status.ID, status.Status)

	err = client.SendEvent(ctx, "invoice-sync", inst.ID, "payment.approved", map[string]any{
		"amount": 1500,
	})
	if err != nil {
		panic(err)
	}
}
```

---

## Referência da API

### Configuração e Opções

- **`KVConfig`**: `AccountID`, `NamespaceID`, `APIToken`, `KeyPrefix` (padrão `"workflow"`) e `BaseURL` (padrão `https://api.cloudflare.com/client/v4`).
- **`WorkflowsConfig`**: `AccountID`, `APIToken` e `BaseURL`.
- **`WithBaseURL(baseURL string)`**: sobrescreve a URL base da API Cloudflare (ideal para testes com `httptest.NewServer`).
- **`WithHTTPClient(client *http.Client)`**: injeta um `*http.Client` customizado.
- **`WithKeyPrefix(prefix string)`**: define o prefixo das chaves gravadas no Workers KV (`<prefix>:<id>`).

### `KVStateStore` (`workflow.StateStore`)

- **`NewStateStore(cfg KVConfig, opts ...Option) (*KVStateStore, error)`**: valida as credenciais e cria o store.
- **`(s *KVStateStore) Save(ctx context.Context, report workflow.ExecutionReport) error`**: serializa o relatório em JSON e grava via `PUT .../values/{prefix}:{id}`.
- **`(s *KVStateStore) Get(ctx context.Context, id string) (workflow.ExecutionReport, error)`**: busca e decodifica o relatório; converte HTTP `404` em `workflow.ErrNotFound`.

### `WorkflowsClient`

- **`NewClient(cfg WorkflowsConfig, opts ...Option) (*WorkflowsClient, error)`**: valida as credenciais e cria o cliente.
- **`(c *WorkflowsClient) CreateInstance(ctx context.Context, workflowName string, params any) (Instance, error)`**: dispara uma nova instância (`POST .../workflows/{workflow_name}/instances`).
- **`(c *WorkflowsClient) GetInstance(ctx context.Context, workflowName, instanceID string) (Instance, error)`**: consulta estado e saída de uma instância (`GET .../workflows/{workflow_name}/instances/{instance_id}`).
- **`(c *WorkflowsClient) SendEvent(ctx context.Context, workflowName, instanceID, eventType string, payload any) error`**: envia um evento externo para uma instância em execução (`POST .../instances/{instance_id}/events/{event_type}`).

### Erros e Segurança

- **`APIError`**: erro estruturado (`StatusCode`, `Operation`, `Code`, `Message`, `Body`) com redação automática de qualquer ocorrência de `APIToken` para `[REDACTED]`.
- **Erros sentinela**: `ErrMissingAccountID`, `ErrMissingNamespaceID`, `ErrMissingAPIToken`, `ErrInvalidID`, `ErrMissingWorkflowName`, `ErrMissingInstanceID` e `ErrMissingEventType`.

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/workflow/store/cloudflare` (`github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `WorkflowsConfig`, `Instance`, `WorkflowsClient`, `KVConfig`, `KVStateStore`, `APIError`, `Option`.
- **Opções `With*`:** `WithBaseURL`, `WithHTTPClient`, `WithKeyPrefix`.
- **Construtores e funções:** `NewClient`, `NewStateStore`.
- **Métodos principais:** `CreateInstance`, `GetInstance`, `SendEvent`, `Save`, `Get`, `Error`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/workflow/store/cloudflare && GOWORK=off go vet ./...
cd infra/workflow/store/cloudflare && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licenciado sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


# `ai/approvals`: Inbox de Aprovações Persistente / Human-in-the-Loop em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/approvals.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/approvals)

O pacote `approvals` (`github.com/promovaweb/go-sdk/ai/approvals`) implementa uma fila persistente de aprovação humana (*human-in-the-loop*, HITL) para ações sensíveis executadas por agentes de IA em Go. Ele é multi-tenant *fail-closed* sobre `core/tenant`, rastreia o ator autenticado via `core/identity` e publica eventos de ciclo de vida em tempo real via `runtime/events`.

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
go get github.com/promovaweb/go-sdk/ai/approvals
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/approvals`
- **Pacote Go:** `approvals`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`core/identity v0.38.0`, `core/tenant v0.38.0` e `runtime/events v0.38.0`). Zero dependências externas, zero `replace` e zero CGO.

---

## Arquitetura e Conceitos Principais

O `ai/approvals` separa três responsabilidades claras:

1. **Política por Ferramenta (`ToolPolicy`):**
   - `PolicyAutoApprove` (`auto_approve`): libera a execução imediatamente.
   - `PolicyRequireApproval` (`require_approval`): coloca a ação na fila humana como `pending`.
   - `PolicyDeny` (`deny`): bloqueia a execução imediatamente com `ErrDeniedByPolicy`.
   - Suporte a wildcards como `stripe_*`, `asaas_create_*` e `*`. A avaliação prioriza políticas específicas de agente sobre políticas globais do tenant e correspondências exatas sobre wildcards.
2. **Solicitação de Aprovação (`ApprovalRequest`):**
   - Armazena `Summary` (prévia legível para o revisor humano), `Arguments` (payload original proposto pelo agente) e `EditedArguments` (payload ajustado pelo humano antes de aprovar).
   - O método `EffectiveArguments()` devolve `EditedArguments` quando presente; caso contrário, devolve `Arguments`.
   - Estados válidos: `pending`, `approved`, `rejected`, `expired`, `executed` e `failed`.
3. **Gate e Eventos em Tempo Real:**
   - `ApprovalGate` encapsula `EvaluatePolicy` + `RequestApproval` em uma única chamada (`CheckOrRequest`) pronta para plugar em `ai/agents`.
   - Eventos publicados automaticamente no `runtime/events`:
     - `ai.approval.requested`
     - `ai.approval.approved`
     - `ai.approval.rejected`
     - `ai.approval.expired`
     - `ai.approval.executed`

---

## Isolamento Multi-Tenant *Fail-Closed*

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`. Sem tenant válido, o serviço retorna `tenant.ErrMissingTenant` antes de consultar o `Store`.

Quando há uma identidade autenticada no contexto (`core/identity`):
- `RequestApproval` preenche `RequestedBy` automaticamente se estiver vazio.
- `Approve` e `Reject` preenchem `DecidedBy` automaticamente se o argumento `decidedBy` vier vazio.

---

## Exemplos de Uso

### 1. Configurando Políticas e Avaliando com Wildcards

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/approvals"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := approvals.NewService(
		approvals.NewMemoryStore(),
		approvals.WithDefaultPolicy(approvals.PolicyRequireApproval),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	// Bloqueia qualquer ferramenta Stripe por padrão no tenant.
	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{
		ToolPattern: "stripe_*",
		Decision:    approvals.PolicyDeny,
		Description: "Stripe desabilitado para agentes",
	})

	// Libera apenas leitura de saldo para o agente billing.
	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{
		AgentID:     "billing",
		ToolPattern: "stripe_get_balance",
		Decision:    approvals.PolicyAutoApprove,
		Description: "Consulta de saldo segura",
	})

	d1, _, _ := svc.EvaluatePolicy(ctx, "billing", "stripe_get_balance")
	d2, _, _ := svc.EvaluatePolicy(ctx, "billing", "stripe_charge")
	fmt.Println(d1, d2) // auto_approve deny
}
```

### 2. Usando `ApprovalGate` e Editando Argumentos na Aprovação

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/approvals"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := approvals.NewService(approvals.NewMemoryStore())
	gate := approvals.NewApprovalGate(svc)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{
		ToolPattern: "asaas_create_*",
		Decision:    approvals.PolicyRequireApproval,
	})

	res, err := gate.CheckOrRequest(
		ctx,
		"billing",
		"sess_42",
		"asaas_create_charge",
		"asaas",
		"Criar cobrança de R$ 500,00 para ACME",
		json.RawMessage(`{"value":500,"customer":"cus_123"}`),
	)
	if err != nil {
		panic(err)
	}
	if res.Pending {
		// Humano revisa, aplica desconto e aprova.
		approved, err := svc.Approve(
			ctx,
			res.Request.ID,
			"luiz",
			json.RawMessage(`{"value":350,"customer":"cus_123"}`),
			"Desconto de 30% aprovado",
		)
		if err != nil {
			panic(err)
		}
		fmt.Println("Executar com:", string(approved.EffectiveArguments()))

		// Após executar a tool, registra o resultado.
		_, _ = svc.MarkExecuted(ctx, approved.ID, json.RawMessage(`{"id":"pay_99"}`), nil)
	}
}
```

### 3. Escutando Eventos em Tempo Real com `runtime/events`

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/ai/approvals"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := approvals.NewService(
		approvals.NewMemoryStore(),
		approvals.WithEventBus(bus),
		approvals.WithDefaultTTL(15*time.Minute),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	sub, err := bus.Subscribe(ctx, "ai.approval.*")
	if err != nil {
		panic(err)
	}
	defer sub.Close()

	_, _ = svc.RequestApproval(ctx, approvals.ApprovalRequest{
		AgentID:  "support",
		ToolName: "asaas_refund",
		Summary:  "Estorno solicitado pelo cliente",
	})

	ev := <-sub.Events()
	fmt.Println("Evento recebido:", ev.Topic)
}
```

---

## Persistência SQL e `Migrations()`

O `SQLStore` opera diretamente sobre `*sql.DB` da biblioteca padrão (zero CGO):

- **SQLite / libSQL / Turso:** `approvals.NewSQLStore(db)` (placeholders `?`).
- **PostgreSQL:** `approvals.NewSQLStore(db, approvals.WithPostgresPlaceholders())` (placeholders `$1`, `$2`, ...).

As migrations SQL vêm embutidas via `//go:embed migrations/*.sql` e podem ser obtidas com `approvals.Migrations() fs.FS`. O arquivo `0001_create_approvals_tables.sql` cria:

- `ai_approval_policies` com índice composto `(tenant_id, agent_id, tool_pattern)`.
- `ai_approval_requests` com índices compostos `(tenant_id, status, created_at)` e `(tenant_id, agent_id, status)`.

---

## Erros Sentinela

| Erro | Quando ocorre |
| --- | --- |
| `ErrNotFound` | Solicitação ou política inexistente no tenant atual. |
| `ErrInvalidTransition` | Tentativa de aprovar/rejeitar item não `pending`, ou marcar como executado item não `approved`. |
| `ErrDeniedByPolicy` | `ApprovalGate.CheckOrRequest` encontra política `PolicyDeny`. |
| `ErrExpired` | Tentativa de aprovar uma solicitação cujo `ExpiresAt` já passou. |
| `ErrInvalidInput` | Campos obrigatórios ausentes ou `edited_arguments` em JSON inválido. |
| `ErrNilDB` | `NewSQLStore(nil)` chamado sem `*sql.DB`. |

---

## Testes Offline

A suíte `approvals_test.go` é 100% offline e valida políticas com wildcards, ciclo de vida completo, eventos em `runtime/events`, `ApprovalGate`, isolamento multi-tenant *fail-closed*, `Migrations() fs.FS`, placeholders SQL (`?` e `$1`) e concorrência sob `-race`.

```bash
go test -race -v ./...
```

---

## Licença

MIT License. Veja o arquivo `LICENSE` na raiz do repositório.

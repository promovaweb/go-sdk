# `ai/agents`: Motor de Agentes de IA para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/agents.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/agents)

O pacote `agents` (`github.com/promovaweb/go-sdk/ai/agents`) implementa o motor de agentes de IA do `go-sdk`, combinando prompts de sistema, ferramentas customizadas, servidores MCP em memória (`runtime/mcp` via `Catalog()` e `CallTool()`), busca em bases de conhecimento (RAG com citações), controle de permissões fail-closed, auditoria de consumo e memória de sessão isolada por tenant.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/agents`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`ai`, `core/identity`, `core/tenant`, `runtime/mcp`).

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	provider := ai.NewMockProvider("local").WithResponses(
		ai.ChatResponse{
			ID:      "resp_1",
			Model:   "fast-v1",
			Message: ai.AssistantMessage("Olá! Como posso ajudar hoje?"),
			Usage:   ai.Usage{InputTokens: 25, OutputTokens: 12, TotalTokens: 37, CostMicroCents: 120},
		},
	)

	runner := agents.NewRunner(
		provider,
		agents.WithUsageHook(func(_ context.Context, rec agents.RunUsageRecord) {
			fmt.Printf("uso: tenant=%s agent=%s tokens=%d micro_cents=%d\n",
				rec.TenantID, rec.AgentID, rec.Usage.TotalTokens, rec.Usage.CostMicroCents)
		}),
	)

	_ = runner.RegisterTool(ai.ToolDefinition{
		Name:        "ping",
		Description: "Verifica conectividade",
		Parameters:  json.RawMessage(`{"type":"object"}`),
	}, func(_ context.Context, _ json.RawMessage) (any, error) {
		return map[string]string{"status": "ok"}, nil
	})

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "u_1", Type: identity.TypeUser, TenantID: "acme"})

	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "support",
		Name:         "Assistente de Suporte",
		SystemPrompt: "Responda de forma clara e objetiva em português.",
		Model:        "fast-v1",
		AllowedTools: []string{"ping"},
		Active:       true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID:   "support",
		SessionID: "sess-01",
		Input:     "Olá!",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Content)
}
```

---

## Principais Recursos

- **Isolamento Multi-Tenant Fail-Closed**: `RegisterAgent`, `GetAgent`, `ListAgents` e `Run` exigem `tenant.Require(ctx)` e isolam definições e sessões por `TenantID`.
- **Servidores MCP em Memória (`runtime/mcp`)**: `RegisterMCPServer(name, srv)` descobre automaticamente as ferramentas via `srv.Catalog()` e as executa via `srv.CallTool(...)`, compatível com todos os servidores MCP do SDK e do usuário.
- **Permissões Fail-Closed**: `AllowedTools` restringe as ferramentas disponíveis (quando vazio, bloqueia automaticamente ferramentas MCP de escrita/exclusão) e `PermissionChecker` valida cada chamada contra `identity.Actor`.
- **RAG com Citações**: com `WithKnowledgeSearcher` e `AgentDefinition.KnowledgeBaseIDs`, a ferramenta `search_knowledge` é exposta automaticamente e as citações são acumuladas em `RunResult.Citations`.
- **Memória Multi-Turno**: `SessionStore` e `MemorySessionStore` thread-safe isolados por `TenantID`/`SessionID` com limite configurável de mensagens.
- **Auditoria e Limite de Passos**: `MaxSteps` (padrão `8`, retornando `ErrMaxStepsExceeded`) e `WithUsageHook` com `RunUsageRecord` completo.

---

## Testes Offline

```bash
cd ai/agents && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

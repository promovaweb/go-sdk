# `ai/agents`: Motor de Agentes de IA para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/agents.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/agents)

O pacote `agents` (`github.com/promovaweb/go-sdk/ai/agents`) implementa o motor de agentes de IA do `go-sdk`, combinando prompts de sistema, ferramentas customizadas, servidores MCP em memória (`runtime/mcp` via `Catalog()` e `CallTool()`), busca em bases de conhecimento (RAG com citações), controle de permissões *fail-closed*, auditoria de consumo e memória de sessão isolada por tenant.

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
go get github.com/promovaweb/go-sdk/ai/agents
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/agents`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`ai`, `core/identity`, `core/tenant`, `runtime/mcp`).

---

## Arquitetura e Segurança

- **Isolamento Multi-Tenant *Fail-Closed*:** `RegisterAgent`, `GetAgent`, `ListAgents` e `Run` exigem `tenant.Require(ctx)` e isolam definições e sessões por `TenantID`.
- **Permissões de Ferramentas *Fail-Closed*:** `AllowedTools` restringe explicitamente as ferramentas disponíveis; quando vazio, ferramentas MCP de escrita ou exclusão são bloqueadas automaticamente.
- **PermissionChecker:** hook opcional que valida cada chamada de ferramenta contra o `identity.Actor` presente no contexto.
- **Proteção contra loops infinitos:** `MaxSteps` (padrão `8`) interrompe o ciclo de *tool calling* retornando `ErrMaxStepsExceeded`.
- **Auditoria de consumo:** `WithUsageHook` recebe `RunUsageRecord` com `TenantID`, `AgentID`, tokens e custo em micro-centavos ao final de cada execução.
- **Sessões isoladas:** `MemorySessionStore` é *thread-safe* e mantém o histórico separado por `(TenantID, SessionID)` com limite configurável de mensagens.

---

## Exemplos de Uso

### 1. Agente com Ferramenta Customizada e Auditoria de Consumo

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

### 2. Integrando Servidor MCP em Memória

```go
// Qualquer servidor criado com runtime/mcp expõe Catalog() e CallTool(...)
_ = runner.RegisterMCPServer("docs", docsMCPServer)
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `NewRunner(provider, opts...) *Runner` | Cria o motor de agentes |
| `WithUsageHook(fn)` | Hook de auditoria (`RunUsageRecord`) |
| `WithKnowledgeSearcher(fn)` | Ativa ferramenta `search_knowledge` e coleta citações em `RunResult.Citations` |
| `AgentDefinition` | `ID`, `Name`, `SystemPrompt`, `Model`, `AllowedTools`, `KnowledgeBaseIDs`, `MaxSteps`, `Active` |
| `RunRequest` | `AgentID`, `SessionID`, `Input` |
| `RunResult` | `Content`, `Citations`, `Usage`, `Steps` |
| `RegisterTool(def, fn)` | Registra ferramenta local |
| `RegisterMCPServer(name, srv)` | Conecta servidor `runtime/mcp` em memória |
| `RegisterAgent(ctx, def)` / `GetAgent` / `ListAgents` | CRUD isolado por tenant |
| `Run(ctx, req)` | Executa turno do agente com loop de ferramentas |
| `SessionStore` / `MemorySessionStore` | Persistência de histórico multi-turno |
| `ErrMaxStepsExceeded` | Limite `MaxSteps` atingido |

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`. O estado padrão de sessões e agentes é mantido em memória via interfaces extensíveis.

---

## Testes Offline

```bash
cd ai/agents && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `ai/agents` (`github.com/promovaweb/go-sdk/ai/agents`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `SessionStore`, `MemorySessionStore`, `RunnerOption`, `Runner`, `AgentDefinition`, `ToolHandler`, `KnowledgeHit`, `KnowledgeResult`, `KnowledgeSearcher`, `PermissionChecker`, `RunUsageRecord`, `UsageHook`, `ToolTrace`, `RunRequest`, `RunResult`.
- **Opções `With*`:** `WithKnowledgeSearcher`, `WithPermissionChecker`, `WithUsageHook`, `WithSessionStore`, `WithClock`.
- **Construtores e funções:** `NewMemorySessionStore`, `NewRunner`.
- **Métodos principais:** `Append`, `History`, `Clear`, `RegisterAgent`, `GetAgent`, `ListAgents`, `RegisterTool`, `RegisterMCPServer`, `Run`, `Clone`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/ai/agents`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd ai/agents && GOWORK=off go vet ./...
cd ai/agents && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

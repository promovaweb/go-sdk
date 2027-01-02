# `ai/assistants`: Assistentes Proativos, Equipes de Agentes e Roteamento por Complexidade

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/assistants.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/assistants)

O pacote `assistants` (`github.com/promovaweb/go-sdk/ai/assistants`) entrega orquestração avançada de assistentes proativos agendados, assistentes reativos orientados a eventos, equipes multiagente (Supervisor + Especialistas em paralelo e Maker-Checker com handoff humano estruturado) e roteamento automático de modelos por complexidade (`TierFast` vs `TierStrong`), com isolamento multi-tenant *fail-closed* sobre `core/tenant`.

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
go get github.com/promovaweb/go-sdk/ai/assistants
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/assistants`
- **Pacote Go:** `assistants`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas (`go-sdk`):**
  - `github.com/promovaweb/go-sdk/ai`
  - `github.com/promovaweb/go-sdk/ai/agents`
  - `github.com/promovaweb/go-sdk/core/identity`
  - `github.com/promovaweb/go-sdk/core/tenant`
  - `github.com/promovaweb/go-sdk/infra/notify`
  - `github.com/promovaweb/go-sdk/infra/scheduler`
  - `github.com/promovaweb/go-sdk/runtime/events`
- **Zero `replace` no `go.mod` e zero CGO.**

---

## Visão Geral dos 4 Pilares

1. **Assistente Proativo Agendado (`ScheduledAssistant`):**
   - Registra rotinas periódicas via cron no `infra/scheduler.Scheduler` sob chave `<tenantID>:<routineID>`.
   - Executa `agents.Runner.Run` com tenant e `identity.Actor` propagados no `context.Context`.
   - Aplica deduplicação *alert-only-on-change* por hash SHA-256 normalizado (`ContentHashSHA256`) ou `ChangeDetector` customizado salvo em `StateStore` (`MemoryStateStore` incluso).
   - Dispara alertas multicanal pelo `infra/notify.Router` apenas quando há mudança real, evitando fadiga de notificações.
2. **Assistente Reativo a Eventos (`EventAssistant`):**
   - Inscreve gatilhos (`EventTrigger`) por tenant em padrões com wildcard do `runtime/events.Bus` (como `ticket.created`, `chat.message.received`, `crm.deal.rotten`, `billing.invoice.overdue`).
   - Filtra payloads com `FilterFunc`, constrói `agents.RunRequest` via `PromptBuilder` (ou `DefaultPromptBuilder`) e opcionalmente republica o resultado em um tópico de resposta (`PublishReplyTo`).
3. **Equipes de Agentes (`AgentTeam`):**
   - **Supervisor + Especialistas (`RunSupervisor`):** decompõe um objetivo em subtarefas executadas em paralelo com controle de concorrência (`MaxConcurrency`) e consolida o diagnóstico final.
   - **Maker-Checker (`RunMakerChecker`):** um agente Maker redige a resposta e um agente Checker avalia contra rubrica e políticas (`Score` de `0` a `100`). Se ficar abaixo de `MinScore`, realimenta o Maker até `MaxRevisions` ou gera um `HandoffSummary` pronto para escalonamento humano em `modules/chat` e `modules/tickets`.
4. **Roteamento por Complexidade (`ComplexityRouter`):**
   - Implementa `ai.Provider` e `ai.StreamProvider`.
   - Classifica cada `ai.ChatRequest` em `TierFast` (modelo rápido e econômico) ou `TierStrong` (modelo avançado para raciocínio profundo, JSON Schema, anexos multimodais, histórico longo ou múltiplas ferramentas) usando heurísticas determinísticas de latência zero ou `ClassifierFunc` plugável.

---

## Isolamento Multi-Tenant *Fail-Closed*

Todas as operações de registro, consulta e execução em `ScheduledAssistant`, `EventAssistant` e `AgentTeam` validam o tenant via `tenant.Require(ctx)`:

- Chamadas sem tenant válido falham imediatamente com `tenant.ErrMissingTenant`.
- Rotinas agendadas, gatilhos de eventos, estados de deduplicação SHA-256 e catálogos de especialistas ficam estritamente particionados por `tenantID`.
- Um tenant nunca visualiza, pausa, dispara nem consome recursos registrados por outro tenant.

---

## Exemplos Reais em Go

### 1. Assistente Proativo Agendado com Deduplicação *Alert-Only-on-Change*

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/ai/assistants"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/notify"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func main() {
	provider := ai.NewMockProvider("local").WithResponses(
		ai.ChatResponse{Message: ai.AssistantMessage("2 faturas críticas vencidas: #901, #902")},
		ai.ChatResponse{Message: ai.AssistantMessage("2 faturas críticas vencidas: #901, #902")},
	)

	runner := agents.NewRunner(provider)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "billing-watch",
		Name:         "Vigilância Financeira",
		SystemPrompt: "Resuma apenas faturas vencidas acima de R$ 5.000.",
		Active:       true,
	})

	inbox := notify.NewMemoryChannel("inapp")
	notifyRouter, _ := notify.NewRouter(inbox)
	sched := scheduler.New()

	proactive, err := assistants.NewScheduledAssistant(
		runner,
		sched,
		assistants.WithNotifyRouter(notifyRouter),
	)
	if err != nil {
		panic(err)
	}

	_, err = proactive.Register(ctx, assistants.ScheduledRoutine{
		ID:        "daily-overdue",
		Name:      "Resumo de Inadimplência",
		Cron:      "0 8 * * *",
		AgentID:   "billing-watch",
		Prompt:    "Liste as faturas críticas vencidas hoje.",
		Subject:   "Alerta Financeiro Diário",
		Severity:  notify.SeverityWarning,
		Recipient: notify.Recipient{ID: "finance-lead", Email: "financas@acme.com.br"},
		Channels:  []string{"inapp"},
	})
	if err != nil {
		panic(err)
	}

	// Primeira execução: detecta novidade e envia alerta.
	rep1, _ := proactive.RunNow(ctx, "daily-overdue")
	// Segunda execução com mesmo resultado: deduplicada (Changed=false, Notified=false).
	rep2, _ := proactive.RunNow(ctx, "daily-overdue")

	fmt.Printf("Run 1 -> changed=%v notified=%v\n", rep1.Changed, rep1.Notified)
	fmt.Printf("Run 2 -> changed=%v notified=%v deliveries=%d\n", rep2.Changed, rep2.Notified, len(inbox.Deliveries()))
}
```

### 2. Assistente Reativo no `runtime/events.Bus`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/ai/assistants"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	provider := ai.NewMockProvider("local").WithResponses(
		ai.ChatResponse{Message: ai.AssistantMessage("Prioridade P1 confirmada: acionar plantão SRE.")},
	)
	runner := agents.NewRunner(provider)
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:     "triage-bot",
		Name:   "Triagem Automática",
		Active: true,
	})

	done := make(chan assistants.EventExecutionReport, 1)
	reactive, err := assistants.NewEventAssistant(
		runner,
		bus,
		assistants.WithEventResultHandler(func(_ context.Context, rep assistants.EventExecutionReport) {
			done <- rep
		}),
	)
	if err != nil {
		panic(err)
	}
	defer reactive.Close()

	err = reactive.Subscribe(ctx, assistants.EventTrigger{
		ID:           "urgent-ticket-trigger",
		TopicPattern: "ticket.*",
		AgentID:      "triage-bot",
		Filter: func(_ context.Context, ev events.Event) bool {
			var body map[string]string
			_ = json.Unmarshal(ev.Payload, &body)
			return body["priority"] == "urgent"
		},
		BuildRequest:   assistants.DefaultPromptBuilder("triage-bot", "Classifique o impacto operacional:"),
		PublishReplyTo: "assistant.triage.completed",
	})
	if err != nil {
		panic(err)
	}

	_, _ = bus.Publish(ctx, "ticket.created", map[string]string{
		"ticket_id": "TKT-00412",
		"priority":  "urgent",
		"subject":   "API de pagamentos indisponível",
	})

	select {
	case rep := <-done:
		fmt.Println("Resposta reativa:", rep.Result.Content)
	case <-time.After(2 * time.Second):
		panic("timeout aguardando execução reativa")
	}
}
```

### 3. Equipe de Agentes (`AgentTeam`: Supervisor Paralelo e Maker-Checker com Handoff)

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/ai/assistants"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	provider := ai.NewMockProvider("team").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		sys := req.Messages[0].Text()
		switch {
		case strings.Contains(sys, "MAKER"):
			return ai.ChatResponse{Message: ai.AssistantMessage("Concedo 50% de desconto imediato.")}, nil
		case strings.Contains(sys, "CHECKER"):
			return ai.ChatResponse{
				Message: ai.AssistantMessage(`{"score":35,"approved":false,"feedback":"Alçada máxima é 10%.","violations":["alcada_desconto"]}`),
			}, nil
		default:
			return ai.ChatResponse{Message: ai.AssistantMessage("Diagnóstico concluído pelo especialista.")}, nil
		}
	})

	runner := agents.NewRunner(provider)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "fin", SystemPrompt: "FIN", Active: true})
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "ops", SystemPrompt: "OPS", Active: true})
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "maker", SystemPrompt: "MAKER", Active: true})
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "checker", SystemPrompt: "CHECKER", Active: true})

	team, _ := assistants.NewAgentTeam(runner)
	_ = team.RegisterSpecialist(ctx, assistants.Specialist{ID: "fin", AgentID: "fin", Role: "Financeiro"})
	_ = team.RegisterSpecialist(ctx, assistants.Specialist{ID: "ops", AgentID: "ops", Role: "Operações"})

	// 1. Supervisor distribuindo subtarefas em paralelo
	supRes, err := team.RunSupervisor(ctx, assistants.SupervisorRequest{
		Objective:      "Avaliar saúde da conta Enterprise",
		MaxConcurrency: 2,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Especialistas executados: %d\n", len(supRes.SpecialistResults))

	// 2. Maker-Checker gerando HandoffSummary estruturado após reprovação na política
	mcRes, err := team.RunMakerChecker(ctx, assistants.MakerCheckerRequest{
		MakerAgentID:     "maker",
		CheckerAgentID:   "checker",
		Input:            "Cliente solicitou 50% de desconto na renovação.",
		Policies:         []string{"Desconto máximo sem aprovação diretoria: 10%"},
		MinScore:         80,
		MaxRevisions:     1,
		HandoffOnFailure: true,
		RecommendedQueue: "mesa-comercial",
	})
	if err != nil {
		panic(err)
	}
	if mcRes.Handoff != nil {
		fmt.Printf("Escalonado para fila %s (prioridade %s)\n", mcRes.Handoff.RecommendedQueue, mcRes.Handoff.Priority)
	}
}
```

### 4. Roteamento Econômico por Complexidade (`ComplexityRouter`)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/assistants"
)

func main() {
	fast := ai.NewMockProvider("fast-llm")
	strong := ai.NewMockProvider("strong-llm")

	router, err := assistants.NewComplexityRouter(
		fast,
		strong,
		assistants.WithFastModel("gemini-2.5-flash"),
		assistants.WithStrongModel("gemini-2.5-pro"),
		assistants.WithFallbackToStrong(true),
	)
	if err != nil {
		panic(err)
	}

	// Pergunta curta e direta -> TierFast
	r1, _ := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Qual o horário comercial?")},
	})

	// Pedido analítico com raciocínio profundo -> TierStrong
	r2, _ := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Analise passo a passo a arquitetura e aponte a causa raiz.")},
	})

	fmt.Printf("Chamada 1 -> provider=%s model=%s\n", r1.Provider, r1.Model)
	fmt.Printf("Chamada 2 -> provider=%s model=%s\n", r2.Provider, r2.Model)
}
```

---

## Referência Rápida da API

- **Assistente Agendado (`scheduled.go`):**
  - `NewScheduledAssistant(runner, sched, opts...) (*ScheduledAssistant, error)`
  - `WithNotifyRouter`, `WithStateStore`, `WithScheduledClock`, `WithOnScheduledRun`
  - `Register(ctx, ScheduledRoutine) (string, error)`
  - `RunNow(ctx, routineID) (ScheduledRunReport, error)`
  - `Pause(ctx, routineID)`, `Resume(ctx, routineID)`, `ResetState(ctx, routineID)`, `ListRoutines(ctx)`
  - `NewMemoryStateStore()`, `ContentHashSHA256(content)`
- **Assistente Reativo (`reactive.go`):**
  - `NewEventAssistant(runner, bus, opts...) (*EventAssistant, error)`
  - `Subscribe(ctx, EventTrigger) error`, `Unsubscribe(ctx, triggerID) error`
  - `HandleEvent(ctx, triggerID, ev) (EventExecutionReport, bool, error)`
  - `DefaultPromptBuilder(agentID, instruction)`, `ListTriggers(ctx)`, `Stats()`, `Close()`
- **Equipe de Agentes (`team.go`):**
  - `NewAgentTeam(runner, opts...) (*AgentTeam, error)`
  - `RegisterSpecialist(ctx, Specialist) error`, `ListSpecialists(ctx)`
  - `RunSupervisor(ctx, SupervisorRequest) (SupervisorResult, error)`
  - `RunMakerChecker(ctx, MakerCheckerRequest) (MakerCheckerResult, error)`
- **Roteador por Complexidade (`router.go`):**
  - `NewComplexityRouter(fast, strong, opts...) (*ComplexityRouter, error)`
  - `Classify(ctx, ChatRequest) Classification`, `Chat(ctx, ChatRequest)`, `Stream(ctx, ChatRequest)`, `Stats()`
  - `NewHeuristicClassifier(HeuristicConfig)`, `DefaultHeuristicConfig()`

---

## Testes Offline

```bash
go vet ./...
go test -race -count=1 -v ./...
```

Todos os testes rodam 100% offline usando `ai.MockProvider`, `scheduler.New`, `events.NewBus` e `notify.MemoryChannel`, sem chamadas HTTP externas e sem CGO.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.

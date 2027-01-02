# Módulo `ai/assistants` — Assistentes Proativos, Equipes de Agentes e Roteamento por Complexidade

O módulo `github.com/promovaweb/go-sdk/ai/assistants` (pacote `assistants`) compõe os blocos fundamentais do `go-sdk` (`ai`, `ai/agents`, `core/identity`, `core/tenant`, `runtime/events`, `infra/scheduler` e `infra/notify`) para entregar automações autônomas, colaboração entre múltiplos agentes e otimização automática de custo/qualidade entre modelos.

## Quando usar

Use `ai/assistants` quando sua aplicação precisa:

- Executar agentes periodicamente via cron e **notificar humanos apenas quando o cenário mudar** (*alert-only-on-change*), eliminando alertas repetidos a cada ciclo.
- Reagir em tempo real a eventos de domínio publicados no `runtime/events.Bus` (tickets urgentes, mensagens recebidas no chat, negócios estagnados no CRM, faturas vencidas).
- Coordenar múltiplos especialistas em paralelo sob um agente Supervisor e consolidar uma resposta executiva única.
- Auditar respostas sensíveis com um segundo agente revisor (**Maker-Checker**) antes de enviá-las ao cliente, gerando `HandoffSummary` pronto para `modules/chat` ou `modules/tickets` quando a revisão reprovar a entrega.
- Reduzir gastos de inferência roteando interações simples para modelos rápidos (`TierFast`) e reservando modelos avançados (`TierStrong`) para raciocínio complexo ou uso intenso de ferramentas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/assistants
```

## Arquitetura dos Componentes

### 1. `ScheduledAssistant` (Proativo Agendado)

- Vincula rotinas `ScheduledRoutine` ao `infra/scheduler.Scheduler` com chave isolada `<tenantID>:<routineID>`.
- Calcula o hash SHA-256 normalizado (`ContentHashSHA256`) da saída do agente ou delega a comparação a um `ChangeDetector` customizado.
- Persiste o último estado por `(tenantID, routineID)` em `StateStore` (`MemoryStateStore` pronto para uso, extensível para SQL/KV).
- Quando `Changed == true`, constrói um `notify.Notification` (padrão ou via `NotificationBuilder`) e despacha no `infra/notify.Router`. Opções como `SkipInitialNotify` e `SuppressEmpty` evitam ruído na primeira coleta ou em saídas vazias.

### 2. `EventAssistant` (Reativo a Eventos)

- Inscreve gatilhos `EventTrigger` no `runtime/events.Bus` respeitando o tenant presente em `ctx`.
- Suporta padrões com curingas (`ticket.*`, `chat.message.*`, `billing.*`).
- Avalia `FilterFunc` antes de invocar o LLM, economizando tokens em eventos irrelevantes.
- Converte o `events.Event` em `agents.RunRequest` via `PromptBuilder` (ou `DefaultPromptBuilder`) e opcionalmente publica o resultado estruturado no tópico `PublishReplyTo`.

### 3. `AgentTeam` (Equipes Multiagente)

#### Modo Supervisor + Especialistas (`RunSupervisor`)

1. Resolve os especialistas registrados no tenant (`RegisterSpecialist`).
2. Planeja subtarefas usando `Subtasks` explícitas, um `TaskPlanner` customizado, um agente `SupervisorAgentID` (que responde JSON estruturado) ou broadcast determinístico.
3. Executa todas as subtarefas em goroutines paralelas limitadas por `MaxConcurrency`, somando `ai.Usage` (`CostMicroCents` em `int64`) e coletando citações RAG.
4. Consolida as respostas com `ResultAggregator`, com o próprio `SupervisorAgentID` ou em Markdown estruturado por papel.

#### Modo Maker-Checker (`RunMakerChecker`)

1. O agente `MakerAgentID` produz a versão inicial.
2. O agente `CheckerAgentID` (ou `CheckerEvaluator` customizado) avalia contra `Rubric` e `Policies`, retornando `ReviewEvaluation{Score, Approved, Feedback, Violations}`.
3. Se `Score < MinScore`, o Maker recebe o rascunho anterior, o feedback e as violações para corrigir a resposta, até `MaxRevisions`.
4. Se aprovado, retorna `Approved: true`. Se esgotar as revisões (ou se qualquer agente acionar handoff), monta um `HandoffSummary` completo com `RecommendedQueue`, `Priority`, `PolicyViolations` e `SuggestedInternalNote` pronto para abertura de nota interna ou fila humana em `modules/chat` e `modules/tickets`.

### 4. `ComplexityRouter` (`ai.Provider` e `ai.StreamProvider`)

Implementa `ai.Provider` de forma transparente para `agents.NewRunner(router)`:

- **`TierFast`:** conversas curtas, poucas ferramentas e ausência de raciocínio complexo.
- **`TierStrong`:** histórico acima de `MaxFastMessages`, texto acima de `MaxFastInputChars`, ferramentas acima de `MaxFastTools`, presença de `JSONSchema`, partes multimodais (imagem/áudio) ou palavras-chave analíticas (`ReasoningKeywords`).
- Suporta override explícito por `req.Metadata["complexity_tier"]` (`"fast"` ou `"strong"`), `ClassifierFunc` customizada, `WithFallbackToStrong(true)` e métricas atômicas via `Stats()`.

## Exemplo Integrado: Roteador + Equipe Maker-Checker

```go
router, err := assistants.NewComplexityRouter(
    fastProvider,
    strongProvider,
    assistants.WithFastModel("gpt-4o-mini"),
    assistants.WithStrongModel("gpt-4o"),
    assistants.WithFallbackToStrong(true),
)
if err != nil {
    return err
}

runner := agents.NewRunner(router)
ctx := tenant.MustWithTenant(context.Background(), "empresa-alfa")

_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
    ID:           "maker-suporte",
    SystemPrompt: "Responda dúvidas de cobrança com clareza.",
    Active:       true,
})
_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
    ID:           "checker-compliance",
    SystemPrompt: "Valide conformidade com o CDC e alçadas financeiras.",
    Active:       true,
})

team, err := assistants.NewAgentTeam(runner)
if err != nil {
    return err
}

res, err := team.RunMakerChecker(ctx, assistants.MakerCheckerRequest{
    MakerAgentID:     "maker-suporte",
    CheckerAgentID:   "checker-compliance",
    Input:            "Posso pedir estorno após 5 dias da compra?",
    Rubric:           "Confirmar direito de arrependimento em até 7 dias corridos.",
    MinScore:         85,
    MaxRevisions:     2,
    HandoffOnFailure: true,
    RecommendedQueue: "financeiro-n2",
})
if err != nil {
    return err
}
if !res.Approved && res.Handoff != nil {
    // Encaminhar res.Handoff.SuggestedInternalNote para modules/tickets ou modules/chat
    _ = res.Handoff
}
```

## Isolamento Multi-Tenant e Erros Sentinela

- Toda operação exige `tenant.Require(ctx)` (*fail-closed*).
- Erros principais: `ErrNilRunner`, `ErrNilScheduler`, `ErrNilBus`, `ErrNilProvider`, `ErrInvalidConfig`, `ErrDuplicateRoutine`, `ErrRoutineNotFound`, `ErrDuplicateTrigger`, `ErrTriggerNotFound`, `ErrNoSpecialists`, `ErrQualityThresholdNotMet`.

## Validação Offline

```bash
go vet ./...
go test -race -count=1 -v ./...
```

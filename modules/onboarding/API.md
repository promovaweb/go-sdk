# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/onboarding`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 24 tipo(s), 7 função(ões), 37 método(s), 14 constante(s), 7 variável(is)

## Pacote `onboarding`

```go
import "github.com/promovaweb/go-sdk/modules/onboarding"
```

Package onboarding fornece dois motores complementares para ativação e configuração
guiada em aplicações SaaS, CLIs e portais web, com isolamento multi-tenant fail-closed:

  - Onboarding Dinâmico por Regras (FlowDef / StepDef): checklists de ativação para
    sujeitos polimórficos (user, account, tenant ou custom), combinando etapas
    concluídas ou puladas manualmente com avaliadores automáticos em tempo real
    (RuleEvaluator), visibilidade condicional (StepCondition), pesos ponderados
    (Weight int64) e dispensa de fluxo (DismissFlow).
  - Motor de Setup Wizard Passo a Passo (WizardDef / WizardSession): jornadas
    declarativas com campos tipados (WizardField), validação por etapa (Validator),
    ramificação condicional (NextStep), salvamento de rascunho (SaveDraft),
    navegação bidirecional (SubmitStep / PreviousStep / SkipWizardStep), resumo
    consolidado (GetReviewSummary) e conclusão idempotente (CompleteWizard).

Todas as operações exigem um tenant válido no context.Context via core/tenant,
registram o ator autenticado via core/identity quando disponível e publicam
eventos em runtime/events (onboarding.step.completed, onboarding.flow.completed,
onboarding.wizard.step_submitted e onboarding.wizard.completed).

A persistência inclui MemoryStore (thread-safe em memória) e SQLStore (sobre
*sql.DB, zero CGO, compatível com SQLite/MySQL usando ? e PostgreSQL usando $1
via WithPostgresPlaceholders), acompanhados de Migrations() fs.FS embutido.

### Constantes

- `EventFlowCompleted` = `"onboarding.flow.completed"`: Tópicos de eventos publicados no runtime/events quando WithEventBus está configurado.
- `EventStepCompleted` = `"onboarding.step.completed"`: Tópicos de eventos publicados no runtime/events quando WithEventBus está configurado.
- `EventWizardCompleted` = `"onboarding.wizard.completed"`: Tópicos de eventos publicados no runtime/events quando WithEventBus está configurado.
- `EventWizardStepSubmitted` = `"onboarding.wizard.step_submitted"`: Tópicos de eventos publicados no runtime/events quando WithEventBus está configurado.
- `FieldTypeBoolean` = `"boolean"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeMultiSelect` = `"multiselect"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeNumber` = `"number"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeSecret` = `"secret"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeSelect` = `"select"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeText` = `"text"`: Tipos de campos declarativos comuns em WizardField.
- `FieldTypeTextarea` = `"textarea"`: Tipos de campos declarativos comuns em WizardField.
- `WizardStatusAbandoned` = `"abandoned"`: Estados possíveis de uma WizardSession.
- `WizardStatusCompleted` = `"completed"`: Estados possíveis de uma WizardSession.
- `WizardStatusInProgress` = `"in_progress"`: Estados possíveis de uma WizardSession.

### Variáveis e Erros

- `ErrInvalidInput`: ErrInvalidInput indica entrada obrigatória ausente, inválida ou fora do domínio permitido.
- `ErrNilDB`: ErrNilDB indica que uma instância *sql.DB nula foi passada para NewSQLStore.
- `ErrNoPreviousStep`: ErrNoPreviousStep indica chamada de PreviousStep quando o wizard já está na primeira etapa.
- `ErrNotFound`: ErrNotFound indica que o fluxo, wizard, etapa ou sessão solicitada não existe no tenant atual.
- `ErrStepNotSkippable`: ErrStepNotSkippable indica tentativa de pular etapa obrigatória ou não pulável.
- `ErrWizardIncomplete`: ErrWizardIncomplete indica tentativa de concluir um wizard com etapas obrigatórias pendentes.
- `ErrWizardNotActive`: ErrWizardNotActive indica operação de edição em uma sessão já concluída ou abandonada.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo os scripts SQL
de migração do módulo onboarding em migrations/*.sql.

### Tipos

#### `type FlowDef` (struct)

```go
type FlowDef struct {
	Key         string    `json:"key"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Steps       []StepDef `json:"steps"`
}
```

FlowDef define um fluxo dinâmico de onboarding composto por etapas ordenadas e ponderadas.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Steps` (`[]StepDef`) — tag ``json:"steps"``

#### `type FlowDismissal` (struct)

```go
type FlowDismissal struct {
	TenantID    string    `json:"tenant_id"`
	FlowKey     string    `json:"flow_key"`
	Subject     Subject   `json:"subject"`
	ActorID     string    `json:"actor_id,omitempty"`
	DismissedAt time.Time `json:"dismissed_at"`
}
```

FlowDismissal registra o momento em que o sujeito dispensou visualmente o checklist de um fluxo.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `FlowKey` (`string`) — tag ``json:"flow_key"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `DismissedAt` (`time.Time`) — tag ``json:"dismissed_at"``

#### `type FlowProgress` (struct)

```go
type FlowProgress struct {
	FlowKey             string         `json:"flow_key"`
	Subject             Subject        `json:"subject"`
	Percent             int64          `json:"percent"`
	TotalWeight         int64          `json:"total_weight"`
	CompletedWeight     int64          `json:"completed_weight"`
	CompletedSteps      []StepProgress `json:"completed_steps"`
	PendingSteps        []StepProgress `json:"pending_steps"`
	SkippedSteps        []StepProgress `json:"skipped_steps"`
	NextRecommendedStep *StepProgress  `json:"next_recommended_step,omitempty"`
	IsComplete          bool           `json:"is_complete"`
	DismissedAt         *time.Time     `json:"dismissed_at,omitempty"`
}
```

FlowProgress consolida o cálculo ponderado em tempo real de um fluxo para um sujeito.

**Campos:**

- `FlowKey` (`string`) — tag ``json:"flow_key"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `Percent` (`int64`) — tag ``json:"percent"``
- `TotalWeight` (`int64`) — tag ``json:"total_weight"``
- `CompletedWeight` (`int64`) — tag ``json:"completed_weight"``
- `CompletedSteps` (`[]StepProgress`) — tag ``json:"completed_steps"``
- `PendingSteps` (`[]StepProgress`) — tag ``json:"pending_steps"``
- `SkippedSteps` (`[]StepProgress`) — tag ``json:"skipped_steps"``
- `NextRecommendedStep` (`*StepProgress`) — tag ``json:"next_recommended_step,omitempty"``
- `IsComplete` (`bool`) — tag ``json:"is_complete"``
- `DismissedAt` (`*time.Time`) — tag ``json:"dismissed_at,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu         sync.RWMutex
	stepStates map[string]map[string]StepState
	dismissals map[string]map[string]FlowDismissal
	sessions   map[string]map[string]WizardSession
}
```

MemoryStore é uma implementação thread-safe em memória de Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.

**Métodos:**

```go
func (m *MemoryStore) DeleteStepState(_ context.Context, tenantID, flowKey string, subject Subject, stepKey string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `flowKey string`, `subject Subject`, `stepKey string`
- **Retornos:** `error`

DeleteStepState remove o estado persistido de uma etapa específica no tenant.

```go
func (m *MemoryStore) FindActiveWizardSession(_ context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `wizardKey string`, `subject Subject`
- **Retornos:** `WizardSession`, `error`

FindActiveWizardSession localiza a sessão "in_progress" mais recente para (tenantID, wizardKey, subject).

```go
func (m *MemoryStore) GetFlowDismissal(_ context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `flowKey string`, `subject Subject`
- **Retornos:** `FlowDismissal`, `error`

GetFlowDismissal recupera o registro de dispensa de um fluxo para o sujeito no tenant.

```go
func (m *MemoryStore) GetStepState(_ context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `flowKey string`, `subject Subject`, `stepKey string`
- **Retornos:** `StepState`, `error`

GetStepState recupera o estado persistido de uma etapa específica para o sujeito no tenant.

```go
func (m *MemoryStore) GetWizardSession(_ context.Context, tenantID, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

GetWizardSession recupera uma WizardSession pelo ID dentro do tenant.

```go
func (m *MemoryStore) ListStepStates(_ context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `flowKey string`, `subject Subject`
- **Retornos:** `[]StepState`, `error`

ListStepStates lista todos os estados de etapas de um fluxo para o sujeito no tenant.

```go
func (m *MemoryStore) SaveFlowDismissal(_ context.Context, dismissal FlowDismissal) error
```

- **Parâmetros:** `_ context.Context`, `dismissal FlowDismissal`
- **Retornos:** `error`

SaveFlowDismissal grava o registro de dispensa do fluxo para o sujeito no tenant.

```go
func (m *MemoryStore) SaveStepState(_ context.Context, state StepState) error
```

- **Parâmetros:** `_ context.Context`, `state StepState`
- **Retornos:** `error`

SaveStepState grava ou atualiza o estado de uma etapa de onboarding no tenant.

```go
func (m *MemoryStore) SaveWizardSession(_ context.Context, session WizardSession) error
```

- **Parâmetros:** `_ context.Context`, `session WizardSession`
- **Retornos:** `error`

SaveWizardSession grava ou atualiza uma sessão de Setup Wizard no tenant.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o Service de onboarding.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock substitui o relógio padrão (time.Now) para testes determinísticos.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus configura o barramento runtime/events para publicação de eventos de progresso e conclusão.

#### `type RuleEvaluator` (named)

```go
type RuleEvaluator func(ctx context.Context, subject Subject, attrs map[string]any) (bool, error)
```

RuleEvaluator avalia dinamicamente em tempo real se uma etapa foi cumprida pelo estado atual do sistema.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB sem CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore a partir de um *sql.DB aberto.

**Métodos:**

```go
func (s *SQLStore) DeleteStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `flowKey string`, `subject Subject`, `stepKey string`
- **Retornos:** `error`

DeleteStepState remove o estado de uma etapa da tabela onboarding_step_states.

```go
func (s *SQLStore) FindActiveWizardSession(ctx context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `wizardKey string`, `subject Subject`
- **Retornos:** `WizardSession`, `error`

FindActiveWizardSession localiza a sessão "in_progress" mais recente para o sujeito em onboarding_wizard_sessions.

```go
func (s *SQLStore) GetFlowDismissal(ctx context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `flowKey string`, `subject Subject`
- **Retornos:** `FlowDismissal`, `error`

GetFlowDismissal consulta a dispensa de um fluxo em onboarding_flow_dismissals.

```go
func (s *SQLStore) GetStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `flowKey string`, `subject Subject`, `stepKey string`
- **Retornos:** `StepState`, `error`

GetStepState consulta o estado de uma etapa específica na tabela onboarding_step_states.

```go
func (s *SQLStore) GetWizardSession(ctx context.Context, tenantID, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

GetWizardSession consulta uma WizardSession pelo ID dentro do tenant em onboarding_wizard_sessions.

```go
func (s *SQLStore) ListStepStates(ctx context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `flowKey string`, `subject Subject`
- **Retornos:** `[]StepState`, `error`

ListStepStates lista os estados de etapas de um fluxo e sujeito na tabela onboarding_step_states.

```go
func (s *SQLStore) SaveFlowDismissal(ctx context.Context, dismissal FlowDismissal) error
```

- **Parâmetros:** `ctx context.Context`, `dismissal FlowDismissal`
- **Retornos:** `error`

SaveFlowDismissal grava ou atualiza a dispensa do fluxo em onboarding_flow_dismissals.

```go
func (s *SQLStore) SaveStepState(ctx context.Context, state StepState) error
```

- **Parâmetros:** `ctx context.Context`, `state StepState`
- **Retornos:** `error`

SaveStepState persiste ou atualiza o estado de uma etapa na tabela onboarding_step_states.

```go
func (s *SQLStore) SaveWizardSession(ctx context.Context, session WizardSession) error
```

- **Parâmetros:** `ctx context.Context`, `session WizardSession`
- **Retornos:** `error`

SaveWizardSession grava ou atualiza uma sessão de Setup Wizard em onboarding_wizard_sessions.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento de SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders reescreve placeholders "?" para "$1, $2, ..."
para compatibilidade com PostgreSQL e drivers compatíveis.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	bus   *events.Bus
	clock func() time.Time

	mu      sync.RWMutex
	flows   map[string]FlowDef
	wizards map[string]WizardDef

	completeMu sync.Mutex
}
```

Service coordena fluxos dinâmicos de onboarding e sessões de Setup Wizard com isolamento multi-tenant.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria uma nova instância de Service sobre a Store informada.

**Métodos:**

```go
func (s *Service) CompleteStep(ctx context.Context, flowKey string, subject Subject, stepKey string, metadata ...map[string]any) error
```

- **Parâmetros:** `ctx context.Context`, `flowKey string`, `subject Subject`, `stepKey string`, `metadata ...map[string]any`
- **Retornos:** `error`

CompleteStep marca manualmente uma etapa de onboarding como concluída para o sujeito no tenant atual,
emitindo onboarding.step.completed e, caso o fluxo atinja conclusão pela primeira vez, onboarding.flow.completed.

```go
func (s *Service) CompleteWizard(ctx context.Context, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

CompleteWizard finaliza o Setup Wizard de forma estritamente idempotente:
se a sessão já estiver com Status == "completed", retorna a sessão existente sem executar
OnComplete novamente nem reemitir onboarding.wizard.completed.

```go
func (s *Service) DismissFlow(ctx context.Context, flowKey string, subject Subject) error
```

- **Parâmetros:** `ctx context.Context`, `flowKey string`, `subject Subject`
- **Retornos:** `error`

DismissFlow registra que o sujeito ocultou/dispensou o checklist de um fluxo no tenant atual.

```go
func (s *Service) GetFlowDef(flowKey string) (FlowDef, error)
```

- **Parâmetros:** `flowKey string`
- **Retornos:** `FlowDef`, `error`

GetFlowDef retorna a definição registrada de um fluxo pelo flowKey.

```go
func (s *Service) GetProgress(ctx context.Context, flowKey string, subject Subject, attrs map[string]any) (FlowProgress, error)
```

- **Parâmetros:** `ctx context.Context`, `flowKey string`, `subject Subject`, `attrs map[string]any`
- **Retornos:** `FlowProgress`, `error`

GetProgress calcula o progresso ponderado (Percent 0..100 em int64) do fluxo em tempo real,
combinando etapas concluídas manualmente com avaliadores RuleEvaluator e filtrando etapas por Condition.
Quando um RuleEvaluator detecta conclusão inédita, persiste o estado e publica os eventos correspondentes.

```go
func (s *Service) GetReviewSummary(ctx context.Context, sessionID string) (WizardReviewSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `WizardReviewSummary`, `error`

GetReviewSummary monta o resumo consolidado das etapas ativas no caminho percorrido pelo usuário
e de todas as respostas acumuladas antes de finalizar o Setup Wizard.

```go
func (s *Service) GetWizard(ctx context.Context, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

GetWizard recupera uma WizardSession pelo ID dentro do tenant atual.

```go
func (s *Service) GetWizardDef(wizardKey string) (WizardDef, error)
```

- **Parâmetros:** `wizardKey string`
- **Retornos:** `WizardDef`, `error`

GetWizardDef retorna a definição registrada de um Setup Wizard pelo wizardKey.

```go
func (s *Service) PreviousStep(ctx context.Context, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

PreviousStep retorna o wizard para a etapa anteriormente visitada na sessão atual (respeitando
ramificações condicionais percorridas). Se já estiver na primeira etapa, retorna ErrNoPreviousStep.

```go
func (s *Service) RegisterFlow(def FlowDef) error
```

- **Parâmetros:** `def FlowDef`
- **Retornos:** `error`

RegisterFlow valida e registra um FlowDef no Service.
Etapas com Weight <= 0 recebem peso padrão 1 e a lista de etapas é ordenada por Order crescente.

```go
func (s *Service) RegisterWizard(def WizardDef) error
```

- **Parâmetros:** `def WizardDef`
- **Retornos:** `error`

RegisterWizard valida e registra um WizardDef no Service.

```go
func (s *Service) ResetStep(ctx context.Context, flowKey string, subject Subject, stepKey string) error
```

- **Parâmetros:** `ctx context.Context`, `flowKey string`, `subject Subject`, `stepKey string`
- **Retornos:** `error`

ResetStep remove o estado manual (completed/skipped) de uma etapa para o sujeito no tenant atual.

```go
func (s *Service) SaveDraft(ctx context.Context, sessionID string, draftAnswers map[string]any) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `draftAnswers map[string]any`
- **Retornos:** `WizardSession`, `error`

SaveDraft persiste respostas parciais (rascunho) na WizardSession em andamento sem avançar de etapa
nem exigir validação completa, permitindo retomar de onde o usuário parou.

```go
func (s *Service) SkipStep(ctx context.Context, flowKey string, subject Subject, stepKey string, metadata ...map[string]any) error
```

- **Parâmetros:** `ctx context.Context`, `flowKey string`, `subject Subject`, `stepKey string`, `metadata ...map[string]any`
- **Retornos:** `error`

SkipStep marca uma etapa não obrigatória (Required == false) como pulada para o sujeito no tenant atual.
Se a etapa for Required == true, retorna ErrStepNotSkippable.

```go
func (s *Service) SkipWizardStep(ctx context.Context, sessionID string) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `WizardSession`, `error`

SkipWizardStep pula a etapa atual quando ela é marcada como Skippable == true
e avança para a próxima etapa (respeitando NextStep se definido).

```go
func (s *Service) StartWizard(ctx context.Context, wizardKey string, subject Subject, initialAnswers ...map[string]any) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `wizardKey string`, `subject Subject`, `initialAnswers ...map[string]any`
- **Retornos:** `WizardSession`, `error`

StartWizard inicia uma nova sessão de Setup Wizard para o sujeito no tenant atual,
ou retoma automaticamente uma sessão "in_progress" existente para o mesmo (tenant, wizardKey, subject).

```go
func (s *Service) SubmitStep(ctx context.Context, sessionID string, stepAnswers map[string]any) (WizardSession, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `stepAnswers map[string]any`
- **Retornos:** `WizardSession`, `error`

SubmitStep valida os campos obrigatórios e o Validator da etapa atual, grava as respostas,
marca a etapa como concluída, resolve a próxima etapa (incluindo ramificação condicional via NextStep)
e publica onboarding.wizard.step_submitted.

#### `type StepCondition` (named)

```go
type StepCondition func(subject Subject, attrs map[string]any) bool
```

StepCondition determina se uma etapa é aplicável ao sujeito com base em seus atributos (ex.: plano, perfil).

#### `type StepDef` (struct)

```go
type StepDef struct {
	Key         string        `json:"key"`
	Title       string        `json:"title"`
	Description string        `json:"description,omitempty"`
	Group       string        `json:"group,omitempty"`
	Weight      int64         `json:"weight"`
	Required    bool          `json:"required"`
	Order       int           `json:"order"`
	ActionURL   string        `json:"action_url,omitempty"`
	Condition   StepCondition `json:"-"`
	Evaluator   RuleEvaluator `json:"-"`
}
```

StepDef define declarativamente uma etapa dentro de um FlowDef.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Group` (`string`) — tag ``json:"group,omitempty"``
- `Weight` (`int64`) — tag ``json:"weight"``
- `Required` (`bool`) — tag ``json:"required"``
- `Order` (`int`) — tag ``json:"order"``
- `ActionURL` (`string`) — tag ``json:"action_url,omitempty"``
- `Condition` (`StepCondition`) — tag ``json:"-"``
- `Evaluator` (`RuleEvaluator`) — tag ``json:"-"``

#### `type StepProgress` (struct)

```go
type StepProgress struct {
	Key          string     `json:"key"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	Group        string     `json:"group,omitempty"`
	Weight       int64      `json:"weight"`
	Required     bool       `json:"required"`
	Order        int        `json:"order"`
	ActionURL    string     `json:"action_url,omitempty"`
	Status       StepStatus `json:"status"`
	CompletedVia string     `json:"completed_via,omitempty"` // "manual", "rule"
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
}
```

StepProgress descreve o progresso calculado de uma etapa aplicável dentro de FlowProgress.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Group` (`string`) — tag ``json:"group,omitempty"``
- `Weight` (`int64`) — tag ``json:"weight"``
- `Required` (`bool`) — tag ``json:"required"``
- `Order` (`int`) — tag ``json:"order"``
- `ActionURL` (`string`) — tag ``json:"action_url,omitempty"``
- `Status` (`StepStatus`) — tag ``json:"status"``
- `CompletedVia` (`string`) — tag ``json:"completed_via,omitempty"``: "manual", "rule"
- `UpdatedAt` (`*time.Time`) — tag ``json:"updated_at,omitempty"``

#### `type StepState` (struct)

```go
type StepState struct {
	TenantID  string         `json:"tenant_id"`
	FlowKey   string         `json:"flow_key"`
	Subject   Subject        `json:"subject"`
	StepKey   string         `json:"step_key"`
	Status    StepStatus     `json:"status"`
	ActorID   string         `json:"actor_id,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	UpdatedAt time.Time      `json:"updated_at"`
}
```

StepState armazena o estado persistido de uma etapa acionada manualmente para um sujeito.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `FlowKey` (`string`) — tag ``json:"flow_key"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `StepKey` (`string`) — tag ``json:"step_key"``
- `Status` (`StepStatus`) — tag ``json:"status"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Metadata` (`map[string]any`) — tag ``json:"metadata,omitempty"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type StepStatus` (named)

```go
type StepStatus string
```

StepStatus representa o estado atual de uma etapa de onboarding.

#### `type Store` (interface)

```go
type Store interface {
	SaveStepState(ctx context.Context, state StepState) error
	GetStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error)
	ListStepStates(ctx context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error)
	DeleteStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) error

	SaveFlowDismissal(ctx context.Context, dismissal FlowDismissal) error
	GetFlowDismissal(ctx context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error)

	SaveWizardSession(ctx context.Context, session WizardSession) error
	GetWizardSession(ctx context.Context, tenantID, sessionID string) (WizardSession, error)
	FindActiveWizardSession(ctx context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error)
}
```

Store define o contrato de persistência multi-tenant do módulo onboarding.

**Métodos da interface:**

- `SaveStepState` (`func(ctx context.Context, state StepState) error`)
- `GetStepState` (`func(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error)`)
- `ListStepStates` (`func(ctx context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error)`)
- `DeleteStepState` (`func(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) error`)
- `SaveFlowDismissal` (`func(ctx context.Context, dismissal FlowDismissal) error`)
- `GetFlowDismissal` (`func(ctx context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error)`)
- `SaveWizardSession` (`func(ctx context.Context, session WizardSession) error`)
- `GetWizardSession` (`func(ctx context.Context, tenantID, sessionID string) (WizardSession, error)`)
- `FindActiveWizardSession` (`func(ctx context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error)`)

#### `type Subject` (struct)

```go
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}
```

Subject identifica polimorficamente quem realiza o onboarding ou setup wizard.

**Campos:**

- `Kind` (`SubjectKind`) — tag ``json:"kind"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (s Subject) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o Subject possui Kind válido e ID preenchido.

#### `type SubjectKind` (named)

```go
type SubjectKind string
```

SubjectKind classifica a entidade alvo do onboarding ou setup wizard.

**Métodos:**

```go
func (k SubjectKind) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o tipo de sujeito pertence ao domínio suportado.

#### `type WizardDef` (struct)

```go
type WizardDef struct {
	Key         string                                                 `json:"key"`
	Title       string                                                 `json:"title"`
	Description string                                                 `json:"description,omitempty"`
	Steps       []WizardStepDef                                        `json:"steps"`
	OnComplete  func(ctx context.Context, session WizardSession) error `json:"-"`
}
```

WizardDef define um Setup Wizard completo com suas etapas e callback idempotente de conclusão.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Steps` (`[]WizardStepDef`) — tag ``json:"steps"``
- `OnComplete` (`func(ctx context.Context, session WizardSession) error`) — tag ``json:"-"``

#### `type WizardField` (struct)

```go
type WizardField struct {
	Key          string              `json:"key"`
	Label        string              `json:"label"`
	Type         string              `json:"type"`
	Required     bool                `json:"required"`
	Placeholder  string              `json:"placeholder,omitempty"`
	HelpText     string              `json:"help_text,omitempty"`
	DefaultValue any                 `json:"default_value,omitempty"`
	Options      []WizardFieldOption `json:"options,omitempty"`
}
```

WizardField descreve um campo tipado de coleta de dados dentro de uma etapa do Setup Wizard.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Label` (`string`) — tag ``json:"label"``
- `Type` (`string`) — tag ``json:"type"``
- `Required` (`bool`) — tag ``json:"required"``
- `Placeholder` (`string`) — tag ``json:"placeholder,omitempty"``
- `HelpText` (`string`) — tag ``json:"help_text,omitempty"``
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``
- `Options` (`[]WizardFieldOption`) — tag ``json:"options,omitempty"``

#### `type WizardFieldOption` (struct)

```go
type WizardFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
```

WizardFieldOption descreve uma opção selecionável em um WizardField do tipo select ou multiselect.

**Campos:**

- `Value` (`string`) — tag ``json:"value"``
- `Label` (`string`) — tag ``json:"label"``

#### `type WizardReviewStep` (struct)

```go
type WizardReviewStep struct {
	StepKey     string         `json:"step_key"`
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	Status      string         `json:"status"` // "completed", "skipped", "pending"
	Answers     map[string]any `json:"answers"`
}
```

WizardReviewStep agrupa os dados preenchidos de uma etapa na tela de revisão final do Wizard.

**Campos:**

- `StepKey` (`string`) — tag ``json:"step_key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Status` (`string`) — tag ``json:"status"``: "completed", "skipped", "pending"
- `Answers` (`map[string]any`) — tag ``json:"answers"``

#### `type WizardReviewSummary` (struct)

```go
type WizardReviewSummary struct {
	SessionID      string             `json:"session_id"`
	WizardKey      string             `json:"wizard_key"`
	WizardTitle    string             `json:"wizard_title"`
	Subject        Subject            `json:"subject"`
	Status         string             `json:"status"`
	CurrentStepKey string             `json:"current_step_key"`
	CanComplete    bool               `json:"can_complete"`
	Steps          []WizardReviewStep `json:"steps"`
	AllAnswers     map[string]any     `json:"all_answers"`
}
```

WizardReviewSummary consolida o estado de todas as etapas percorridas antes de CompleteWizard.

**Campos:**

- `SessionID` (`string`) — tag ``json:"session_id"``
- `WizardKey` (`string`) — tag ``json:"wizard_key"``
- `WizardTitle` (`string`) — tag ``json:"wizard_title"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `Status` (`string`) — tag ``json:"status"``
- `CurrentStepKey` (`string`) — tag ``json:"current_step_key"``
- `CanComplete` (`bool`) — tag ``json:"can_complete"``
- `Steps` (`[]WizardReviewStep`) — tag ``json:"steps"``
- `AllAnswers` (`map[string]any`) — tag ``json:"all_answers"``

#### `type WizardSession` (struct)

```go
type WizardSession struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	WizardKey      string         `json:"wizard_key"`
	Subject        Subject        `json:"subject"`
	CurrentStepKey string         `json:"current_step_key"`
	CompletedSteps []string       `json:"completed_steps"`
	SkippedSteps   []string       `json:"skipped_steps"`
	Answers        map[string]any `json:"answers"`
	Status         string         `json:"status"`
	StartedAt      time.Time      `json:"started_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	CompletedAt    *time.Time     `json:"completed_at,omitempty"`
}
```

WizardSession representa a execução persistente de um Setup Wizard por um sujeito no tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WizardKey` (`string`) — tag ``json:"wizard_key"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `CurrentStepKey` (`string`) — tag ``json:"current_step_key"``
- `CompletedSteps` (`[]string`) — tag ``json:"completed_steps"``
- `SkippedSteps` (`[]string`) — tag ``json:"skipped_steps"``
- `Answers` (`map[string]any`) — tag ``json:"answers"``
- `Status` (`string`) — tag ``json:"status"``
- `StartedAt` (`time.Time`) — tag ``json:"started_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``
- `CompletedAt` (`*time.Time`) — tag ``json:"completed_at,omitempty"``

#### `type WizardStepDef` (struct)

```go
type WizardStepDef struct {
	Key         string                                                                  `json:"key"`
	Title       string                                                                  `json:"title"`
	Description string                                                                  `json:"description,omitempty"`
	Fields      []WizardField                                                           `json:"fields,omitempty"`
	Skippable   bool                                                                    `json:"skippable"`
	Validator   func(ctx context.Context, stepAnswers, allAnswers map[string]any) error `json:"-"`
	NextStep    func(allAnswers map[string]any) string                                  `json:"-"`
}
```

WizardStepDef define uma etapa do Setup Wizard com campos, validação e ramificação condicional.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Fields` (`[]WizardField`) — tag ``json:"fields,omitempty"``
- `Skippable` (`bool`) — tag ``json:"skippable"``
- `Validator` (`func(ctx context.Context, stepAnswers, allAnswers map[string]any) error`) — tag ``json:"-"``
- `NextStep` (`func(allAnswers map[string]any) string`) — tag ``json:"-"``


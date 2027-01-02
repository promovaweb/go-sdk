# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/prompts`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 17 tipo(s), 7 função(ões), 59 método(s), 0 constante(s), 6 variável(is)

## Pacote `prompts`

```go
import "github.com/promovaweb/go-sdk/ai/prompts"
```

Package prompts implementa gerenciamento de templates de prompt versionados,
experimentos A/B determinísticos, playbooks operacionais (SOPs) sob demanda e
personas por canal para agentes de IA multi-tenant.

Todas as operações de Service são fail-closed em relação ao tenant através de
core/tenant.Require(ctx). Quando um ator autenticado está presente em
core/identity, ele é registrado automaticamente em CreatedBy nas novas versões.

### Variáveis e Erros

- `ErrAlreadyExists`: Erros sentinela do pacote prompts.
- `ErrInvalidInput`: Erros sentinela do pacote prompts.
- `ErrMissingVariable`: Erros sentinela do pacote prompts.
- `ErrNilDB`: Erros sentinela do pacote prompts.
- `ErrNoPublishedVersion`: Erros sentinela do pacote prompts.
- `ErrNotFound`: Erros sentinela do pacote prompts.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
das tabelas ai_prompt_templates, ai_prompt_versions, ai_prompt_experiments,
ai_playbooks e ai_personas.

### Tipos

#### `type ChannelRule` (struct)

```go
type ChannelRule struct {
	Channel     string   `json:"channel"`
	MaxChars    int      `json:"max_chars,omitempty"`
	Tone        string   `json:"tone,omitempty"`
	FormatHints []string `json:"format_hints,omitempty"`
}
```

ChannelRule define restrições e formatação específicas de um canal.

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``
- `MaxChars` (`int`) — tag ``json:"max_chars,omitempty"``
- `Tone` (`string`) — tag ``json:"tone,omitempty"``
- `FormatHints` (`[]string`) — tag ``json:"format_hints,omitempty"``

#### `type Experiment` (struct)

```go
type Experiment struct {
	ID         string              `json:"id"`
	TenantID   string              `json:"tenant_id"`
	TemplateID string              `json:"template_id"`
	Name       string              `json:"name"`
	Active     bool                `json:"active"`
	Variants   []ExperimentVariant `json:"variants"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}
```

Experiment distribui tráfego entre versões publicadas de um template.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TemplateID` (`string`) — tag ``json:"template_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Active` (`bool`) — tag ``json:"active"``
- `Variants` (`[]ExperimentVariant`) — tag ``json:"variants"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type ExperimentVariant` (struct)

```go
type ExperimentVariant struct {
	Version int    `json:"version"`
	Weight  int    `json:"weight"`
	Label   string `json:"label,omitempty"`
}
```

ExperimentVariant define uma variante em um experimento A/B ou canary.

**Campos:**

- `Version` (`int`) — tag ``json:"version"``
- `Weight` (`int`) — tag ``json:"weight"``
- `Label` (`string`) — tag ``json:"label,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu          sync.RWMutex
	templates   map[string]map[string]PromptTemplate
	tplBySlug   map[string]map[string]string
	versions    map[string]map[string]map[int]PromptVersion
	experiments map[string]map[string]Experiment
	playbooks   map[string]map[string]Playbook
	personas    map[string]map[string]Persona
}
```

MemoryStore implementa Store em memória com proteção por sync.RWMutex e
isolamento estrito por TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.

**Métodos:**

```go
func (m *MemoryStore) CreateTemplate(_ context.Context, tpl PromptTemplate) error
```

- **Parâmetros:** `_ context.Context`, `tpl PromptTemplate`
- **Retornos:** `error`

```go
func (m *MemoryStore) CreateVersion(_ context.Context, ver PromptVersion) error
```

- **Parâmetros:** `_ context.Context`, `ver PromptVersion`
- **Retornos:** `error`

```go
func (m *MemoryStore) DeleteExperiment(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetActiveExperiment(_ context.Context, tenantID, templateID string) (Experiment, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `templateID string`
- **Retornos:** `Experiment`, `error`

```go
func (m *MemoryStore) GetExperiment(_ context.Context, tenantID, id string) (Experiment, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Experiment`, `error`

```go
func (m *MemoryStore) GetPersona(_ context.Context, tenantID, id string) (Persona, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Persona`, `error`

```go
func (m *MemoryStore) GetPlaybook(_ context.Context, tenantID, id string) (Playbook, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Playbook`, `error`

```go
func (m *MemoryStore) GetTemplate(_ context.Context, tenantID, id string) (PromptTemplate, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `PromptTemplate`, `error`

```go
func (m *MemoryStore) GetTemplateBySlug(_ context.Context, tenantID, slug string) (PromptTemplate, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `PromptTemplate`, `error`

```go
func (m *MemoryStore) GetVersion(_ context.Context, tenantID, templateID string, version int) (PromptVersion, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `templateID string`, `version int`
- **Retornos:** `PromptVersion`, `error`

```go
func (m *MemoryStore) ListPersonas(_ context.Context, tenantID string) ([]Persona, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Persona`, `error`

```go
func (m *MemoryStore) ListPlaybooks(_ context.Context, tenantID string) ([]Playbook, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Playbook`, `error`

```go
func (m *MemoryStore) ListTemplates(_ context.Context, tenantID string) ([]PromptTemplate, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]PromptTemplate`, `error`

```go
func (m *MemoryStore) ListVersions(_ context.Context, tenantID, templateID string) ([]PromptVersion, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `templateID string`
- **Retornos:** `[]PromptVersion`, `error`

```go
func (m *MemoryStore) SaveExperiment(_ context.Context, exp Experiment) error
```

- **Parâmetros:** `_ context.Context`, `exp Experiment`
- **Retornos:** `error`

```go
func (m *MemoryStore) SavePersona(_ context.Context, p Persona) error
```

- **Parâmetros:** `_ context.Context`, `p Persona`
- **Retornos:** `error`

```go
func (m *MemoryStore) SavePlaybook(_ context.Context, pb Playbook) error
```

- **Parâmetros:** `_ context.Context`, `pb Playbook`
- **Retornos:** `error`

```go
func (m *MemoryStore) UpdateTemplate(_ context.Context, tpl PromptTemplate) error
```

- **Parâmetros:** `_ context.Context`, `tpl PromptTemplate`
- **Retornos:** `error`

```go
func (m *MemoryStore) UpdateVersion(_ context.Context, ver PromptVersion) error
```

- **Parâmetros:** `_ context.Context`, `ver PromptVersion`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o Service.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock substitui o relógio utilizado pelo Service.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator substitui o gerador de IDs utilizado pelo Service.

#### `type Persona` (struct)

```go
type Persona struct {
	ID               string                 `json:"id"`
	TenantID         string                 `json:"tenant_id"`
	Slug             string                 `json:"slug"`
	Name             string                 `json:"name"`
	Voice            string                 `json:"voice,omitempty"`
	Language         string                 `json:"language,omitempty"`
	Tone             string                 `json:"tone,omitempty"`
	Guidelines       []string               `json:"guidelines,omitempty"`
	ForbiddenPhrases []string               `json:"forbidden_phrases,omitempty"`
	ChannelRules     map[string]ChannelRule `json:"channel_rules,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}
```

Persona define voz, idioma, tom e regras por canal de um agente.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Name` (`string`) — tag ``json:"name"``
- `Voice` (`string`) — tag ``json:"voice,omitempty"``
- `Language` (`string`) — tag ``json:"language,omitempty"``
- `Tone` (`string`) — tag ``json:"tone,omitempty"``
- `Guidelines` (`[]string`) — tag ``json:"guidelines,omitempty"``
- `ForbiddenPhrases` (`[]string`) — tag ``json:"forbidden_phrases,omitempty"``
- `ChannelRules` (`map[string]ChannelRule`) — tag ``json:"channel_rules,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type Playbook` (struct)

```go
type Playbook struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenant_id"`
	Slug            string         `json:"slug"`
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	Triggers        []string       `json:"triggers,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	Steps           []PlaybookStep `json:"steps,omitempty"`
	EscalationRules []string       `json:"escalation_rules,omitempty"`
	Active          bool           `json:"active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}
```

Playbook representa um procedimento operacional padrão injetado sob demanda.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Triggers` (`[]string`) — tag ``json:"triggers,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Steps` (`[]PlaybookStep`) — tag ``json:"steps,omitempty"``
- `EscalationRules` (`[]string`) — tag ``json:"escalation_rules,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type PlaybookStep` (struct)

```go
type PlaybookStep struct {
	Order       int    `json:"order"`
	Title       string `json:"title"`
	Instruction string `json:"instruction"`
	ToolHint    string `json:"tool_hint,omitempty"`
}
```

PlaybookStep representa um passo ordenado de um Playbook (SOP).

**Campos:**

- `Order` (`int`) — tag ``json:"order"``
- `Title` (`string`) — tag ``json:"title"``
- `Instruction` (`string`) — tag ``json:"instruction"``
- `ToolHint` (`string`) — tag ``json:"tool_hint,omitempty"``

#### `type PromptTemplate` (struct)

```go
type PromptTemplate struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	ActiveVersion int       `json:"active_version,omitempty"`
	Tags          []string  `json:"tags,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
```

PromptTemplate representa a identidade lógica de um template de prompt.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `ActiveVersion` (`int`) — tag ``json:"active_version,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type PromptVersion` (struct)

```go
type PromptVersion struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	TemplateID  string         `json:"template_id"`
	Version     int            `json:"version"`
	Status      VersionStatus  `json:"status"`
	Body        string         `json:"body"`
	Variables   []VariableSpec `json:"variables,omitempty"`
	Changelog   string         `json:"changelog,omitempty"`
	CreatedBy   string         `json:"created_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
}
```

PromptVersion representa uma versão imutável de um PromptTemplate.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TemplateID` (`string`) — tag ``json:"template_id"``
- `Version` (`int`) — tag ``json:"version"``
- `Status` (`VersionStatus`) — tag ``json:"status"``
- `Body` (`string`) — tag ``json:"body"``
- `Variables` (`[]VariableSpec`) — tag ``json:"variables,omitempty"``
- `Changelog` (`string`) — tag ``json:"changelog,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `PublishedAt` (`*time.Time`) — tag ``json:"published_at,omitempty"``

#### `type RenderResult` (struct)

```go
type RenderResult struct {
	Slug         string `json:"slug"`
	Version      int    `json:"version"`
	VariantLabel string `json:"variant_label,omitempty"`
	ExperimentID string `json:"experiment_id,omitempty"`
	Rendered     string `json:"rendered"`
}
```

RenderResult contém o resultado da renderização de um prompt.

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``
- `Version` (`int`) — tag ``json:"version"``
- `VariantLabel` (`string`) — tag ``json:"variant_label,omitempty"``
- `ExperimentID` (`string`) — tag ``json:"experiment_id,omitempty"``
- `Rendered` (`string`) — tag ``json:"rendered"``

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB (zero CGO), compatível com SQLite,
MySQL (?) e PostgreSQL ($1).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore sobre um *sql.DB existente.

**Métodos:**

```go
func (s *SQLStore) CreateTemplate(ctx context.Context, tpl PromptTemplate) error
```

- **Parâmetros:** `ctx context.Context`, `tpl PromptTemplate`
- **Retornos:** `error`

```go
func (s *SQLStore) CreateVersion(ctx context.Context, ver PromptVersion) error
```

- **Parâmetros:** `ctx context.Context`, `ver PromptVersion`
- **Retornos:** `error`

```go
func (s *SQLStore) DeleteExperiment(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (s *SQLStore) GetActiveExperiment(ctx context.Context, tenantID, templateID string) (Experiment, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `templateID string`
- **Retornos:** `Experiment`, `error`

```go
func (s *SQLStore) GetExperiment(ctx context.Context, tenantID, id string) (Experiment, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Experiment`, `error`

```go
func (s *SQLStore) GetPersona(ctx context.Context, tenantID, id string) (Persona, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Persona`, `error`

```go
func (s *SQLStore) GetPlaybook(ctx context.Context, tenantID, id string) (Playbook, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Playbook`, `error`

```go
func (s *SQLStore) GetTemplate(ctx context.Context, tenantID, id string) (PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `PromptTemplate`, `error`

```go
func (s *SQLStore) GetTemplateBySlug(ctx context.Context, tenantID, slug string) (PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `PromptTemplate`, `error`

```go
func (s *SQLStore) GetVersion(ctx context.Context, tenantID, templateID string, version int) (PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `templateID string`, `version int`
- **Retornos:** `PromptVersion`, `error`

```go
func (s *SQLStore) ListPersonas(ctx context.Context, tenantID string) ([]Persona, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Persona`, `error`

```go
func (s *SQLStore) ListPlaybooks(ctx context.Context, tenantID string) ([]Playbook, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Playbook`, `error`

```go
func (s *SQLStore) ListTemplates(ctx context.Context, tenantID string) ([]PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]PromptTemplate`, `error`

```go
func (s *SQLStore) ListVersions(ctx context.Context, tenantID, templateID string) ([]PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `templateID string`
- **Retornos:** `[]PromptVersion`, `error`

```go
func (s *SQLStore) SaveExperiment(ctx context.Context, exp Experiment) error
```

- **Parâmetros:** `ctx context.Context`, `exp Experiment`
- **Retornos:** `error`

```go
func (s *SQLStore) SavePersona(ctx context.Context, p Persona) error
```

- **Parâmetros:** `ctx context.Context`, `p Persona`
- **Retornos:** `error`

```go
func (s *SQLStore) SavePlaybook(ctx context.Context, pb Playbook) error
```

- **Parâmetros:** `ctx context.Context`, `pb Playbook`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateTemplate(ctx context.Context, tpl PromptTemplate) error
```

- **Parâmetros:** `ctx context.Context`, `tpl PromptTemplate`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateVersion(ctx context.Context, ver PromptVersion) error
```

- **Parâmetros:** `ctx context.Context`, `ver PromptVersion`
- **Retornos:** `error`

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento do SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders alterna os placeholders SQL de "?" para "$1, $2, ...".

#### `type Service` (struct)

```go
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}
```

Service orquestra templates versionados, experimentos A/B, playbooks e
personas com isolamento multi-tenant fail-closed.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um Service sobre a Store informada.

**Métodos:**

```go
func (s *Service) ArchiveVersion(ctx context.Context, templateID string, version int) (PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `version int`
- **Retornos:** `PromptVersion`, `error`

ArchiveVersion arquiva uma versão do template.

```go
func (s *Service) ComposeSystemPrompt(
	ctx context.Context,
	promptSlug, personaID, channel string,
	vars map[string]string,
	subjectKey string,
	playbooks []Playbook,
) (RenderResult, error)
```

- **Parâmetros:** `ctx context.Context`, `promptSlug string`, `personaID string`, `channel string`, `vars map[string]string`, `subjectKey string`, `playbooks []Playbook`
- **Retornos:** `RenderResult`, `error`

ComposeSystemPrompt combina o prompt renderizado, as regras da Persona e do
canal selecionado, além dos Playbooks informados em um system prompt estruturado.

```go
func (s *Service) CreateTemplate(ctx context.Context, tpl PromptTemplate) (PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `tpl PromptTemplate`
- **Retornos:** `PromptTemplate`, `error`

CreateTemplate cria um novo PromptTemplate no tenant do contexto.

```go
func (s *Service) CreateVersion(ctx context.Context, templateID string, ver PromptVersion) (PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `ver PromptVersion`
- **Retornos:** `PromptVersion`, `error`

CreateVersion cria uma nova versão em draft auto-incrementando Version por template.

```go
func (s *Service) DeleteExperiment(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteExperiment remove um experimento pelo ID no tenant do contexto.

```go
func (s *Service) GetExperiment(ctx context.Context, id string) (Experiment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Experiment`, `error`

GetExperiment busca um experimento pelo ID no tenant do contexto.

```go
func (s *Service) GetPersona(ctx context.Context, id string) (Persona, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Persona`, `error`

GetPersona busca uma persona pelo ID no tenant do contexto.

```go
func (s *Service) GetPlaybook(ctx context.Context, id string) (Playbook, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Playbook`, `error`

GetPlaybook busca um playbook pelo ID no tenant do contexto.

```go
func (s *Service) GetTemplate(ctx context.Context, id string) (PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PromptTemplate`, `error`

GetTemplate busca um template pelo ID no tenant do contexto.

```go
func (s *Service) GetTemplateBySlug(ctx context.Context, slug string) (PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `PromptTemplate`, `error`

GetTemplateBySlug busca um template pelo slug no tenant do contexto.

```go
func (s *Service) ListPersonas(ctx context.Context) ([]Persona, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Persona`, `error`

ListPersonas lista todas as personas do tenant do contexto.

```go
func (s *Service) ListPlaybooks(ctx context.Context) ([]Playbook, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Playbook`, `error`

ListPlaybooks lista todos os playbooks do tenant do contexto.

```go
func (s *Service) ListTemplates(ctx context.Context) ([]PromptTemplate, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]PromptTemplate`, `error`

ListTemplates lista todos os templates do tenant do contexto.

```go
func (s *Service) ListVersions(ctx context.Context, templateID string) ([]PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`
- **Retornos:** `[]PromptVersion`, `error`

ListVersions lista todas as versões de um template no tenant do contexto.

```go
func (s *Service) MatchPlaybooks(ctx context.Context, intent string, tags []string, limit int) ([]Playbook, error)
```

- **Parâmetros:** `ctx context.Context`, `intent string`, `tags []string`, `limit int`
- **Retornos:** `[]Playbook`, `error`

MatchPlaybooks seleciona playbooks ativos relevantes por intenção e tags,
ordenados por pontuação de correspondência e limitados a limit (<=0 sem limite).

```go
func (s *Service) PublishVersion(ctx context.Context, templateID string, version int) (PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `version int`
- **Retornos:** `PromptVersion`, `error`

PublishVersion publica uma versão e atualiza ActiveVersion no template.

```go
func (s *Service) Render(ctx context.Context, slug string, vars map[string]string, subjectKey string) (RenderResult, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `vars map[string]string`, `subjectKey string`
- **Retornos:** `RenderResult`, `error`

Render renderiza a versão ativa do template (ou uma variante selecionada de
forma determinística quando houver experimento ativo).

```go
func (s *Service) RollbackVersion(ctx context.Context, templateID string, version int) (PromptVersion, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `version int`
- **Retornos:** `PromptVersion`, `error`

RollbackVersion restaura ActiveVersion do template para uma versão existente,
marcando-a como published caso ainda não esteja.

```go
func (s *Service) SaveExperiment(ctx context.Context, exp Experiment) (Experiment, error)
```

- **Parâmetros:** `ctx context.Context`, `exp Experiment`
- **Retornos:** `Experiment`, `error`

SaveExperiment cria ou atualiza um experimento A/B ou canary.

```go
func (s *Service) SavePersona(ctx context.Context, p Persona) (Persona, error)
```

- **Parâmetros:** `ctx context.Context`, `p Persona`
- **Retornos:** `Persona`, `error`

SavePersona cria ou atualiza uma Persona no tenant do contexto.

```go
func (s *Service) SavePlaybook(ctx context.Context, pb Playbook) (Playbook, error)
```

- **Parâmetros:** `ctx context.Context`, `pb Playbook`
- **Retornos:** `Playbook`, `error`

SavePlaybook cria ou atualiza um Playbook (SOP) no tenant do contexto.

#### `type Store` (interface)

```go
type Store interface {
	CreateTemplate(ctx context.Context, tpl PromptTemplate) error
	UpdateTemplate(ctx context.Context, tpl PromptTemplate) error
	GetTemplate(ctx context.Context, tenantID, id string) (PromptTemplate, error)
	GetTemplateBySlug(ctx context.Context, tenantID, slug string) (PromptTemplate, error)
	ListTemplates(ctx context.Context, tenantID string) ([]PromptTemplate, error)

	CreateVersion(ctx context.Context, ver PromptVersion) error
	UpdateVersion(ctx context.Context, ver PromptVersion) error
	GetVersion(ctx context.Context, tenantID, templateID string, version int) (PromptVersion, error)
	ListVersions(ctx context.Context, tenantID, templateID string) ([]PromptVersion, error)

	SaveExperiment(ctx context.Context, exp Experiment) error
	GetExperiment(ctx context.Context, tenantID, id string) (Experiment, error)
	GetActiveExperiment(ctx context.Context, tenantID, templateID string) (Experiment, error)
	DeleteExperiment(ctx context.Context, tenantID, id string) error

	SavePlaybook(ctx context.Context, pb Playbook) error
	GetPlaybook(ctx context.Context, tenantID, id string) (Playbook, error)
	ListPlaybooks(ctx context.Context, tenantID string) ([]Playbook, error)

	SavePersona(ctx context.Context, p Persona) error
	GetPersona(ctx context.Context, tenantID, id string) (Persona, error)
	ListPersonas(ctx context.Context, tenantID string) ([]Persona, error)
}
```

Store define o contrato de persistência multi-tenant para templates,
versões, experimentos, playbooks e personas.

**Métodos da interface:**

- `CreateTemplate` (`func(ctx context.Context, tpl PromptTemplate) error`)
- `UpdateTemplate` (`func(ctx context.Context, tpl PromptTemplate) error`)
- `GetTemplate` (`func(ctx context.Context, tenantID, id string) (PromptTemplate, error)`)
- `GetTemplateBySlug` (`func(ctx context.Context, tenantID, slug string) (PromptTemplate, error)`)
- `ListTemplates` (`func(ctx context.Context, tenantID string) ([]PromptTemplate, error)`)
- `CreateVersion` (`func(ctx context.Context, ver PromptVersion) error`)
- `UpdateVersion` (`func(ctx context.Context, ver PromptVersion) error`)
- `GetVersion` (`func(ctx context.Context, tenantID, templateID string, version int) (PromptVersion, error)`)
- `ListVersions` (`func(ctx context.Context, tenantID, templateID string) ([]PromptVersion, error)`)
- `SaveExperiment` (`func(ctx context.Context, exp Experiment) error`)
- `GetExperiment` (`func(ctx context.Context, tenantID, id string) (Experiment, error)`)
- `GetActiveExperiment` (`func(ctx context.Context, tenantID, templateID string) (Experiment, error)`)
- `DeleteExperiment` (`func(ctx context.Context, tenantID, id string) error`)
- `SavePlaybook` (`func(ctx context.Context, pb Playbook) error`)
- `GetPlaybook` (`func(ctx context.Context, tenantID, id string) (Playbook, error)`)
- `ListPlaybooks` (`func(ctx context.Context, tenantID string) ([]Playbook, error)`)
- `SavePersona` (`func(ctx context.Context, p Persona) error`)
- `GetPersona` (`func(ctx context.Context, tenantID, id string) (Persona, error)`)
- `ListPersonas` (`func(ctx context.Context, tenantID string) ([]Persona, error)`)

#### `type VariableSpec` (struct)

```go
type VariableSpec struct {
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Required     bool   `json:"required,omitempty"`
	DefaultValue string `json:"default_value,omitempty"`
}
```

VariableSpec descreve uma variável esperada em um PromptVersion.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `DefaultValue` (`string`) — tag ``json:"default_value,omitempty"``

#### `type VersionStatus` (named)

```go
type VersionStatus string
```

VersionStatus representa o estado do ciclo de vida de uma PromptVersion.


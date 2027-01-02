# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/companycontext`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 13 tipo(s), 7 função(ões), 41 método(s), 10 constante(s), 3 variável(is)

## Pacote `companycontext`

```go
import "github.com/promovaweb/go-sdk/modules/companycontext"
```

Package companycontext fornece o contexto institucional e operacional da empresa
para agentes de IA e equipes de atendimento, com isolamento multi-tenant fail-closed.

O módulo estrutura quatro blocos complementares por tenant:

  - CompanyProfile: identidade, contato, horário de atendimento, tom de voz,
    regras de escrita e afirmações proibidas.
  - BusinessPolicy: políticas e regras de negócio categorizadas por tema
    (troca/garantia, pagamento, entrega, suporte, privacidade, comercial ou custom).
  - OwnershipRule: matriz "quem cuida de quê", permitindo rotear mensagens,
    tickets ou dúvidas para a pessoa, time, agente ou canal adequado via ResolveOwner.
  - StandardReply: biblioteca de respostas padrão com placeholders simples ({{nome}})
    e renderização segura via RenderStandardReply.

O método BuildAgentContext compila perfil, tom de voz, políticas filtradas e
matriz de responsáveis em um bloco Markdown pronto para injetar no system prompt
de agentes de IA, respeitando o limite configurado em ContextOptions.MaxChars.

A persistência suporta MemoryStore (thread-safe em memória) e SQLStore (sobre
*sql.DB, zero CGO, compatível com SQLite/MySQL usando ? e PostgreSQL usando $1
via WithPostgresPlaceholders), acompanhados de Migrations() fs.FS embutido.

### Constantes

- `ChannelAll` = `"all"`: Canais suportados em respostas padrão.
- `ChannelEmail` = `"email"`: Canais suportados em respostas padrão.
- `ChannelTicket` = `"ticket"`: Canais suportados em respostas padrão.
- `ChannelWhatsApp` = `"whatsapp"`: Canais suportados em respostas padrão.
- `EventOwnershipDeleted` = `"companycontext.ownership.deleted"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
- `EventOwnershipSaved` = `"companycontext.ownership.saved"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
- `EventPolicyDeleted` = `"companycontext.policy.deleted"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
- `EventPolicySaved` = `"companycontext.policy.saved"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
- `EventProfileSaved` = `"companycontext.profile.saved"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
- `EventStandardReplySaved` = `"companycontext.reply.saved"`: Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.

### Variáveis e Erros

- `ErrInvalidInput`: ErrInvalidInput indica entrada obrigatória ausente ou fora do domínio permitido.
- `ErrNilDB`: ErrNilDB indica que uma instância *sql.DB nula foi passada para NewSQLStore.
- `ErrNotFound`: ErrNotFound indica que o registro solicitado não existe no tenant atual.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo os scripts SQL
de migração do módulo companycontext em migrations/*.sql.

### Tipos

#### `type BusinessPolicy` (struct)

```go
type BusinessPolicy struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenant_id"`
	Category        PolicyCategory `json:"category"`
	Title           string         `json:"title"`
	ContentMarkdown string         `json:"content_markdown"`
	Priority        int            `json:"priority"`
	Active          bool           `json:"active"`
	Tags            []string       `json:"tags,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}
```

BusinessPolicy representa uma política ou regra de negócio da empresa.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Category` (`PolicyCategory`) — tag ``json:"category"``
- `Title` (`string`) — tag ``json:"title"``
- `ContentMarkdown` (`string`) — tag ``json:"content_markdown"``
- `Priority` (`int`) — tag ``json:"priority"``
- `Active` (`bool`) — tag ``json:"active"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type CompanyProfile` (struct)

```go
type CompanyProfile struct {
	TenantID             string    `json:"tenant_id"`
	Name                 string    `json:"name"`
	LegalName            string    `json:"legal_name,omitempty"`
	Segment              string    `json:"segment,omitempty"`
	Description          string    `json:"description,omitempty"`
	Website              string    `json:"website,omitempty"`
	SupportEmail         string    `json:"support_email,omitempty"`
	SupportPhone         string    `json:"support_phone,omitempty"`
	BusinessHoursSummary string    `json:"business_hours_summary,omitempty"`
	ToneOfVoice          string    `json:"tone_of_voice,omitempty"`
	WritingRules         []string  `json:"writing_rules,omitempty"`
	ForbiddenClaims      []string  `json:"forbidden_claims,omitempty"`
	UpdatedAt            time.Time `json:"updated_at"`
}
```

CompanyProfile representa o perfil institucional e as diretrizes de comunicação do tenant.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `LegalName` (`string`) — tag ``json:"legal_name,omitempty"``
- `Segment` (`string`) — tag ``json:"segment,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Website` (`string`) — tag ``json:"website,omitempty"``
- `SupportEmail` (`string`) — tag ``json:"support_email,omitempty"``
- `SupportPhone` (`string`) — tag ``json:"support_phone,omitempty"``
- `BusinessHoursSummary` (`string`) — tag ``json:"business_hours_summary,omitempty"``
- `ToneOfVoice` (`string`) — tag ``json:"tone_of_voice,omitempty"``
- `WritingRules` (`[]string`) — tag ``json:"writing_rules,omitempty"``
- `ForbiddenClaims` (`[]string`) — tag ``json:"forbidden_claims,omitempty"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type ContextOptions` (struct)

```go
type ContextOptions struct {
	// Channel filtra ou contextualiza o bloco compilado (ex.: "whatsapp", "email", "ticket").
	Channel string
	// Categories restringe as políticas incluídas. Vazio inclui todas as ativas.
	Categories []PolicyCategory
	// IncludeOwnership inclui a matriz de responsáveis no bloco compilado.
	IncludeOwnership bool
	// MaxChars limita o tamanho máximo em caracteres (runes) da saída. Zero ou negativo não trunca.
	MaxChars int
}
```

ContextOptions configura a compilação do contexto institucional em BuildAgentContext.

**Campos:**

- `Channel` (`string`): Channel filtra ou contextualiza o bloco compilado (ex.: "whatsapp", "email", "ticket").
- `Categories` (`[]PolicyCategory`): Categories restringe as políticas incluídas. Vazio inclui todas as ativas.
- `IncludeOwnership` (`bool`): IncludeOwnership inclui a matriz de responsáveis no bloco compilado.
- `MaxChars` (`int`): MaxChars limita o tamanho máximo em caracteres (runes) da saída. Zero ou negativo não trunca.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu       sync.RWMutex
	profiles map[string]CompanyProfile
	policies map[string]map[string]BusinessPolicy
	rules    map[string]map[string]OwnershipRule
	replies  map[string]map[string]StandardReply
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
func (m *MemoryStore) DeleteOwnershipRule(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (m *MemoryStore) DeletePolicy(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetPolicy(_ context.Context, tenantID, id string) (BusinessPolicy, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `BusinessPolicy`, `error`

```go
func (m *MemoryStore) GetProfile(_ context.Context, tenantID string) (CompanyProfile, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `CompanyProfile`, `error`

```go
func (m *MemoryStore) GetStandardReplyBySlug(_ context.Context, tenantID, slug string) (StandardReply, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `StandardReply`, `error`

```go
func (m *MemoryStore) ListOwnershipRules(_ context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `activeOnly bool`
- **Retornos:** `[]OwnershipRule`, `error`

```go
func (m *MemoryStore) ListPolicies(_ context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `category PolicyCategory`, `activeOnly bool`
- **Retornos:** `[]BusinessPolicy`, `error`

```go
func (m *MemoryStore) ListStandardReplies(_ context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `channel string`, `category PolicyCategory`
- **Retornos:** `[]StandardReply`, `error`

```go
func (m *MemoryStore) SaveOwnershipRule(_ context.Context, r OwnershipRule) error
```

- **Parâmetros:** `_ context.Context`, `r OwnershipRule`
- **Retornos:** `error`

```go
func (m *MemoryStore) SavePolicy(_ context.Context, p BusinessPolicy) error
```

- **Parâmetros:** `_ context.Context`, `p BusinessPolicy`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveProfile(_ context.Context, p CompanyProfile) error
```

- **Parâmetros:** `_ context.Context`, `p CompanyProfile`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveStandardReply(_ context.Context, r StandardReply) error
```

- **Parâmetros:** `_ context.Context`, `r StandardReply`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock substitui a fonte de tempo padrão (time.Now).

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus registra um barramento de eventos para auditoria de mutações.

#### `type OwnerType` (named)

```go
type OwnerType string
```

OwnerType define o tipo de responsável na matriz "quem cuida de quê".

**Métodos:**

```go
func (o OwnerType) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o tipo de responsável é suportado.

#### `type OwnershipRule` (struct)

```go
type OwnershipRule struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	Topic          string    `json:"topic"`
	Keywords       []string  `json:"keywords,omitempty"`
	OwnerType      OwnerType `json:"owner_type"`
	OwnerID        string    `json:"owner_id"`
	OwnerName      string    `json:"owner_name"`
	EscalationNote string    `json:"escalation_note,omitempty"`
	Priority       int       `json:"priority"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
```

OwnershipRule mapeia um tema e palavras-chave ao responsável correspondente.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Topic` (`string`) — tag ``json:"topic"``
- `Keywords` (`[]string`) — tag ``json:"keywords,omitempty"``
- `OwnerType` (`OwnerType`) — tag ``json:"owner_type"``
- `OwnerID` (`string`) — tag ``json:"owner_id"``
- `OwnerName` (`string`) — tag ``json:"owner_name"``
- `EscalationNote` (`string`) — tag ``json:"escalation_note,omitempty"``
- `Priority` (`int`) — tag ``json:"priority"``
- `Active` (`bool`) — tag ``json:"active"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type PolicyCategory` (named)

```go
type PolicyCategory string
```

PolicyCategory classifica uma política ou regra de negócio da empresa.

**Métodos:**

```go
func (c PolicyCategory) Valid() bool
```

- **Retornos:** `bool`

Valid informa se a categoria pertence ao conjunto suportado.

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

NewSQLStore cria um SQLStore a partir de um *sql.DB já aberto.

**Métodos:**

```go
func (s *SQLStore) DeleteOwnershipRule(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (s *SQLStore) DeletePolicy(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (s *SQLStore) GetPolicy(ctx context.Context, tenantID, id string) (BusinessPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `BusinessPolicy`, `error`

```go
func (s *SQLStore) GetProfile(ctx context.Context, tenantID string) (CompanyProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `CompanyProfile`, `error`

```go
func (s *SQLStore) GetStandardReplyBySlug(ctx context.Context, tenantID, slug string) (StandardReply, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `StandardReply`, `error`

```go
func (s *SQLStore) ListOwnershipRules(ctx context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `activeOnly bool`
- **Retornos:** `[]OwnershipRule`, `error`

```go
func (s *SQLStore) ListPolicies(ctx context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `category PolicyCategory`, `activeOnly bool`
- **Retornos:** `[]BusinessPolicy`, `error`

```go
func (s *SQLStore) ListStandardReplies(ctx context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `channel string`, `category PolicyCategory`
- **Retornos:** `[]StandardReply`, `error`

```go
func (s *SQLStore) SaveOwnershipRule(ctx context.Context, r OwnershipRule) error
```

- **Parâmetros:** `ctx context.Context`, `r OwnershipRule`
- **Retornos:** `error`

```go
func (s *SQLStore) SavePolicy(ctx context.Context, p BusinessPolicy) error
```

- **Parâmetros:** `ctx context.Context`, `p BusinessPolicy`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveProfile(ctx context.Context, p CompanyProfile) error
```

- **Parâmetros:** `ctx context.Context`, `p CompanyProfile`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveStandardReply(ctx context.Context, r StandardReply) error
```

- **Parâmetros:** `ctx context.Context`, `r StandardReply`
- **Retornos:** `error`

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
}
```

Service orquestra perfil institucional, políticas, matriz de responsáveis,
respostas padrão e compilação de contexto para agentes com isolamento multi-tenant.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um Service sobre a Store informada.

**Métodos:**

```go
func (s *Service) BuildAgentContext(ctx context.Context, opts ContextOptions) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ContextOptions`
- **Retornos:** `string`, `error`

BuildAgentContext compila perfil, tom de voz, regras de escrita, afirmações proibidas,
políticas ativas filtradas e matriz de responsáveis em Markdown pronto para system prompt.

```go
func (s *Service) DeleteOwnershipRule(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteOwnershipRule remove uma regra de responsabilidade do tenant atual.

```go
func (s *Service) DeletePolicy(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeletePolicy remove uma política do tenant atual.

```go
func (s *Service) GetPolicy(ctx context.Context, id string) (BusinessPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `BusinessPolicy`, `error`

GetPolicy retorna uma política pelo ID dentro do tenant atual.

```go
func (s *Service) GetProfile(ctx context.Context) (CompanyProfile, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `CompanyProfile`, `error`

GetProfile retorna o perfil institucional do tenant atual.

```go
func (s *Service) GetStandardReplyBySlug(ctx context.Context, slug string) (StandardReply, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `StandardReply`, `error`

GetStandardReplyBySlug busca uma resposta padrão pelo slug no tenant atual.

```go
func (s *Service) ListOwnershipRules(ctx context.Context, activeOnly bool) ([]OwnershipRule, error)
```

- **Parâmetros:** `ctx context.Context`, `activeOnly bool`
- **Retornos:** `[]OwnershipRule`, `error`

ListOwnershipRules lista regras de responsabilidade do tenant atual.

```go
func (s *Service) ListPolicies(ctx context.Context, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `category PolicyCategory`, `activeOnly bool`
- **Retornos:** `[]BusinessPolicy`, `error`

ListPolicies lista políticas do tenant atual filtrando por categoria e status ativo.

```go
func (s *Service) ListStandardReplies(ctx context.Context, channel string, category PolicyCategory) ([]StandardReply, error)
```

- **Parâmetros:** `ctx context.Context`, `channel string`, `category PolicyCategory`
- **Retornos:** `[]StandardReply`, `error`

ListStandardReplies lista respostas padrão filtrando opcionalmente por canal e categoria.

```go
func (s *Service) RenderStandardReply(ctx context.Context, slug string, vars map[string]string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `vars map[string]string`
- **Retornos:** `string`, `error`

RenderStandardReply substitui placeholders {{chave}} no TemplateBody da resposta
identificada por slug. Chaves ausentes em vars permanecem intactas para revisão humana.

```go
func (s *Service) ResolveOwner(ctx context.Context, text string) (*OwnershipRule, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `text string`
- **Retornos:** `*OwnershipRule`, `bool`, `error`

ResolveOwner analisa o texto informado e retorna a regra ativa com maior pontuação
de palavras-chave (desempatando por Priority e depois por ordem alfabética de Topic).

```go
func (s *Service) SaveOwnershipRule(ctx context.Context, r OwnershipRule) (OwnershipRule, error)
```

- **Parâmetros:** `ctx context.Context`, `r OwnershipRule`
- **Retornos:** `OwnershipRule`, `error`

SaveOwnershipRule valida e persiste uma regra da matriz de responsáveis.

```go
func (s *Service) SavePolicy(ctx context.Context, p BusinessPolicy) (BusinessPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `p BusinessPolicy`
- **Retornos:** `BusinessPolicy`, `error`

SavePolicy valida e persiste uma política de negócio no tenant atual.

```go
func (s *Service) SaveProfile(ctx context.Context, p CompanyProfile) (CompanyProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `p CompanyProfile`
- **Retornos:** `CompanyProfile`, `error`

SaveProfile valida e persiste o perfil institucional do tenant atual.

```go
func (s *Service) SaveStandardReply(ctx context.Context, r StandardReply) (StandardReply, error)
```

- **Parâmetros:** `ctx context.Context`, `r StandardReply`
- **Retornos:** `StandardReply`, `error`

SaveStandardReply valida e persiste um modelo de resposta padrão.

#### `type StandardReply` (struct)

```go
type StandardReply struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	Slug         string         `json:"slug"`
	Category     PolicyCategory `json:"category"`
	Title        string         `json:"title"`
	TemplateBody string         `json:"template_body"`
	Channel      string         `json:"channel"`
	Tags         []string       `json:"tags,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}
```

StandardReply representa um modelo reutilizável de resposta padrão com placeholders {{chave}}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Category` (`PolicyCategory`) — tag ``json:"category"``
- `Title` (`string`) — tag ``json:"title"``
- `TemplateBody` (`string`) — tag ``json:"template_body"``
- `Channel` (`string`) — tag ``json:"channel"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type Store` (interface)

```go
type Store interface {
	SaveProfile(ctx context.Context, p CompanyProfile) error
	GetProfile(ctx context.Context, tenantID string) (CompanyProfile, error)

	SavePolicy(ctx context.Context, p BusinessPolicy) error
	GetPolicy(ctx context.Context, tenantID, id string) (BusinessPolicy, error)
	ListPolicies(ctx context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)
	DeletePolicy(ctx context.Context, tenantID, id string) error

	SaveOwnershipRule(ctx context.Context, r OwnershipRule) error
	ListOwnershipRules(ctx context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error)
	DeleteOwnershipRule(ctx context.Context, tenantID, id string) error

	SaveStandardReply(ctx context.Context, r StandardReply) error
	GetStandardReplyBySlug(ctx context.Context, tenantID, slug string) (StandardReply, error)
	ListStandardReplies(ctx context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error)
}
```

Store define o contrato de persistência multi-tenant do módulo companycontext.

**Métodos da interface:**

- `SaveProfile` (`func(ctx context.Context, p CompanyProfile) error`)
- `GetProfile` (`func(ctx context.Context, tenantID string) (CompanyProfile, error)`)
- `SavePolicy` (`func(ctx context.Context, p BusinessPolicy) error`)
- `GetPolicy` (`func(ctx context.Context, tenantID, id string) (BusinessPolicy, error)`)
- `ListPolicies` (`func(ctx context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)`)
- `DeletePolicy` (`func(ctx context.Context, tenantID, id string) error`)
- `SaveOwnershipRule` (`func(ctx context.Context, r OwnershipRule) error`)
- `ListOwnershipRules` (`func(ctx context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error)`)
- `DeleteOwnershipRule` (`func(ctx context.Context, tenantID, id string) error`)
- `SaveStandardReply` (`func(ctx context.Context, r StandardReply) error`)
- `GetStandardReplyBySlug` (`func(ctx context.Context, tenantID, slug string) (StandardReply, error)`)
- `ListStandardReplies` (`func(ctx context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error)`)


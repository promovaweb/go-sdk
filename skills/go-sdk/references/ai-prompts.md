# Referência: `ai/prompts`

Módulo: `github.com/promovaweb/go-sdk/ai/prompts` (pacote `prompts`, `go 1.27`).
Dependências: `core/identity v0.38.0`, `core/tenant v0.38.0`. Zero CGO, zero deps externas.

## Quando usar

Use `ai/prompts` quando o projeto precisar de:

- Prompts versionados fora do código-fonte com `draft`, `published`, `archived` e rollback.
- Validação de variáveis obrigatórias (`{{var}}`) e valores padrão antes de chamar o LLM.
- Experimentos A/B / canary determinísticos por `SessionID` ou `UserID`.
- Playbooks (SOPs) injetados sob demanda por intenção e tags para economizar tokens.
- Personas por canal (`whatsapp`, `email`, `ticket`, `web`, `discord`) com limite de caracteres e frases proibidas.

## Tipos principais

- `VersionStatus`: `StatusDraft`, `StatusPublished`, `StatusArchived`.
- `VariableSpec`: `Name`, `Description`, `Required`, `DefaultValue`.
- `PromptTemplate`: `ID`, `TenantID`, `Slug`, `Name`, `Description`, `ActiveVersion`, `Tags`.
- `PromptVersion`: `ID`, `TenantID`, `TemplateID`, `Version`, `Status`, `Body`, `Variables`, `Changelog`, `CreatedBy`, `PublishedAt`.
- `Experiment` / `ExperimentVariant`: distribuição ponderada com hash FNV-1a de `ExperimentID + ":" + SubjectKey`.
- `RenderResult`: `Slug`, `Version`, `VariantLabel`, `ExperimentID`, `Rendered`.
- `Playbook` / `PlaybookStep`: `Triggers`, `Tags`, `Steps` ordenados (`Order`, `Title`, `Instruction`, `ToolHint`), `EscalationRules`, `Active`.
- `Persona` / `ChannelRule`: `Voice`, `Language`, `Tone`, `Guidelines`, `ForbiddenPhrases`, `ChannelRules`.

## Erros sentinela

- `ErrNotFound`
- `ErrAlreadyExists`
- `ErrInvalidInput`
- `ErrMissingVariable`
- `ErrNoPublishedVersion`
- `ErrNilDB`

## API do `Service`

Todos os métodos exigem `tenant.Require(ctx)` (*fail-closed*).

- Templates: `CreateTemplate`, `GetTemplate`, `GetTemplateBySlug`, `ListTemplates`.
- Versões: `CreateVersion`, `PublishVersion`, `ArchiveVersion`, `RollbackVersion`, `ListVersions`.
- Experimentos: `SaveExperiment`, `GetExperiment`, `DeleteExperiment`.
- Renderização: `Render(ctx, slug, vars, subjectKey)`.
- Playbooks: `SavePlaybook`, `GetPlaybook`, `ListPlaybooks`, `MatchPlaybooks(ctx, intent, tags, limit)`.
- Personas: `SavePersona`, `GetPersona`, `ListPersonas`.
- Composição: `ComposeSystemPrompt(ctx, promptSlug, personaID, channel, vars, subjectKey, playbooks)`.

Opções: `WithClock(fn)`, `WithIDGenerator(fn)`.

## Persistência

- `NewMemoryStore()`: em memória, thread-safe (`sync.RWMutex`), isolado por `TenantID`.
- `NewSQLStore(db)` / `NewSQLStore(db, WithPostgresPlaceholders())`: `*sql.DB` com `?` ou `$1`.
- `Migrations() fs.FS`: SQL embutido (`0001_create_prompts_tables.sql`).

Tabelas: `ai_prompt_templates`, `ai_prompt_versions`, `ai_prompt_experiments`, `ai_playbooks`, `ai_personas`.

## Exemplo mínimo

```go
svc := prompts.NewService(prompts.NewMemoryStore())
ctx := tenant.MustWithTenant(context.Background(), "acme")

tpl, _ := svc.CreateTemplate(ctx, prompts.PromptTemplate{Slug: "faq", Name: "FAQ"})
_, _ = svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
	Body:      "Responda para {{nome}}.",
	Variables: []prompts.VariableSpec{{Name: "nome", Required: true}},
})
_, _ = svc.PublishVersion(ctx, tpl.ID, 1)

res, _ := svc.ComposeSystemPrompt(ctx, "faq", personaID, "whatsapp", map[string]string{"nome": "Ana"}, "sess-1", playbooks)
```

## Validação

```bash
go vet ./...
go test -race -v ./...
```

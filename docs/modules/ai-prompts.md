# `ai/prompts` — Prompts Versionados, Playbooks e Personas por Canal

O módulo `github.com/promovaweb/go-sdk/ai/prompts` permite gerenciar prompts, playbooks operacionais (SOPs) e personas de marca fora do código-fonte, com isolamento multi-tenant *fail-closed* sobre `core/tenant` e auditoria de autoria via `core/identity`.

## Visão Geral

Em aplicações com agentes de IA em produção, editar instruções diretamente no código dificulta rollbacks rápidos, testes A/B e adaptação por canal. O pacote `prompts` resolve esse problema com cinco recursos integrados:

1. **Templates e Versões Imutáveis:**
   - `PromptTemplate` identifica o prompt por `Slug` único dentro do tenant.
   - `PromptVersion` mantém o histórico (`draft`, `published`, `archived`) com auto-incremento de versão.
   - `PublishVersion` e `RollbackVersion` alternam `ActiveVersion` sem redeploy.
2. **Renderização com Validação de Variáveis:**
   - Placeholders `{{var}}` e `{{ var }}` são resolvidos a partir do mapa informado.
   - Variáveis `Required: true` sem valor retornam `ErrMissingVariable`.
   - Variáveis opcionais usam `DefaultValue` quando omitidas.
3. **Experimentos A/B / Canary Determinísticos:**
   - `Experiment` distribui tráfego por peso entre versões publicadas.
   - A seleção usa hash FNV-1a sobre `ExperimentID + ":" + SubjectKey`, mantendo a mesma variante para cada usuário ou sessão.
4. **Playbooks (SOPs) sob Demanda:**
   - `Playbook` define gatilhos (`Triggers`), `Tags`, passos ordenados (`Steps`) e regras de escalonamento (`EscalationRules`).
   - `MatchPlaybooks` pontua e retorna apenas os playbooks relevantes para a intenção atual.
5. **Personas por Canal:**
   - `Persona` define voz, idioma, tom, diretrizes, frases proibidas e `ChannelRules` por canal (`whatsapp`, `email`, `ticket`, `web`, `discord`).
   - `ComposeSystemPrompt` combina template renderizado, persona do canal e playbooks em um único system prompt estruturado.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/prompts
```

Dependências diretas:

- `github.com/promovaweb/go-sdk/core/identity v0.38.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.38.0`

## Fluxo Básico

```go
svc := prompts.NewService(prompts.NewMemoryStore())
ctx := tenant.MustWithTenant(context.Background(), "acme")

tpl, _ := svc.CreateTemplate(ctx, prompts.PromptTemplate{
	Slug: "suporte",
	Name: "Suporte Geral",
})

_, _ = svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
	Body: "Você atende a empresa {{marca}}.",
	Variables: []prompts.VariableSpec{
		{Name: "marca", Required: true},
	},
})

_, _ = svc.PublishVersion(ctx, tpl.ID, 1)

res, _ := svc.Render(ctx, "suporte", map[string]string{"marca": "Promovaweb"}, "sess-1")
```

## Persistência SQL e Migrations

Use `NewSQLStore(db)` para SQLite/MySQL (`?`) ou `NewSQLStore(db, prompts.WithPostgresPlaceholders())` para PostgreSQL (`$1`). As migrations ficam disponíveis via `prompts.Migrations()`:

```go
fsys := prompts.Migrations()
```

Tabelas gerenciadas:

- `ai_prompt_templates`
- `ai_prompt_versions`
- `ai_prompt_experiments`
- `ai_playbooks`
- `ai_personas`

Todas possuem `tenant_id NOT NULL` e índices compostos por tenant.

## Composição de System Prompt

```go
matched, _ := svc.MatchPlaybooks(ctx, "quero reembolso", []string{"financeiro"}, 2)
res, _ := svc.ComposeSystemPrompt(
	ctx,
	"suporte",
	persona.ID,
	"whatsapp",
	map[string]string{"marca": "Promovaweb"},
	"user-99",
	matched,
)
```

A saída contém três seções bem delimitadas: o texto do prompt renderizado, o bloco `## Persona` adaptado ao canal e o bloco `## Playbooks Aplicáveis` com os passos ordenados e regras de escalonamento.

## Multi-Tenancy e Segurança

- Todas as chamadas ao `Service` passam por `tenant.Require(ctx)` (*fail-closed*).
- Sem tenant no contexto, o serviço retorna `tenant.ErrMissingTenant`.
- Um tenant nunca lê, atualiza ou lista templates, versões, experimentos, playbooks ou personas de outro tenant.
- O `MemoryStore` é protegido por `sync.RWMutex` e clona slices e maps para evitar mutações externas concorrentes.

## Erros Principais

- `prompts.ErrNotFound`: recurso não encontrado no tenant.
- `prompts.ErrAlreadyExists`: slug, ID ou versão já cadastrados.
- `prompts.ErrInvalidInput`: parâmetros obrigatórios vazios.
- `prompts.ErrMissingVariable`: variável obrigatória ausente.
- `prompts.ErrNoPublishedVersion`: nenhuma versão publicada disponível.
- `prompts.ErrNilDB`: `*sql.DB` nulo em `NewSQLStore`.

## Testes

```bash
go vet ./...
go test -race -v ./...
```

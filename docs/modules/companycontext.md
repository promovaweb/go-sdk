# `modules/companycontext` — Contexto Institucional da Empresa

O módulo `github.com/promovaweb/go-sdk/modules/companycontext` (pacote `companycontext`) centraliza o conhecimento institucional e operacional de cada tenant para alimentar agentes de IA (`ai/agents`, `ai/prompts`) e equipes de atendimento (`modules/chat`, `modules/tickets`).

## Visão Geral

Ele combina quatro blocos isolados por `tenant_id` (*fail-closed* via `core/tenant`):

1. **`CompanyProfile`**: identidade da empresa, contato, horário de atendimento, `ToneOfVoice`, `WritingRules` e `ForbiddenClaims`.
2. **`BusinessPolicy`**: políticas categorizadas (`troca_garantia`, `pagamento`, `entrega`, `suporte`, `privacidade`, `comercial`, `custom`) com `Priority`, `Active` e `Tags`.
3. **`OwnershipRule`**: matriz "quem cuida de quê" com `Topic`, `Keywords`, `OwnerType` (`user`, `team`, `agent`, `channel`), `OwnerID`, `OwnerName` e `EscalationNote`.
4. **`StandardReply`**: modelos de resposta padrão com `Slug`, `Channel` (`all`, `whatsapp`, `email`, `ticket`), `Category` e placeholders `{{chave}}`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/companycontext
```

Dependências diretas:

- `github.com/promovaweb/go-sdk/core/identity v0.39.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.39.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.39.0`

## Configuração do Serviço

```go
store := companycontext.NewMemoryStore()
bus := events.NewBus()

svc := companycontext.NewService(
    store,
    companycontext.WithEventBus(bus),
    companycontext.WithClock(time.Now),
)
```

Para produção com banco SQL (`*sql.DB`, zero CGO):

```go
// SQLite / MySQL (placeholders "?")
sqlStore, err := companycontext.NewSQLStore(db)

// PostgreSQL (placeholders "$1, $2, ...")
pgStore, err := companycontext.NewSQLStore(db, companycontext.WithPostgresPlaceholders())
```

## Migrations SQL Embutidas

O módulo expõe `Migrations() fs.FS` via `//go:embed migrations/*.sql`, contendo `0001_create_companycontext_tables.sql`:

- `company_profiles` (chave primária `tenant_id`)
- `company_policies` (índice composto `(tenant_id, category, active, priority DESC)`)
- `company_ownership_rules` (índice composto `(tenant_id, active, priority DESC)`)
- `company_standard_replies` (restrição única `(tenant_id, slug)` e índice `(tenant_id, channel, category)`)

## Fluxo de Roteamento (`ResolveOwner`)

`ResolveOwner(ctx, text)` normaliza o texto para minúsculas, percorre apenas regras ativas do tenant e soma quantas `Keywords` aparecem no texto. Em caso de empate na contagem de palavras-chave, vence a regra com maior `Priority`. Quando não há correspondência, retorna `(nil, false, nil)`.

## Renderização Segura (`RenderStandardReply`)

`RenderStandardReply(ctx, slug, vars)` substitui apenas placeholders `{{chave}}` presentes em `vars`. Chaves ausentes permanecem no texto original (por exemplo, `{{protocolo}}`) para evitar respostas incompletas ou enganosas enviadas automaticamente ao cliente.

## Compilador de Contexto (`BuildAgentContext`)

`BuildAgentContext(ctx, opts)` gera um bloco Markdown pronto para o system prompt:

- **Perfil da Empresa**: nome, razão social, segmento, contatos e horário.
- **Tom de Voz**, **Regras de Escrita** e **Afirmações Proibidas**.
- **Políticas e Regras de Negócio**: apenas ativas, filtradas por `opts.Categories` se informado.
- **Matriz de Responsáveis**: incluída quando `opts.IncludeOwnership` é `true`.
- **Limite de tamanho**: quando `opts.MaxChars > 0`, trunca por quantidade de runes com sufixo `...`.

## Eventos Emitidos

Quando `WithEventBus` está configurado, o serviço publica em `runtime/events`:

| Evento | Disparo |
| --- | --- |
| `companycontext.profile.saved` | `SaveProfile` |
| `companycontext.policy.saved` | `SavePolicy` |
| `companycontext.policy.deleted` | `DeletePolicy` |
| `companycontext.ownership.saved` | `SaveOwnershipRule` |
| `companycontext.ownership.deleted` | `DeleteOwnershipRule` |
| `companycontext.reply.saved` | `SaveStandardReply` |

## Erros Sentinela

- `ErrNotFound`: registro inexistente no tenant atual.
- `ErrInvalidInput`: campos obrigatórios ausentes ou enum inválido.
- `ErrNilDB`: ponteiro `*sql.DB` nulo passado para `NewSQLStore`.
- `tenant.ErrMissingTenant`: contexto sem tenant válido (*fail-closed*).

## Testes

```bash
go test -race -v ./modules/companycontext/...
```

Todos os testes rodam 100% offline, validando isolamento multi-tenant, roteamento, renderização, truncamento `MaxChars`, migrações SQL embutidas, rebind `?`/`$1` e concorrência sob `-race`.

## Referências

- [README do módulo](../../modules/companycontext/README.md)
- [Core Tenant](../core/tenant.md)
- [Core Identity](../core/identity.md)
- [Runtime Events](../runtime/events.md)

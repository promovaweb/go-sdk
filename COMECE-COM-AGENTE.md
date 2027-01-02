# Comece com seu Agente — Promovaweb Go SDK

Este guia mostra, passo a passo, como usar o **Promovaweb Go SDK** junto com seu agente de IA (**Antigravity**, **Claude Code** ou **Codex**) para criar CLIs, TUIs, servidores MCP, APIs e integrações em Go em poucos minutos.

---

## Passo 1 — Instale a skill oficial no seu agente

No terminal, rode um único comando:

```bash
npx skills add promovaweb/go-sdk
```

Isso instala **uma única skill orquestradora (`go-sdk`)**, sem poluir a lista de skills do seu agente. Sempre que você pedir algo específico (como um servidor MCP, um cofre cifrado ou uma TUI), o agente carrega automaticamente apenas a referência necessária em `skills/go-sdk/references/`.

Para descoberta rápida direto do GitHub ou no terminal:
- Índice compacto para agentes: [`llms.txt`](https://raw.githubusercontent.com/promovaweb/go-sdk/main/llms.txt)
- Catálogo estruturado em JSON: [`catalog.json`](https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json)
- Exportar migrations no formato Laravel: `gosdk migrations export --modules <lista|all> --format laravel --out database/migrations`

---

## Passo 2 — O que o seu agente consegue fazer com o Promovaweb Go SDK

Com a skill instalada, você pode pedir ao seu agente para:

1. **Criar um CLI profissional em Go (`cli` + `vault`)**
   - Comandos organizados com saída humana e `--json` padronizado.
   - Descrição automática `--opencli`, documentação embutida `--skill`, autocomplete de shell e códigos de saída consistentes.
   - Cofre local cifrado (AES-256-GCM) para guardar chaves de API de várias contas com segurança, rotação de chave e `settings.toml`.

2. **Construir uma interface de terminal interativa (`tui`)**
   - Telas, menus, overlays, renderização de Markdown e tema *modern unix* em Bubble Tea v2.
   - Testes automatizados por frame sem precisar abrir terminal manual.

3. **Subir um servidor MCP pronto para produção (`mcp` + `mcp/store/sqlite`)**
   - Transporte **stdio** (para clientes locais) e **Streamable HTTP** (para uso remoto).
   - Autenticação por API Key ou **OAuth 2.1 completo** com persistência em memória ou SQLite.
   - **Permissões em duas camadas** e **confirmação vinculada à prévia** antes de ações destrutivas ou financeiras.
   - Suporte a Tools, Resources, Prompts, Completion, `Catalog()` e invocação direta em memória (`CallTool`).

4. **Expor API REST + OpenAPI + Front-end SPA + MCP no mesmo binário (`server`)**
   - Rotas `/api/v1/status`, `/api/v1/tools`, `/api/v1/tools/{name}` e `/api/v1/openapi.json` geradas automaticamente a partir das tools MCP registradas.
   - Front-end SPA embutido via `fs.FS` sem conflitar com `/api/` nem `/mcp`.

5. **Adicionar identidade e multi-tenancy fail-closed (`identity` + `tenant`)**
   - Propagação imutável de ator (usuário, serviço ou agente) com papéis e escopos.
   - Isolamento de tenant no `context.Context` e middleware `net/http` que recusa requisições sem tenant válido por padrão.

6. **Integrar com Termfy Go, Full-Stack Go ou Laravel Go**
   - O agente escolhe exatamente os módulos certos mantendo o `go.mod` enxuto e os testes 100% offline.

---

## Passo 3 — Prompts prontos para copiar e colar

### Criar um CLI com cofre cifrado de credenciais
> *"Usando o Promovaweb Go SDK (`cli` e `vault`), crie um CLI em Go chamado `meuapp` com comando `auth login` para salvar tokens cifrados por perfil e comando `status --json` exibindo o perfil ativo com o segredo mascarado. Escreva testes 100% offline usando `t.TempDir()`."*

### Criar um servidor MCP seguro com confirmação antes de ações críticas
> *"Usando o Promovaweb Go SDK (`mcp`, `identity` e `tenant`), crie um servidor MCP com uma tool de leitura `list_items` e uma tool destrutiva `delete_item` exigindo prévia e confirmação antes de executar. Adicione testes offline com `mcptest`."*

### Subir um servidor HTTP com `/api/v1`, OpenAPI e MCP juntos
> *"Usando `go-sdk/mcp` e `go-sdk/server`, monte um servidor HTTP que exponha o catálogo de tools em `/api/v1/tools`, gere `/api/v1/openapi.json`, sirva `/mcp` e tenha testes offline com `httptest`."*

### Adicionar multi-tenancy fail-closed numa API Go ou Laravel Go
> *"Use `github.com/promovaweb/go-sdk/core/tenant` e `github.com/promovaweb/go-sdk/core/identity` para criar o middleware HTTP que valida o header `X-Tenant-ID`, rejeita requisições sem tenant válido com HTTP 400 e injeta o `Actor` no contexto. Inclua testes de sucesso e falha."*

### Billing SaaS com Asaas ou Stripe
> *"Usando `modules/billing` com `modules/billing/gateway/asaas` (e `gateway/stripe` como alternativa), configure planos, trial, Free Tier, cotas, geração de faturas HTML e auditoria financeira. Exporte as migrations com `gosdk migrations export --modules billing --format laravel --out database/migrations` e crie testes offline com gateway fake."*

### Chat omnichannel com Orkesio e handoff humano ↔ IA
> *"Usando `modules/chat` e `modules/chat/provider/orkesio` (com `LocalProvider` para testes), implemente o fluxo de conversas com handoff humano ↔ IA, reações, sentimento, SLA, CSAT e resumo de histórico. Inclua `SQLStore` e testes 100% offline."*

### CRM completo com pipelines, propostas e forecast
> *"Usando `modules/crm`, `modules/contacts` e `modules/kanban`, modele empresas, múltiplos pipelines com `RottenDays`, deals ligados às conversas do chat, propostas em HTML/PDF, atividades, timeline 360° e forecast em `int64`. Crie testes offline cobrindo a passagem de deals entre pipelines."*

### Tickets com SLA dinâmico e primeira resposta por IA
> *"Usando `modules/tickets`, `modules/billing` e `ai/agents`, configure um helpdesk (`TKT-00001`) com SLA dinâmico por plano, pausa em `waiting_customer`, separação entre visão pública e notas internas, `AIResponder` para primeira resposta e pesquisa CSAT."*

### Webinars e eventos online com fases e waitlist
> *"Usando `modules/webinars`, crie uma série de eventos online com redirecionamento por fase (`pre`, `live`, `replay`, `expired`), inscrições com waitlist automática, exportação CSV e `.ics`, lembretes e feedback. Escreva testes offline cobrindo a transição entre fases."*

### Geração de PDF com layout HTML/CSS
> *"Usando `infra/pdf` (com renderer `browserless`, `chromium` ou `cloudflare`), gere um PDF com capa, cabeçalho/rodapé, colunas, tabela e callout a partir de HTML/CSS. Nos testes, use um renderer em memória para manter tudo 100% offline."*

---

## Passo 4 — Como validar o que o agente gerou

Sempre peça ao agente para rodar antes de encerrar:

```bash
go vet ./...
go test -race ./...
```

Boas práticas que a skill já orienta o agente a seguir automaticamente:
- Importar apenas os módulos necessários (mantendo o `go.mod` enxuto).
- Nunca chamar APIs reais nem ler credenciais reais da sua máquina em testes.
- Nunca expor segredos em logs ou mensagens de erro (usar `vault.Mask`).

---

## Precisa de ajuda?

- Entre na comunidade no [Discord da Promovaweb](https://promovaweb.com/discord).
- Encontrou um problema ou quer sugerir um novo recurso? Abra uma **Issue** neste repositório ([CONTRIBUTING.md](CONTRIBUTING.md)).

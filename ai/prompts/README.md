# `ai/prompts`: Prompts Versionados, Playbooks e Personas por Canal em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/prompts.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/prompts)

O pacote `prompts` (`github.com/promovaweb/go-sdk/ai/prompts`) gerencia templates de prompt versionados, experimentos A/B determinísticos, playbooks operacionais (SOPs) sob demanda e personas por canal para agentes de IA multi-tenant em Go. Construído sobre `core/tenant` (isolamento *fail-closed*) e `core/identity` (auditoria de autoria).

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
go get github.com/promovaweb/go-sdk/ai/prompts
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/prompts`
- **Pacote Go:** `prompts`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos (`core/identity v0.38.0` e `core/tenant v0.38.0`). Zero dependências externas e zero CGO.

---

## Arquitetura do Módulo

O módulo separa claramente domínio, renderização, armazenamento e orquestração:

1. **Templates e Versões (`PromptTemplate`, `PromptVersion`):**
   - Cada template possui um `Slug` único por tenant e um `ActiveVersion`.
   - Versões são numeradas automaticamente (`1`, `2`, ...) e passam pelos estados `draft`, `published` e `archived`.
   - `PublishVersion` publica a versão e atualiza `ActiveVersion`.
   - `RollbackVersion` restaura uma versão anterior como ativa sem redeploy.
   - `ArchiveVersion` marca versões antigas como arquivadas mantendo o histórico.
2. **Renderização Segura (`render.go`):**
   - Substitui placeholders `{{var}}` com trim de espaços internos (`{{ var }}`).
   - Valida variáveis obrigatórias (`Required: true`) e retorna `ErrMissingVariable` quando ausentes.
   - Aplica `DefaultValue` para variáveis opcionais não informadas.
3. **Experimentos A/B e Canary (`Experiment`):**
   - Distribui tráfego entre versões publicadas por peso (`Weight`).
   - Quando `subjectKey` (como `SessionID` ou `UserID`) é informado, a seleção usa hash FNV-1a sobre `ExperimentID + ":" + SubjectKey`, garantindo consistência determinística para o mesmo usuário.
4. **Playbooks / SOPs sob Demanda (`Playbook`):**
   - Armazena procedimentos operacionais com `Triggers`, `Tags`, `Steps` ordenados e `EscalationRules`.
   - `MatchPlaybooks(ctx, intent, tags, limit)` retorna apenas os playbooks relevantes para a conversa atual, reduzindo o consumo de tokens.
5. **Personas por Canal (`Persona`, `ChannelRule`):**
   - Define voz, idioma, tom, diretrizes, frases proibidas e regras específicas por canal (`whatsapp`, `email`, `ticket`, `web`, `discord`).
   - `ComposeSystemPrompt` monta o system prompt final combinando o template renderizado, a persona do canal e os playbooks selecionados.

---

## Isolamento Multi-Tenant *Fail-Closed*

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`. Sem tenant válido, o método retorna `tenant.ErrMissingTenant` imediatamente antes de acessar o `Store`.

Quando um ator autenticado está presente no contexto (`core/identity`), `CreateVersion` grava automaticamente `actor.ID` em `CreatedBy`.

---

## Exemplos de Uso

### 1. Templates, Versionamento e Rollback

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/prompts"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := prompts.NewService(prompts.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "admin_1", Type: "user"})

	tpl, err := svc.CreateTemplate(ctx, prompts.PromptTemplate{
		Slug:        "atendimento",
		Name:        "Prompt de Atendimento",
		Description: "Instrução base para agentes de suporte.",
		Tags:        []string{"suporte", "cs"},
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.CreateVersion(ctx, tpl.ID, prompts.PromptVersion{
		Body: "Olá {{nome}}, você fala com o suporte da {{ empresa }}.",
		Variables: []prompts.VariableSpec{
			{Name: "nome", Required: true},
			{Name: "empresa", DefaultValue: "Acme"},
		},
		Changelog: "Versão inicial",
	})
	if err != nil {
		panic(err)
	}

	_, _ = svc.PublishVersion(ctx, tpl.ID, 1)

	res, err := svc.Render(ctx, "atendimento", map[string]string{
		"nome": "Ana",
	}, "sessao-01")
	if err != nil {
		panic(err)
	}
	fmt.Printf("v%d: %s\n", res.Version, res.Rendered)
}
```

### 2. Experimento A/B Determinístico

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/prompts"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func exemploAB(svc *prompts.Service, tplID string) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SaveExperiment(ctx, prompts.Experiment{
		ID:         "exp_vendas_01",
		TemplateID: tplID,
		Name:       "Teste Canary v2",
		Active:     true,
		Variants: []prompts.ExperimentVariant{
			{Version: 1, Weight: 80, Label: "control"},
			{Version: 2, Weight: 20, Label: "canary"},
		},
	})

	// O mesmo userID sempre recebe a mesma variante.
	r1, _ := svc.Render(ctx, "vendas", nil, "user_42")
	r2, _ := svc.Render(ctx, "vendas", nil, "user_42")
	fmt.Println(r1.VariantLabel == r2.VariantLabel, r1.ExperimentID)
}
```

### 3. Playbooks sob Demanda e `ComposeSystemPrompt` por Canal

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/prompts"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func exemploComposicao(svc *prompts.Service) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SavePlaybook(ctx, prompts.Playbook{
		Slug:     "reembolso",
		Name:     "Reembolso de Pedido",
		Triggers: []string{"reembolso", "cancelamento"},
		Tags:     []string{"financeiro"},
		Active:   true,
		Steps: []prompts.PlaybookStep{
			{Order: 1, Title: "Consultar pedido", Instruction: "Busque o ID no ERP.", ToolHint: "orders.get"},
			{Order: 2, Title: "Validar prazo", Instruction: "Confirme se está em até 7 dias."},
		},
		EscalationRules: []string{"Valores acima de R$ 1.000 exigem supervisor."},
	})

	persona, _ := svc.SavePersona(ctx, prompts.Persona{
		Slug:             "clara",
		Name:             "Clara",
		Voice:            "Acolhedora e objetiva",
		Language:         "pt-BR",
		Tone:             "profissional",
		ForbiddenPhrases: []string{"não sei", "culpa sua"},
		ChannelRules: map[string]prompts.ChannelRule{
			"whatsapp": {
				Channel:     "whatsapp",
				MaxChars:    400,
				Tone:        "curto e direto",
				FormatHints: []string{"Use parágrafos curtos."},
			},
		},
	})

	matched, _ := svc.MatchPlaybooks(ctx, "preciso de reembolso", []string{"financeiro"}, 2)
	res, _ := svc.ComposeSystemPrompt(ctx, "atendimento", persona.ID, "whatsapp", map[string]string{
		"nome": "Carlos",
	}, "sessao-wa-99", matched)

	fmt.Println(res.Rendered)
}
```

---

## Referência da API

### Erros Sentinela

- `ErrNotFound`: recurso inexistente no tenant.
- `ErrAlreadyExists`: conflito de ID, slug ou número de versão.
- `ErrInvalidInput`: campos obrigatórios vazios ou inválidos.
- `ErrMissingVariable`: variável `Required: true` não informada e sem `DefaultValue`.
- `ErrNoPublishedVersion`: template sem versão publicada disponível para renderização.
- `ErrNilDB`: `*sql.DB` nulo passado para `NewSQLStore`.

### Métodos do `Service`

- **Templates:** `CreateTemplate`, `GetTemplate`, `GetTemplateBySlug`, `ListTemplates`.
- **Versões:** `CreateVersion`, `PublishVersion`, `ArchiveVersion`, `RollbackVersion`, `ListVersions`.
- **Experimentos:** `SaveExperiment`, `GetExperiment`, `DeleteExperiment`.
- **Renderização:** `Render(ctx, slug, vars, subjectKey)`.
- **Playbooks:** `SavePlaybook`, `GetPlaybook`, `ListPlaybooks`, `MatchPlaybooks(ctx, intent, tags, limit)`.
- **Personas:** `SavePersona`, `GetPersona`, `ListPersonas`.
- **Composição:** `ComposeSystemPrompt(ctx, promptSlug, personaID, channel, vars, subjectKey, playbooks)`.

### Opções do `Service`

- `WithClock(fn func() time.Time)`: injeta relógio determinístico.
- `WithIDGenerator(fn func() string)`: injeta gerador de identificadores.

---

## Persistência SQL e Migrations

O módulo oferece `MemoryStore` (em memória, protegido por `sync.RWMutex`) e `SQLStore` sobre `*sql.DB` (zero CGO).

- Placeholders padrão `?` (SQLite / MySQL).
- `WithPostgresPlaceholders()` converte automaticamente para `$1, $2, ...` (PostgreSQL).
- `Migrations() fs.FS` expõe os arquivos SQL via `//go:embed migrations/*.sql`.

Tabelas criadas por `migrations/0001_create_prompts_tables.sql`:

- `ai_prompt_templates`
- `ai_prompt_versions`
- `ai_prompt_experiments`
- `ai_playbooks`
- `ai_personas`

Todas as tabelas incluem `tenant_id NOT NULL` e índices compostos para consultas isoladas por tenant.

---

## Testes Offline

Os testes não acessam rede nem exigem CGO:

```bash
go vet ./...
go test -race -v ./...
```

---

## Licença

MIT License. Veja o arquivo `LICENSE` na raiz do repositório.

# `modules/companycontext`: Contexto Institucional da Empresa para Agentes e Atendimento

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/companycontext.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/companycontext)

O pacote `companycontext` (`github.com/promovaweb/go-sdk/modules/companycontext`) estrutura o contexto institucional e operacional da empresa para agentes de IA e equipes humanas de atendimento, construído sobre `core/tenant` (isolamento *fail-closed*), `core/identity` (auditoria de ator) e `runtime/events` (publicação de eventos de mutação).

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
go get github.com/promovaweb/go-sdk/modules/companycontext
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/companycontext`
- **Pacote Go:** `companycontext`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`core/identity`, `core/tenant`, `runtime/events`). Zero dependências externas e zero CGO.

---

## Arquitetura dos Quatro Blocos

O módulo organiza o conhecimento institucional da empresa em quatro entidades isoladas por `tenant_id`:

1. **Perfil da Empresa (`CompanyProfile`):**
   - Identidade (`Name`, `LegalName`, `Segment`, `Description`, `Website`).
   - Canais de contato (`SupportEmail`, `SupportPhone`, `BusinessHoursSummary`).
   - Diretrizes de comunicação (`ToneOfVoice`, `WritingRules`, `ForbiddenClaims`).
2. **Políticas e Regras de Negócio (`BusinessPolicy`):**
   - Categorias tipadas (`PolicyCategory`): `troca_garantia`, `pagamento`, `entrega`, `suporte`, `privacidade`, `comercial` e `custom`.
   - Ordenação por `Priority` decrescente e controle de publicação com `Active`.
3. **Matriz "Quem Cuida de Quê" (`OwnershipRule`):**
   - Mapeia temas e `Keywords` para `OwnerType` (`user`, `team`, `agent`, `channel`), `OwnerID`, `OwnerName` e `EscalationNote`.
   - `ResolveOwner(ctx, text)` pontua regras ativas pela quantidade de palavras-chave encontradas e desempata por `Priority`.
4. **Biblioteca de Respostas Padrão (`StandardReply`):**
   - Modelos reutilizáveis identificados por `Slug` e filtráveis por `Channel` (`all`, `whatsapp`, `email`, `ticket`) e `Category`.
   - `RenderStandardReply(ctx, slug, vars)` substitui placeholders `{{chave}}` mantendo chaves ausentes intactas para revisão humana.

Além dos quatro blocos, `BuildAgentContext(ctx, opts)` compila perfil, tom de voz, regras de escrita, afirmações proibidas, políticas filtradas e matriz de responsáveis em Markdown pronto para injeção no system prompt de agentes de IA, respeitando `ContextOptions.MaxChars`.

---

## Isolamento Multi-Tenant *Fail-Closed* e Eventos

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`. Sem tenant válido, o serviço retorna `tenant.ErrMissingTenant` imediatamente antes de acessar o `Store`.

Quando configurado com `WithEventBus(bus)`, o serviço publica eventos em `runtime/events` com `actor_id` extraído de `core/identity` quando presente:

- `companycontext.profile.saved`
- `companycontext.policy.saved`
- `companycontext.policy.deleted`
- `companycontext.ownership.saved`
- `companycontext.ownership.deleted`
- `companycontext.reply.saved`

---

## Exemplos de Uso

### 1. Perfil Institucional, Políticas e Compilação de Contexto para Agentes

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/companycontext"
)

func main() {
	svc := companycontext.NewService(companycontext.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, err := svc.SaveProfile(ctx, companycontext.CompanyProfile{
		Name:                 "Acme Cloud",
		LegalName:            "Acme Cloud Ltda",
		Segment:              "SaaS B2B",
		Description:          "Plataforma de automação de atendimento.",
		Website:              "https://acme.example",
		SupportEmail:         "suporte@acme.example",
		BusinessHoursSummary: "Segunda a sexta, 9h às 18h (Brasília)",
		ToneOfVoice:          "clara, acolhedora e objetiva",
		WritingRules:         []string{"Use frases curtas.", "Confirme o próximo passo."},
		ForbiddenClaims:      []string{"Nunca prometa SLA de 100%."},
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.SavePolicy(ctx, companycontext.BusinessPolicy{
		Category:        companycontext.PolicyPagamento,
		Title:           "Reembolso e cancelamento",
		ContentMarkdown: "Cancelamentos podem ser solicitados em até 7 dias corridos.",
		Priority:        10,
		Active:          true,
		Tags:            []string{"cdc", "reembolso"},
	})
	if err != nil {
		panic(err)
	}

	prompt, err := svc.BuildAgentContext(ctx, companycontext.ContextOptions{
		Channel:          companycontext.ChannelWhatsApp,
		Categories:       []companycontext.PolicyCategory{companycontext.PolicyPagamento},
		IncludeOwnership: true,
		MaxChars:         2000,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(prompt)
}
```

### 2. Roteamento Automático com `ResolveOwner`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/companycontext"
)

func main() {
	svc := companycontext.NewService(companycontext.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SaveOwnershipRule(ctx, companycontext.OwnershipRule{
		Topic:          "Financeiro e Notas Fiscais",
		Keywords:       []string{"boleto", "fatura", "nota fiscal"},
		OwnerType:      companycontext.OwnerTeam,
		OwnerID:        "team_financeiro",
		OwnerName:      "Time Financeiro",
		EscalationNote: "Escalar para gerência se o atraso passar de 3 dias úteis.",
		Priority:       10,
		Active:         true,
	})

	owner, found, err := svc.ResolveOwner(ctx, "Preciso da segunda via da fatura e da nota fiscal")
	if err != nil {
		panic(err)
	}
	if found {
		fmt.Printf("Encaminhar para %s (%s:%s)\n", owner.OwnerName, owner.OwnerType, owner.OwnerID)
	}
}
```

### 3. Biblioteca de Respostas Padrão e Renderização Segura

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/companycontext"
)

func main() {
	svc := companycontext.NewService(companycontext.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SaveStandardReply(ctx, companycontext.StandardReply{
		Slug:         "boas-vindas-whatsapp",
		Category:     companycontext.PolicySuporte,
		Title:        "Boas-vindas no WhatsApp",
		TemplateBody: "Olá, {{nome}}! Recebemos seu chamado {{protocolo}}. Nosso time responde em até {{prazo}}.",
		Channel:      companycontext.ChannelWhatsApp,
		Tags:         []string{"onboarding"},
	})

	msg, err := svc.RenderStandardReply(ctx, "boas-vindas-whatsapp", map[string]string{
		"nome":  "Luiz",
		"prazo": "2 horas úteis",
	})
	if err != nil {
		panic(err)
	}
	// {{protocolo}} permanece intacto para preenchimento ou revisão humana.
	fmt.Println(msg)
}
```

---

## Persistência Multi-Banco e Migrations SQL

O módulo fornece:

- `NewMemoryStore()` — implementação thread-safe em memória para testes e protótipos.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption)` — persistência sobre `*sql.DB` sem CGO. Por padrão utiliza placeholders `?` (SQLite/MySQL); passe `WithPostgresPlaceholders()` para reescrever automaticamente para `$1, $2, ...` (PostgreSQL).
- `Migrations() fs.FS` — expõe via `//go:embed migrations/*.sql` o script `0001_create_companycontext_tables.sql` com as quatro tabelas multi-tenant e seus índices compostos:
  - `company_profiles`
  - `company_policies`
  - `company_ownership_rules`
  - `company_standard_replies`

Exemplo de leitura das migrações embutidas:

```go
migrationsFS := companycontext.Migrations()
ddl, err := fs.ReadFile(migrationsFS, "0001_create_companycontext_tables.sql")
```

---

## Referência Rápida da API

| Símbolo | Descrição |
| --- | --- |
| `NewService(store, opts...)` | Cria o serviço com suporte a `WithEventBus` e `WithClock`. |
| `SaveProfile` / `GetProfile` | Persiste e consulta o `CompanyProfile` do tenant atual. |
| `SavePolicy` / `GetPolicy` / `ListPolicies` / `DeletePolicy` | CRUD e filtragem de `BusinessPolicy`. |
| `SaveOwnershipRule` / `ListOwnershipRules` / `DeleteOwnershipRule` | CRUD da matriz `OwnershipRule`. |
| `ResolveOwner(ctx, text)` | Pontua regras ativas por `Keywords` e desempata por `Priority`. |
| `SaveStandardReply` / `GetStandardReplyBySlug` / `ListStandardReplies` | Gestão de `StandardReply`. |
| `RenderStandardReply(ctx, slug, vars)` | Renderiza placeholders `{{chave}}` com segurança. |
| `BuildAgentContext(ctx, opts)` | Compila o contexto institucional em Markdown com limite `MaxChars`. |
| `Migrations()` | Retorna `fs.FS` com `0001_create_companycontext_tables.sql`. |
| `ErrNotFound`, `ErrInvalidInput`, `ErrNilDB` | Erros sentinela do pacote. |

---

## Testes Offline

A suíte `companycontext_test.go` é 100% offline e não exige rede nem CGO:

```bash
go test -race -v ./modules/companycontext/...
```

Cobertura principal:

- Isolamento multi-tenant *fail-closed* (`tenant.ErrMissingTenant` e bloqueio entre tenants).
- CRUD e validação de perfil, políticas, regras de responsabilidade e respostas padrão.
- Pontuação por palavras-chave e desempate por prioridade em `ResolveOwner`.
- Renderização segura de placeholders em `RenderStandardReply`.
- Compilação e truncamento por `MaxChars` em `BuildAgentContext`.
- Migrações SQL embutidas (`Migrations()`) e rebind `?` / `$1` no `SQLStore`.
- Concorrência sob `-race`.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.

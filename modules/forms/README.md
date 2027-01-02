# `modules/forms`: Formulários Dinâmicos, Pesquisas, NPS e Captação de Leads em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/forms.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/forms)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `forms` (`github.com/promovaweb/go-sdk/modules/forms`) fornece um motor completo e multi-tenant *fail-closed* para formulários dinâmicos em múltiplas etapas, captação de leads com rastreamento UTM, briefings, onboarding, pesquisas de satisfação (NPS e CSAT) e quizzes com pontuação automática, construído exclusivamente sobre a biblioteca padrão do Go e os blocos internos do `go-sdk`.

## Visão Geral e Casos de Uso

Escolha `modules/forms` quando sua aplicação Go precisar de:

- **Captação de leads e landing pages:** formulários públicos ou autenticados com captura automática de `UTMSource`, `UTMMedium`, `UTMCampaign`, `Referrer` e `IP`, idempotência por `SubmissionKey` e proteção silenciosa contra bots via *honeypot*.
- **Formulários multi-step com lógica condicional (`ShowWhen`):** exiba e torne obrigatórios apenas os campos relevantes às respostas anteriores (`eq`, `neq`, `contains`, `in`, `not_empty`); campos ocultos nunca travam o envio nem inflam a pontuação.
- **Pesquisas oficiais de NPS (`0..10`) e CSAT (`1..5`):** cálculo exato de Net Promoter Score (`((Promotores - Detratores) * 100) / Total` na faixa `-100..100`) e média de satisfação sem distorção por submissões marcadas como `spam`.
- **Quizzes e diagnósticos comerciais:** associe `ScoreMap` às opções de resposta e receba o `TotalScore` calculado automaticamente em cada `Submission`.
- **Exportação segura e orquestração orientada a eventos:** exporte respostas em CSV protegido contra *CSV Formula Injection* via `infra/csv` e dispare fluxos de CRM, tickets, notificações ou agentes de IA ouvindo `forms.submission.created` no `runtime/events`.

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
go get github.com/promovaweb/go-sdk/modules/forms
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/forms`
- **Pacote Go:** `forms`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`core/identity`, `core/tenant`, `infra/csv`, `runtime/events`). Zero dependências de terceiros, zero `replace` e zero CGO.

---

## Arquitetura, Segurança e Regras de Domínio

### 1. Isolamento Multi-Tenant *Fail-Closed*

Todos os métodos de `Service` validam o tenant presente em `context.Context` por meio de `tenant.Require(ctx)` antes de tocar o `Store`. Chamadas sem tenant válido falham imediatamente com `tenant.ErrMissingTenant`. Slugs de formulário, chaves de idempotência (`SubmissionKey`) e listagens são isolados por `tenant_id`.

### 2. Avaliação Condicional (`ShowWhen`)

Cada `FormField` pode declarar `ShowWhen: &forms.ShowCondition{FieldKey, Operator, Value}` com os operadores:

- `eq`: valor respondido é igual a `Value` (ou item presente em `multi_select`).
- `neq`: valor respondido é diferente de `Value`.
- `contains`: texto contém a substring `Value` ou lista contém o item `Value`.
- `in`: valor respondido pertence à lista separada por vírgulas em `Value`.
- `not_empty`: o campo referenciado recebeu resposta não vazia.

Quando `ShowWhen` resulta em `false`, o campo fica oculto: **mesmo marcado com `Required: true`, ele não é exigido na submissão, não gera erro de validação e não pontua no `TotalScore`**.

### 3. Proteção Anti-Spam Silenciosa (*Honeypot*)

Ao configurar `HoneypotField` no formulário (por exemplo, `"website_trap"`), qualquer submissão cujo mapa `Answers` traga valor preenchido nessa chave (ou em `SubmitInput.HoneypotValue`) é gravada silenciosamente com `Status: "spam"`. O bot recebe resposta normal sem dicas de detecção, enquanto a submissão:

- não consome vagas de `MaxSubmissions`;
- não emite `forms.submission.created` no `runtime/events`;
- não entra no cálculo de NPS, médias ou `ExportSubmissionsCSV`.

### 4. Estrutura do Pacote

```text
modules/forms/
  doc.go                                   -> documentação do pacote Go
  types.go                                 -> Form, FormField, ShowCondition, Submission, FormAnalytics e erros
  service.go                               -> Service, validação tipada, ShowWhen, NPS, hooks e CSV
  store.go                                 -> interface Store e MemoryStore thread-safe
  sql_store.go                             -> SQLStore sobre *sql.DB (? para SQLite/MySQL e $1 para PostgreSQL)
  migrations.go                            -> Migrations() fs.FS via //go:embed
  migrations/0001_create_forms_tables.sql  -> DDL multi-tenant com índices compostos
```

---

## Exemplos de Uso

### 1. Captação Multi-Step com Lógica Condicional (`ShowWhen`) e Honeypot

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
)

func main() {
	svc := forms.NewService(forms.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:          "qualificacao-comercial",
		Title:         "Diagnóstico Comercial",
		Status:        forms.FormStatusPublished,
		HoneypotField: "company_fax_trap",
		Steps: []forms.FormStep{
			{Step: 1, Title: "Contato"},
			{Step: 2, Title: "Operação"},
		},
		Fields: []forms.FormField{
			{Key: "name", Label: "Nome completo", Type: forms.FieldText, Step: 1, Required: true},
			{Key: "email", Label: "E-mail corporativo", Type: forms.FieldEmail, Step: 1, Required: true},
			{
				Key:      "role",
				Label:    "Cargo",
				Type:     forms.FieldSelect,
				Step:     2,
				Required: true,
				Options:  []string{"founder", "cto", "other"},
			},
			{
				Key:      "role_other",
				Label:    "Descreva seu cargo",
				Type:     forms.FieldText,
				Step:     2,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "role",
					Operator: forms.OpEq,
					Value:    "other",
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	// Como role == "cto", o campo obrigatório role_other permanece oculto e não é exigido!
	sub, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "req-2027-0001",
		Answers: map[string]any{
			"name":  "Marina Costa",
			"email": "marina@empresa.com.br",
			"role":  "cto",
		},
		UTMSource:   "google",
		UTMMedium:   "cpc",
		UTMCampaign: "diagnostico-q1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Submissão %s gravada com status %s\n", sub.ID, sub.Status)
}
```

### 2. Pesquisa Oficial de NPS + Quiz Score + Analytics

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
)

func main() {
	svc := forms.NewService(forms.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:   "nps-trimestral",
		Title:  "Pesquisa NPS & Maturidade",
		Status: forms.FormStatusPublished,
		Fields: []forms.FormField{
			{Key: "nps", Label: "De 0 a 10, quanto você nos recomenda?", Type: forms.FieldNPS10, Required: true},
			{Key: "csat", Label: "Avalie nosso suporte (1..5)", Type: forms.FieldRating5, Required: true},
			{
				Key:      "automacao",
				Label:    "Estágio de automação",
				Type:     forms.FieldSelect,
				Required: true,
				Options:  []string{"inicial", "intermediario", "avancado"},
				ScoreMap: map[string]int64{
					"inicial":       10,
					"intermediario": 30,
					"avancado":      60,
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	_, _ = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"nps": 10, "csat": 5, "automacao": "avancado"},
	})
	_, _ = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"nps": 9, "csat": 4, "automacao": "intermediario"},
	})
	_, _ = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"nps": 5, "csat": 3, "automacao": "inicial"},
	})

	stats, err := svc.GetFormAnalytics(ctx, form.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Respostas: %d | NPS: %d | CSAT médio: %.1f | Score médio: %.1f\n",
		stats.TotalSubmissions, *stats.NPSScore, stats.AvgRating, stats.AvgScore)
}
```

### 3. Eventos Pós-Envio (`runtime/events`) e Exportação CSV Segura

```go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	subCh, _ := bus.Subscribe(ctx, forms.TopicSubmissionCreated)
	defer subCh.Close()

	svc := forms.NewService(
		forms.NewMemoryStore(),
		forms.WithEventBus(bus),
	)

	form, _ := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:   "contato-rapido",
		Title:  "Fale Conosco",
		Status: forms.FormStatusPublished,
		Fields: []forms.FormField{
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Required: true},
		},
	})

	_, _ = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers:   map[string]any{"email": "lead@cliente.com"},
		UTMSource: "newsletter",
	})

	ev := <-subCh.Events()
	fmt.Println("Evento recebido:", ev.Topic)

	var csvOut bytes.Buffer
	if err := svc.ExportSubmissionsCSV(ctx, form.ID, &csvOut); err != nil {
		panic(err)
	}
	fmt.Println(csvOut.String())
}
```

---

## Migrations SQL e `SQLStore`

O módulo embarca o DDL compatível com SQLite e PostgreSQL via `//go:embed`:

- `forms.Migrations() fs.FS` expõe `0001_create_forms_tables.sql`.
- Tabelas criadas: `forms` e `form_submissions`, ambas com `tenant_id NOT NULL` e índices compostos por `tenant_id`.
- `forms.NewSQLStore(db)` utiliza placeholders `?` (SQLite, MySQL, Cloudflare D1).
- `forms.NewSQLStore(db, forms.WithPostgresPlaceholders())` utiliza placeholders numerados `$1, $2, ...` (PostgreSQL).

```go
ddl, err := fs.ReadFile(forms.Migrations(), "0001_create_forms_tables.sql")
if err != nil {
	panic(err)
}
if _, err := db.ExecContext(ctx, string(ddl)); err != nil {
	panic(err)
}

store, err := forms.NewSQLStore(db, forms.WithPostgresPlaceholders())
if err != nil {
	panic(err)
}
svc := forms.NewService(store)
```

---

## Referência Rápida da API

- **Tipos de campo (`FieldType`):** `text`, `textarea`, `email`, `phone`, `number`, `select`, `multi_select`, `radio`, `checkbox`, `date`, `rating_5`, `nps_10`, `file`, `hidden`.
- **Operadores condicionais (`ConditionOperator`):** `eq`, `neq`, `contains`, `in`, `not_empty`.
- **Opções do `Service`:** `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithAttachmentUploader`, `WithOnSubmission`.
- **Gestão de formulários:** `CreateForm`, `GetForm`, `GetFormBySlug`, `UpdateForm`, `PublishForm`, `CloseForm`, `ListForms`.
- **Submissões e métricas:** `Submit`, `GetSubmission`, `ReviewSubmission`, `ListSubmissions`, `GetFormAnalytics`, `ExportSubmissionsCSV`, `IsFieldVisible`.
- **Tópicos `runtime/events`:** `forms.form.created`, `forms.form.updated`, `forms.form.published`, `forms.form.closed`, `forms.submission.created`.
- **Erros sentinela:** `ErrNotFound`, `ErrFormClosed`, `ErrMaxSubmissionsReached`, `ErrValidation`, `ErrDuplicateSubmission`, `ErrNilDB`.

---

## Testes Offline

```bash
go vet ./...
go test -race -v ./...
```

Todos os testes rodam 100% offline, sem CGO e sem rede, validando `MemoryStore` e `SQLStore` (`?` e `$1`) com detector de corrida (`-race`).

---

## Licença

MIT — consulte o arquivo [LICENSE](../../LICENSE) na raiz do repositório.

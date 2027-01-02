# Módulo `modules/forms`

O módulo `github.com/promovaweb/go-sdk/modules/forms` entrega gestão multi-tenant *fail-closed* de formulários dinâmicos em múltiplas etapas, pesquisas de satisfação (NPS `0..10` e CSAT `1..5`), quizzes com pontuação por opção (`ScoreMap`) e captação de leads com lógica condicional (`ShowWhen`), *honeypot* anti-spam, idempotência por `SubmissionKey`, exportação CSV segura sobre `infra/csv` e emissão de eventos no `runtime/events`.

## Visão Geral e Casos de Uso

Escolha `modules/forms` quando sua aplicação precisar de:

- **Captação de leads com rastreamento de aquisição**: registre respostas tipadas junto com `UTMSource`, `UTMMedium`, `UTMCampaign`, `Referrer` e `IP`, deduplicando reenvios por `SubmissionKey`.
- **Formulários multi-step com visibilidade condicional (`ShowWhen`)**: oculte ou exiba perguntas dinamicamente (`eq`, `neq`, `contains`, `in`, `not_empty`) garantindo que campos ocultos não sejam exigidos na validação.
- **Pesquisas de NPS e CSAT**: obtenha o cálculo oficial de Net Promoter Score (`((Promotores - Detratores) * 100) / Total`, `-100..100`), distribuição de respostas por opção e médias sem interferência de spam.
- **Quizzes e diagnósticos pontuados**: configure `ScoreMap` em campos de seleção, avaliação ou texto e receba o `TotalScore` em cada `Submission`.
- **Integrações pós-envio desacopladas**: escute `forms.submission.created` no `runtime/events.Bus` ou registre hooks `WithOnSubmission` para alimentar `modules/contacts`, `modules/crm`, `modules/tickets` ou `infra/notify`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/forms
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/forms`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/csv` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`.
- **Lógica condicional segura**: `IsFieldVisible` e `Submit` ignoram obrigatoriedade e pontuação de campos cujo `ShowWhen` não foi satisfeito.
- **Honeypot silencioso**: quando `HoneypotField` (ou `HoneypotValue`) vem preenchido, a submissão recebe `Status: "spam"` sem erro visível ao bot, sem descontar de `MaxSubmissions` e sem disparar eventos de negócio.
- **Proteção contra CSV Formula Injection**: `ExportSubmissionsCSV` utiliza `infra/csv` com `SanitizeFormulas: true`.

## Exemplos Completos de Código

### 1. Formulário com `ShowWhen`, pontuação e submissão

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := forms.NewService(forms.NewMemoryStore())

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:          "briefing-projeto",
		Title:         "Briefing Inicial",
		Status:        forms.FormStatusPublished,
		HoneypotField: "hp_url",
		Fields: []forms.FormField{
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Step: 1, Required: true},
			{
				Key:      "plano",
				Label:    "Plano desejado",
				Type:     forms.FieldSelect,
				Step:     1,
				Required: true,
				Options:  []string{"starter", "enterprise"},
				ScoreMap: map[string]int64{"starter": 10, "enterprise": 50},
			},
			{
				Key:      "sla_dedicado",
				Label:    "Requisitos de SLA dedicado",
				Type:     forms.FieldTextarea,
				Step:     2,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "plano",
					Operator: forms.OpEq,
					Value:    "enterprise",
				},
			},
			{Key: "nps", Label: "Expectativa (0..10)", Type: forms.FieldNPS10, Step: 2, Required: true},
		},
	})
	if err != nil {
		panic(err)
	}

	sub, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "sub-001",
		Answers: map[string]any{
			"email": "contato@cliente.com",
			"plano": "starter",
			"nps":   10,
		},
		UTMSource: "site",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(sub.ID, sub.Status, sub.TotalScore)
}
```

### 2. Analytics de NPS e Exportação CSV

```go
stats, err := svc.GetFormAnalytics(ctx, form.ID)
if err != nil {
	panic(err)
}
if stats.NPSScore != nil {
	fmt.Printf("NPS: %d (Promotores: %d, Neutros: %d, Detratores: %d)\n",
		*stats.NPSScore, stats.NPSPromoters, stats.NPSPassives, stats.NPSDetractors)
}

var buf bytes.Buffer
if err := svc.ExportSubmissionsCSV(ctx, form.ID, &buf); err != nil {
	panic(err)
}
```

## Persistência SQL e Migrations

```go
package main

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/promovaweb/go-sdk/modules/forms"
)

func setupFormsSQL(ctx context.Context, sqlDB *sql.DB) (*forms.Service, error) {
	ddl, err := fs.ReadFile(forms.Migrations(), "0001_create_forms_tables.sql")
	if err != nil {
		return nil, err
	}
	if _, err := sqlDB.ExecContext(ctx, string(ddl)); err != nil {
		return nil, err
	}

	store, err := forms.NewSQLStore(sqlDB, forms.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return forms.NewService(store), nil
}
```

## Referência Completa da API

- **Tipos principais:**
  - `Form`, `FormStatus`, `FormStep`, `FormField`, `FieldType`, `ShowCondition`, `ConditionOperator`.
  - `Submission`, `SubmissionStatus`, `FormAnalytics`, `AttachmentUpload`, `UploadedAttachment`, `AttachmentUploader`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithAttachmentUploader`, `WithOnSubmission`, `WithPostgresPlaceholders`.
- **Métodos de `Service`:**
  - `CreateForm`, `GetForm`, `GetFormBySlug`, `UpdateForm`, `PublishForm`, `CloseForm`, `ListForms`.
  - `Submit`, `GetSubmission`, `ReviewSubmission`, `ListSubmissions`, `GetFormAnalytics`, `ExportSubmissionsCSV`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `forms.form.created`, `forms.form.updated`, `forms.form.published`, `forms.form.closed`, `forms.submission.created`.
- **Erros sentinela:**
  - `ErrNotFound`, `ErrFormClosed`, `ErrMaxSubmissionsReached`, `ErrValidation`, `ErrDuplicateSubmission`, `ErrNilDB`.

## Testes Offline

```bash
cd modules/forms && go vet ./... && go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/forms/README.md)
- [Código-fonte](../../modules/forms/)

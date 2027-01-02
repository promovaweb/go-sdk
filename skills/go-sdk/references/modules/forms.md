# Referência: `modules/forms`

Motor multi-tenant *fail-closed* para formulários dinâmicos multi-step, pesquisas de satisfação (NPS `0..10` e CSAT `1..5`), quizzes com pontuação (`ScoreMap`) e captação de leads com lógica condicional `ShowWhen`, *honeypot* anti-spam, idempotência por `SubmissionKey`, exportação CSV segura e eventos em `runtime/events`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/forms
```

- **Pacote:** `forms`
- **Dependências:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`

## Quando usar e integrações

Use para landing pages de captação, briefings, onboarding em etapas, pesquisas oficiais de NPS e diagnósticos pontuados.

- **`runtime/events`**: escute `forms.submission.created` para sincronizar leads em `modules/contacts`, criar negócios em `modules/crm` ou abrir chamados em `modules/tickets`.
- **`modules/medialibrary`**: conecte uploads de campos `file` implementando `AttachmentUploader` (`WithAttachmentUploader`).
- **`infra/csv`**: `ExportSubmissionsCSV` já aplica sanitização automática contra *CSV Formula Injection*.

## Exemplo completo de uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := forms.NewService(forms.NewMemoryStore())

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:          "nps-clientes",
		Title:         "Pesquisa NPS",
		Status:        forms.FormStatusPublished,
		HoneypotField: "website_trap",
		Fields: []forms.FormField{
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Step: 1, Required: true},
			{Key: "nps", Label: "Recomendação (0..10)", Type: forms.FieldNPS10, Step: 1, Required: true},
			{
				Key:      "motivo_nota_baixa",
				Label:    "O que podemos melhorar?",
				Type:     forms.FieldTextarea,
				Step:     2,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "nps",
					Operator: forms.OpIn,
					Value:    "0,1,2,3,4,5,6",
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	// Para nps=10, motivo_nota_baixa fica oculto e não é exigido!
	sub, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "idem-01",
		Answers:       map[string]any{"email": "ana@cliente.com", "nps": 10},
		UTMSource:     "email",
	})
	if err != nil {
		panic(err)
	}

	stats, _ := svc.GetFormAnalytics(ctx, form.ID)
	var csvBuf bytes.Buffer
	_ = svc.ExportSubmissionsCSV(ctx, form.ID, &csvBuf)
	fmt.Println(sub.ID, *stats.NPSScore, csvBuf.Len())
}
```

## Principais tipos, opções e métodos

- **Tipos de campo (`FieldType`):** `text`, `textarea`, `email`, `phone`, `number`, `select`, `multi_select`, `radio`, `checkbox`, `date`, `rating_5`, `nps_10`, `file`, `hidden`.
- **Lógica condicional (`ShowCondition`):** operadores `eq`, `neq`, `contains`, `in`, `not_empty`.
- **Status:** `FormStatus` (`draft`, `published`, `closed`) e `SubmissionStatus` (`submitted`, `reviewed`, `spam`).
- **Tipos:** `Form`, `FormStep`, `FormField`, `Submission`, `FormAnalytics`, `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções `Service`:** `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithAttachmentUploader`, `WithOnSubmission`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Formulários: `CreateForm`, `GetForm`, `GetFormBySlug`, `UpdateForm`, `PublishForm`, `CloseForm`, `ListForms`.
  - Submissões e relatórios: `Submit`, `GetSubmission`, `ReviewSubmission`, `ListSubmissions`, `GetFormAnalytics`, `ExportSubmissionsCSV`.

## Eventos (`runtime/events.Bus`)

- `forms.form.created`, `forms.form.updated`, `forms.form.published`, `forms.form.closed`
- `forms.submission.created` (emitido apenas para submissões não-spam)

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrFormClosed`, `ErrMaxSubmissionsReached`
- `ErrValidation`, `ErrDuplicateSubmission`, `ErrNilDB`

## Migrations SQL & SQLStore

```go
store, err := forms.NewSQLStore(sqlDB, forms.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := forms.NewService(store)
// DDL embarcado disponível via forms.Migrations()
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/forms/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/forms.md

# `modules/onboarding`: Onboarding Dinâmico por Regras e Motor de Setup Wizard em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/onboarding.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/onboarding)

O pacote `onboarding` (`github.com/promovaweb/go-sdk/modules/onboarding`) oferece dois motores complementares para ativação de contas, checklists progressivos e configuração inicial guiada (*Setup Wizard*) em plataformas SaaS, CLIs e portais web multi-tenant em Go, construído sobre `core/tenant` (isolamento *fail-closed*), `core/identity` (auditoria de ator) e `runtime/events` (eventos em tempo real).

## Visão Geral

Produtos SaaS costumam precisar de duas experiências distintas durante a ativação do cliente:

1. **Checklist de Onboarding Dinâmico por Regras (`FlowDef` / `StepDef`):** acompanha o progresso contínuo de um sujeito polimórfico (`user`, `account`, `tenant` ou `custom`), combinando etapas concluídas manualmente com avaliadores em tempo real (`RuleEvaluator`), visibilidade condicional por plano ou perfil (`StepCondition`), pesos ponderados (`Weight int64`) e ocultação voluntária do checklist (`DismissFlow`).
2. **Motor de Setup Wizard Passo a Passo (`WizardDef` / `WizardSession`):** conduz jornadas estruturadas de configuração com campos declarativos (`WizardField`), validação por etapa (`Validator`), ramificação condicional (`NextStep`), salvamento de rascunho (`SaveDraft`), navegação bidirecional (`SubmitStep`, `PreviousStep`, `SkipWizardStep`), resumo de revisão (`GetReviewSummary`) e conclusão estritamente idempotente (`CompleteWizard`).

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
go get github.com/promovaweb/go-sdk/modules/onboarding
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/onboarding`
- **Pacote Go:** `onboarding`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk`:
  - `github.com/promovaweb/go-sdk/core/identity v0.40.0`
  - `github.com/promovaweb/go-sdk/core/tenant v0.40.0`
  - `github.com/promovaweb/go-sdk/runtime/events v0.40.0`
- **Zero dependências externas e zero CGO.**

---

## Arquitetura dos Dois Motores

### 1. Onboarding Dinâmico Orientado a Regras (`FlowDef`)

- **Sujeito Polimórfico (`Subject`):** permite rastrear checklists independentes por usuário (`SubjectUser`), conta (`SubjectAccount`), organização (`SubjectTenant`) ou entidade de domínio (`SubjectCustom`, ex.: loja, inbox, pipeline).
- **Pesos Ponderados (`Weight int64`):** `GetProgress` calcula `Percent` (`0..100` em `int64`) dividindo `CompletedWeight * 100 / TotalWeight` apenas sobre as etapas aplicáveis ao sujeito.
- **Etapas Condicionais (`StepCondition`):** ativa ou oculta etapas dinamicamente conforme atributos em tempo de execução (ex.: exigir configuração SAML SSO apenas quando `attrs["plan"] == "enterprise"`).
- **Avaliadores Automáticos (`RuleEvaluator`):** consulta o estado vivo do sistema (banco, cache ou atributos passados em `attrs`). Quando uma regra passa a retornar `true`, `GetProgress` grava a conclusão automaticamente e publica os eventos de progresso.
- **Recomendação Inteligente (`NextRecommendedStep`):** prioriza a primeira etapa `Required: true` ainda pendente na ordem configurada (`Order`), caindo para etapas opcionais pendentes apenas quando todas as obrigatórias já foram cumpridas.

### 2. Motor de Setup Wizard Passo a Passo (`WizardDef`)

- **Campos Tipados (`WizardField`):** suporta tipos como `text`, `textarea`, `number`, `boolean`, `select`, `multiselect` e `secret`, preenchimento automático de `DefaultValue` e verificação automática de `Required: true`.
- **Validação Contextual (`Validator`):** recebe tanto `stepAnswers` (respostas enviadas na submissão atual) quanto `allAnswers` (estado acumulado da sessão) para validações cruzadas.
- **Ramificação Condicional (`NextStep`):** função `func(allAnswers map[string]any) string` que decide para qual `StepKey` o wizard deve saltar com base nas respostas anteriores.
- **Histórico de Navegação (`PreviousStep`):** registra a trilha real visitada pelo usuário, garantindo que o botão *Voltar* (`Back`) retorne exatamente à etapa anterior que originou o salto condicional.
- **Rascunho Persistente (`SaveDraft`) e Retomada (`StartWizard`):** `StartWizard` retoma automaticamente qualquer sessão `in_progress` ativa do mesmo `(tenant_id, wizard_key, subject)`.
- **Conclusão Idempotente (`CompleteWizard`):** protegido contra cliques duplos ou requisições concorrentes — se a sessão já estiver `completed`, retorna imediatamente a sessão finalizada sem executar `OnComplete` duas vezes e sem duplicar eventos.

---

## Isolamento Multi-Tenant *Fail-Closed* e Eventos

Todas as operações de estado do `Service` invocam `tenant.Require(ctx)` antes de acessar o `Store`. Sem tenant válido no `context.Context`, o método falha imediatamente com `tenant.ErrMissingTenant`.

Quando configurado com `WithEventBus(bus)`, o serviço publica eventos em `runtime/events` enriquecidos com `tenant_id` e `actor_id` (quando há `identity.Actor` no contexto):

| Constante | Tópico | Quando é emitido |
| --- | --- | --- |
| `EventStepCompleted` | `onboarding.step.completed` | Conclusão inédita de etapa manual (`CompleteStep`) ou automática (`RuleEvaluator`). |
| `EventFlowCompleted` | `onboarding.flow.completed` | Quando todas as etapas aplicáveis do fluxo deixam de estar pendentes pela primeira vez. |
| `EventWizardStepSubmitted` | `onboarding.wizard.step_submitted` | A cada `SubmitStep` aprovado na validação do Setup Wizard. |
| `EventWizardCompleted` | `onboarding.wizard.completed` | Na primeira execução bem-sucedida de `CompleteWizard`. |

---

## Exemplos de Uso

### 1. Checklist de Onboarding Dinâmico com Pesos, Condições e `RuleEvaluator`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/onboarding"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := onboarding.NewService(
		onboarding.NewMemoryStore(),
		onboarding.WithEventBus(bus),
	)

	err := svc.RegisterFlow(onboarding.FlowDef{
		Key:         "account-activation",
		Title:       "Ativação da Conta",
		Description: "Configure os pilares essenciais da sua operação.",
		Steps: []onboarding.StepDef{
			{
				Key:       "profile",
				Title:     "Completar perfil da empresa",
				Group:     "fundacao",
				Weight:    20,
				Required:  true,
				Order:     1,
				ActionURL: "/settings/company",
			},
			{
				Key:       "connect-orkesio",
				Title:     "Conectar WhatsApp via Orkesio",
				Group:     "canais",
				Weight:    50,
				Required:  true,
				Order:     2,
				ActionURL: "/integrations/orkesio",
				Evaluator: func(_ context.Context, _ onboarding.Subject, attrs map[string]any) (bool, error) {
					connected, _ := attrs["orkesio_connected"].(bool)
					return connected, nil
				},
			},
			{
				Key:      "invite-team",
				Title:    "Convidar membros da equipe",
				Group:    "equipe",
				Weight:   30,
				Required: false,
				Order:    3,
			},
			{
				Key:      "configure-sso",
				Title:    "Configurar login corporativo SAML",
				Group:    "seguranca",
				Weight:   40,
				Required: true,
				Order:    4,
				Condition: func(_ onboarding.Subject, attrs map[string]any) bool {
					return attrs["plan"] == "enterprise"
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_01", TenantID: "acme"})
	subject := onboarding.Subject{Kind: onboarding.SubjectAccount, ID: "acc_900"}

	// Conclui manualmente a primeira etapa e pula a etapa opcional de convite.
	_ = svc.CompleteStep(ctx, "account-activation", subject, "profile")
	_ = svc.SkipStep(ctx, "account-activation", subject, "invite-team")

	// Avalia o progresso em tempo real: orkesio_connected=true satisfaz o RuleEvaluator!
	progress, err := svc.GetProgress(ctx, "account-activation", subject, map[string]any{
		"plan":              "pro",
		"orkesio_connected": true,
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Progresso: %d%% (%d/%d) | Completo: %v\n",
		progress.Percent, progress.CompletedWeight, progress.TotalWeight, progress.IsComplete)
}
```

### 2. Motor de Setup Wizard com Ramificação Condicional, Rascunho e Revisão

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/onboarding"
)

func main() {
	svc := onboarding.NewService(onboarding.NewMemoryStore())

	err := svc.RegisterWizard(onboarding.WizardDef{
		Key:         "workspace-setup",
		Title:       "Configuração Inicial do Workspace",
		Description: "Passo a passo guiado para provisionar seu ambiente.",
		Steps: []onboarding.WizardStepDef{
			{
				Key:   "organization",
				Title: "Identificação",
				Fields: []onboarding.WizardField{
					{Key: "org_name", Label: "Nome da Organização", Type: onboarding.FieldTypeText, Required: true},
					{Key: "enable_whatsapp", Label: "Habilitar WhatsApp?", Type: onboarding.FieldTypeBoolean},
				},
				NextStep: func(allAnswers map[string]any) string {
					if enabled, _ := allAnswers["enable_whatsapp"].(bool); enabled {
						return "whatsapp-inbox"
					}
					return "finish-prefs"
				},
			},
			{
				Key:   "whatsapp-inbox",
				Title: "Configurar Inbox Orkesio",
				Fields: []onboarding.WizardField{
					{Key: "inbox_id", Label: "Inbox ID", Type: onboarding.FieldTypeText, Required: true},
				},
			},
			{
				Key:   "finish-prefs",
				Title: "Preferências Regionais",
				Fields: []onboarding.WizardField{
					{
						Key:          "timezone",
						Label:        "Fuso Horário",
						Type:         onboarding.FieldTypeSelect,
						Required:     true,
						DefaultValue: "America/Sao_Paulo",
					},
				},
			},
		},
		OnComplete: func(_ context.Context, session onboarding.WizardSession) error {
			fmt.Printf("Provisionando workspace %v para %s...\n",
				session.Answers["org_name"], session.Subject.ID)
			return nil
		},
	})
	if err != nil {
		panic(err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	subj := onboarding.Subject{Kind: onboarding.SubjectUser, ID: "usr_77"}

	// Inicia sessão e grava um rascunho parcial antes de sair da página.
	sess, _ := svc.StartWizard(ctx, "workspace-setup", subj)
	_, _ = svc.SaveDraft(ctx, sess.ID, map[string]any{"org_name": "Acme Brasil"})

	// Submete a 1ª etapa com enable_whatsapp=false -> salta direto para "finish-prefs".
	sess, _ = svc.SubmitStep(ctx, sess.ID, map[string]any{
		"org_name":        "Acme Brasil",
		"enable_whatsapp": false,
	})
	fmt.Println("Etapa atual após ramificação:", sess.CurrentStepKey) // finish-prefs

	// Submete a última etapa, inspeciona o resumo e conclui de forma idempotente.
	_, _ = svc.SubmitStep(ctx, sess.ID, map[string]any{"timezone": "America/Sao_Paulo"})
	summary, _ := svc.GetReviewSummary(ctx, sess.ID)
	fmt.Println("Pronto para concluir:", summary.CanComplete)

	done, _ := svc.CompleteWizard(ctx, sess.ID)
	// Chamadas repetidas não reexecutam OnComplete!
	_, _ = svc.CompleteWizard(ctx, sess.ID)
	fmt.Println("Status final:", done.Status)
}
```

### 3. Persistência SQL (`SQLStore`) com SQLite/MySQL (`?`) ou PostgreSQL (`$1`)

```go
package main

import (
	"database/sql"
	"io/fs"

	"github.com/promovaweb/go-sdk/modules/onboarding"
)

func setupOnboardingSQL(db *sql.DB, isPostgres bool) (*onboarding.Service, error) {
	// 1. Carrega o DDL oficial embutido no binário.
	ddlBytes, err := fs.ReadFile(onboarding.Migrations(), "0001_create_onboarding_tables.sql")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(string(ddlBytes)); err != nil {
		return nil, err
	}

	// 2. Instancia o SQLStore com o dialeto de placeholders adequado.
	var opts []onboarding.SQLStoreOption
	if isPostgres {
		opts = append(opts, onboarding.WithPostgresPlaceholders())
	}
	store, err := onboarding.NewSQLStore(db, opts...)
	if err != nil {
		return nil, err
	}

	return onboarding.NewService(store), nil
}
```

---

## Persistência Multi-Banco e Migrations SQL

O pacote inclui três tabelas multi-tenant em `migrations/0001_create_onboarding_tables.sql`, expostas por `onboarding.Migrations() fs.FS`:

1. **`onboarding_step_states`**: chave primária composta `(tenant_id, flow_key, subject_kind, subject_id, step_key)` e índices `(tenant_id, flow_key, subject_kind, subject_id)` e `(tenant_id, flow_key, status)`.
2. **`onboarding_flow_dismissals`**: chave primária composta `(tenant_id, flow_key, subject_kind, subject_id)` e índice `(tenant_id, subject_kind, subject_id)`.
3. **`onboarding_wizard_sessions`**: chave primária composta `(tenant_id, id)` e índice `(tenant_id, wizard_key, subject_kind, subject_id, status, updated_at DESC)` para retomada rápida de sessões `in_progress`.

---

## Referência Rápida da API

| Símbolo | Descrição |
| --- | --- |
| `NewService(store, opts...)` | Cria o coordenador com `WithEventBus` e `WithClock`. |
| `RegisterFlow(def)` / `GetFlowDef(key)` | Registra e consulta definições de fluxos dinâmicos. |
| `CompleteStep` / `SkipStep` / `ResetStep` | Altera manualmente o estado de etapas por sujeito. |
| `DismissFlow(ctx, flowKey, subject)` | Oculta visualmente o checklist registrando `DismissedAt`. |
| `GetProgress(ctx, flowKey, subject, attrs)` | Calcula `Percent` ponderado (`0..100`), avalia `RuleEvaluator` e recomenda a próxima etapa. |
| `RegisterWizard(def)` / `GetWizardDef(key)` | Registra e consulta definições de Setup Wizards. |
| `StartWizard` / `GetWizard` / `SaveDraft` | Inicia, retoma, lê e salva rascunho de `WizardSession`. |
| `SubmitStep` / `PreviousStep` / `SkipWizardStep` | Navega pelas etapas respeitando `Validator`, `Skippable` e `NextStep`. |
| `GetReviewSummary(ctx, sessionID)` | Retorna resumo estruturado das etapas ativas antes da conclusão. |
| `CompleteWizard(ctx, sessionID)` | Executa `OnComplete` de modo estritamente idempotente e finaliza a sessão. |
| `NewMemoryStore()` / `NewSQLStore(db, opts...)` | Persistência em memória thread-safe ou SQL (`?` e `$1`). |
| `Migrations()` | Retorna `fs.FS` com `0001_create_onboarding_tables.sql`. |

---

## Testes Offline

A suíte `onboarding_test.go` roda 100% offline, sem rede e sem CGO:

```bash
go test -race -v ./modules/onboarding/...
```

Cobertura validada:

- Etapas manuais (`CompleteStep`, `SkipStep`, `ResetStep`) combinadas com `RuleEvaluator` em tempo real.
- Cálculo ponderado por `Weight int64`, etapas condicionais (`StepCondition`) e `DismissFlow`.
- Ciclo completo do Setup Wizard (`StartWizard`, retomada ativa, `SaveDraft`, `SubmitStep`, `PreviousStep`, `SkipWizardStep`, ramificação condicional `NextStep`, `GetReviewSummary` e `CompleteWizard` idempotente sob chamadas concorrentes).
- Publicação de eventos em `runtime/events`.
- `Migrations() fs.FS` e `SQLStore` tanto com `?` quanto com `$1` (`WithPostgresPlaceholders()`).
- Isolamento multi-tenant *fail-closed* e ausência de *data races* sob `-race`.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.

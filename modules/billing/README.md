# `modules/billing`: Suíte Financeira Headless Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing)

O módulo `modules/billing` fornece uma suíte financeira headless completa em modo fail-closed multi-tenant: assinaturas, compras avulsas, add-ons, períodos de trial, cota gratuita (Free Tier e Grants), entitlements e cotas, log de consumo, faturas próprias (com HTML pronto para PDF), reembolsos, notas de crédito, cupons, auditoria financeira e sujeito cobrável polimórfico (conta/equipe, usuário individual ou modelo misto).

Todos os valores monetários são representados exclusivamente em `int64` centavos.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/billing`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `core/identity`, `core/tenant` e `runtime/events` (zero dependências externas).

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

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := billing.NewService(
		billing.NewMemoryStore(),
		billing.WithEventBus(bus),
	)
	svc.RegisterGateway(billing.NewManualGateway("manual"))

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: identity.TypeUser})

	plan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:               "pro-anual",
		Name:               "Pro Anual",
		PriceCents:         99000,
		BillingInterval:    billing.IntervalYear,
		QuotaResetInterval: billing.IntervalMonth,
		Features:           map[string]bool{"sso": true},
		Quotas: map[string]billing.QuotaRule{
			"api_calls": {Metric: "api_calls", Limit: 10000, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_acme"}
	sub, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: subj,
		PlanID:  plan.ID,
		Gateway: "manual",
	})
	if err != nil {
		log.Fatal(err)
	}

	inv, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		log.Fatal(err)
	}

	htmlDoc, err := billing.RenderInvoiceHTML(inv, nil, "Promovaweb")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Assinatura %s | Fatura %s | HTML %d bytes\n", sub.ID, inv.Number, len(htmlDoc))
}
```

---

## Referência da API

### Sujeito Polimórfico e `Resolver`

- **`Subject`**: `{Kind: SubjectAccount | SubjectUser | SubjectCustom, ID: string}`.
- **`Resolver`**: resolve `HasFeature`, `GetLimit` e `Consume` combinando `userSub` e `accountSub` via `ResolutionPolicy`:
  - `FeatureScope`: `ScopeAccountOnly`, `ScopeUserOnly`, `ScopeEither`.
  - `QuotaSource`: `QuotaSourceAccountOnly`, `QuotaSourceUserOnly`, `QuotaSourceUserThenAccount`, `QuotaSourceAccountThenUser`.

### Ordem de Consumo de Cotas (`ConsumeQuota`)

1. Grants gratuitos (`AllowanceGrant`), consumidos em ordem FIFO pela data de expiração mais próxima.
2. Franquia do plano ativo (incluindo `TrialQuotas`, add-ons e `EntitlementOverride`).
3. Hook opcional `CreditsDebitFunc` (quando `CreditsPerUnit > 0`).
4. Política da regra: `QuotaOverage`, `QuotaSoftCap` ou `QuotaHardCap` (`ErrQuotaExceeded`).

### Faturas, HTML para PDF e Reembolsos

- `GenerateInvoice`, `PurchaseOneTime`, `MarkInvoicePaid` (idempotente), `MarkInvoiceFailed` (ativa `past_due` e `GracePeriodEnd`).
- `RenderInvoiceHTML(inv, profile, issuerName)` gera HTML responsivo com `@page` pronto para conversão em PDF.
- `RefundInvoice` suporta reembolso parcial ou total e emite automaticamente uma `CreditNote`.

### Eventos (SSE via `runtime/events`)

- `billing.subscription.created`, `billing.subscription.updated`, `billing.subscription.past_due`, `billing.subscription.canceled`
- `billing.invoice.created`, `billing.invoice.paid`, `billing.payment.failed`, `billing.refund.created`
- `billing.quota.soft_exceeded`, `billing.quota.exceeded`, `billing.usage.recorded`

### Middlewares HTTP e Scheduler

- Middlewares: `RequireActiveSubscription(extractor)` (HTTP 402) e `RequireFeature(extractor, feature)` (HTTP 403).
- Hooks de scheduler: `ProcessTrialExpirations`, `ProcessDunning`, `ResetQuotaCycles`.

### Migrations SQL & SQLStore

O módulo embute suas migrations SQL (compatíveis com PostgreSQL e SQLite, prontas para `infra/db.Migrator`, com valores monetários 100% em `BIGINT` centavos) e oferece `SQLStore` sobre `*sql.DB` puro (zero CGO):

```go
store, err := billing.NewSQLStore(db, billing.WithPostgresPlaceholders()) // omita para SQLite (?)
if err != nil {
	log.Fatal(err)
}
svc := billing.NewService(store)

// Migrations embutidas (fs.FS) prontas para infra/db.Migrator:
mfs := billing.Migrations()
_ = mfs
```

- `Migrations() fs.FS`: retorna os arquivos SQL embutidos em `migrations/*.sql` cobrindo `products`, `plans`, `addons`, `billing_profiles`, `payment_methods`, `subscriptions`, `trial_redemptions`, `allowance_grants`, `entitlements`, `usage_logs`, `invoices`, `refunds`, `credit_notes`, `coupons`, `audit_logs` e `billing_sequences`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`: implementa `Store` com isolamento por `tenant_id`.
- `WithPostgresPlaceholders() SQLOption`: converte placeholders `?` para `$1, $2, ...`.
- `ErrNilDB`: erro retornado quando `db == nil`.

---


---

## Guia de Integração e Boas Práticas

O módulo `modules/billing` (`github.com/promovaweb/go-sdk/modules/billing`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `CheckoutRequest`, `CheckoutResult`, `GatewaySubRequest`, `GatewaySubResult`, `GatewaySubUpdate`, `Gateway`, `CreditsGrantFunc`, `CreditsDebitFunc`, `ManualGatewayCall`, `ManualGateway`, `ResolutionPolicy`, `Resolver`, `ServiceOption`, `Service`, `SubscribeRequest`, `ChangePlanResult`, `OneTimePurchaseRequest`, `SubjectExtractor`.
- **Opções `With*`:** `WithEventBus`, `WithClock`, `WithGracePeriod`, `WithCreditsHooks`, `WithPostgresPlaceholders`.
- **Construtores e funções:** `NewManualGateway`, `FormatCents`, `RenderInvoiceHTML`, `Migrations`, `NewResolver`, `NewService`, `NewSQLStore`, `NewMemoryStore`, `AdvancePeriod`.
- **Métodos principais:** `Name`, `Calls`, `EnsureCustomer`, `CreateCheckout`, `CreateSubscription`, `UpdateSubscription`, `CancelSubscription`, `RefundPayment`, `HasFeature`, `GetLimit`, `Consume`, `RegisterGateway`, `UpsertPlan`, `GetPlan`, `ListPlans`, `UpsertAddOn`.
- **Erros sentinela:** `ErrNilDB`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/modules/billing`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Aplique as migrations SQL embutidas via `Migrations()` antes de iniciar os workers.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd modules/billing && GOWORK=off go vet ./...
cd modules/billing && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


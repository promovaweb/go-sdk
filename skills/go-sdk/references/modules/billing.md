# Referência: `modules/billing`

Motor financeiro headless multi-tenant fail-closed para assinaturas, compras avulsas, add-ons, trials, Free Tier, grants, entitlements, cotas, faturas próprias com HTML para PDF, reembolsos, cupons e auditoria financeira. Valores monetários sempre em `int64` centavos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/billing
```

- **Pacote:** `billing`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para monetização SaaS com planos, cotas, overages, modelos mistos (usuário + equipe via `Resolver`) e múltiplos gateways desacoplados.

- **Gateways:** `modules/billing/gateway/asaas` e `modules/billing/gateway/stripe` via `svc.RegisterGateway(gw)`.
- **`modules/credits`**: conecte `WithCreditsHooks(grant, debit)` para débito automático após franquia/grants.
- **`modules/medialibrary` / `modules/knowledge`**: imponha cotas de armazenamento e consultas.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	svc := billing.NewService(
		billing.NewMemoryStore(),
		billing.WithEventBus(bus),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	plan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "pro",
		Name:       "Pro",
		PriceCents: 9900,
		Features:   map[string]bool{"export_pdf": true},
		Quotas: map[string]billing.QuotaRule{
			"ai_runs": {Metric: "ai_runs", Limit: 100, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"}
	if _, err := svc.Subscribe(ctx, billing.SubscribeRequest{Subject: subj, PlanID: plan.ID}); err != nil {
		log.Fatal(err)
	}

	res, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "ai_runs", Quantity: 1})
	if err != nil {
		log.Fatal(err)
	}
	inv, err := svc.GenerateInvoice(ctx, subj)
	if err != nil {
		log.Fatal(err)
	}
	html, err := svc.RenderInvoiceHTML(ctx, inv.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res, inv.ID, len(html))
}
```

## Principais tipos, opções e métodos

- **Regras práticas:**
  - Centavos em `int64`: nunca use `float64` para valores monetários.
  - PCI-safe: `BillingProfile` e `PaymentMethod` nunca armazenam PAN ou CVV.
  - Ordem de consumo em `ConsumeQuota`: grants FIFO por expiração -> franquia do plano -> `CreditsDebitFunc` -> política (`hard_cap`, `soft_cap`, `overage`).
- **Sujeitos e planos:** `Subject` (`SubjectAccount`, `SubjectUser`, `SubjectCustom`), `Plan`, `QuotaRule` (`QuotaHardCap`), `SubscribeRequest`, `ConsumeRequest`, `Resolver`.
- **Opções `Service`:** `WithEventBus(bus)`, `WithCreditsHooks(grant, debit)`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders()`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Catálogo e perfis: `UpsertPlan`, `GetPlan`, `ListPlans`, `UpsertAddOn`, `UpsertCoupon`, `UpsertBillingProfile`, `GetBillingProfile`, `AddPaymentMethod`.
  - Assinaturas: `Subscribe`, `ExtendTrial`, `ChangePlan`, `UpdateQuantity`, `AddSubscriptionAddOn`, `CancelSubscription`, `PauseSubscription`, `ResumeSubscription`.
  - Faturas e reembolsos: `PurchaseOneTime`, `GenerateInvoice`, `RenderInvoiceHTML`, `MarkInvoicePaid`, `MarkInvoiceFailed`, `RefundInvoice`.
  - Entitlements e cotas: `GrantAllowance`, `SetOverride`, `HasFeature`, `GetLimit`, `CheckQuota`, `ConsumeQuota`, `NewResolver(svc, policy)`.
  - Operação e auditoria: `ListUsage`, `SummarizeUsage`, `ListAuditLogs`, `GetBillingOverview`, `ProcessTrialExpirations`, `ProcessDunning`, `ResetQuotaCycles`.
- **Middlewares HTTP:** `RequireActiveSubscription`, `RequireFeature`.

## Erros sentinela

- `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, billing.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := billing.NewSQLStore(sqlDB, billing.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := billing.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules billing --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/billing/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/billing.md

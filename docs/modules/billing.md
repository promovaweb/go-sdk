# Módulo `modules/billing`

O módulo `github.com/promovaweb/go-sdk/modules/billing` implementa uma suíte financeira headless multi-tenant em modo fail-closed para assinaturas, compras avulsas, add-ons, trials, Free Tier, grants gratuitos, entitlements, cotas, log de consumo, faturas próprias com HTML pronto para PDF, reembolsos, cupons e auditoria financeira.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/billing
```

## Garantias de Arquitetura

- **Fail-closed por tenant**: todas as operações de `Service` validam o tenant ativo via `tenant.Require(ctx)`.
- **Precisão monetária em `int64`**: todos os valores financeiros, descontos, overages e prorations usam `int64` centavos, sem `float64`.
- **Sujeito polimórfico**: cobrança por conta/equipe (`SubjectAccount`), usuário individual (`SubjectUser`), entidade customizada (`SubjectCustom`) ou modelo misto via `Resolver`.
- **PCI-safe**: `BillingProfile` e `PaymentMethod` armazenam apenas dados fiscais e tokens/metadados de pagamento.

## Exemplo de Uso

```go
svc := billing.NewService(
	billing.NewMemoryStore(),
	billing.WithEventBus(bus),
)

ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	log.Fatal(err)
}

freePlan, _ := svc.UpsertPlan(ctx, billing.Plan{
	Code:       "free",
	Name:       "Free Tier",
	PriceCents: 0,
	Quotas: map[string]billing.QuotaRule{
		"docs": {Metric: "docs", Limit: 50, Policy: billing.QuotaHardCap},
	},
	Active: true,
})

subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"}
_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{
	Subject: subj,
	PlanID:  freePlan.ID,
})

res, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{
	Metric:   "docs",
	Quantity: 1,
})
```

## Operações Principais

- **Catálogo e Perfis**: `UpsertPlan`, `GetPlan`, `ListPlans`, `UpsertAddOn`, `UpsertCoupon`, `UpsertBillingProfile`, `GetBillingProfile`, `AddPaymentMethod`.
- **Assinaturas**: `Subscribe`, `ExtendTrial`, `ChangePlan` (com proration em `int64`), `UpdateQuantity`, `AddSubscriptionAddOn`, `CancelSubscription`, `PauseSubscription`, `ResumeSubscription`.
- **Faturas e Reembolsos**: `PurchaseOneTime`, `GenerateInvoice`, `RenderInvoiceHTML`, `MarkInvoicePaid`, `MarkInvoiceFailed`, `RefundInvoice`.
- **Entitlements e Cotas**: `GrantAllowance`, `SetOverride`, `HasFeature`, `GetLimit`, `CheckQuota`, `ConsumeQuota`, `Resolver`.
- **Observabilidade e Operação**: `ListUsage`, `SummarizeUsage`, `ListAuditLogs`, `GetBillingOverview`, `ProcessTrialExpirations`, `ProcessDunning`, `ResetQuotaCycles`.
- **HTTP**: `RequireActiveSubscription` e `RequireFeature`.

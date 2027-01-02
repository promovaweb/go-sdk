# Usar `modules/billing`

O módulo `github.com/promovaweb/go-sdk/modules/billing` fornece uma suíte financeira headless multi-tenant com assinaturas, compras avulsas, add-ons, trial, Free Tier, grants, cotas, faturas com HTML para PDF, reembolsos, cupons, auditoria e sujeito cobrável polimórfico.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/billing
```

## Fluxo Padrão

1. Anexe o tenant no contexto com `tenant.WithTenant` e, opcionalmente, o ator com `identity.WithActor`.
2. Instancie `billing.NewService(store, billing.WithEventBus(bus), billing.WithCreditsHooks(grant, debit))`.
3. Registre gateways de pagamento com `svc.RegisterGateway(gw)` (planos com `PriceCents == 0` funcionam sem gateway).
4. Cadastre planos (`UpsertPlan`), add-ons (`UpsertAddOn`) e cupons (`UpsertCoupon`).
5. Crie assinaturas com `Subscribe` ou vendas avulsas com `PurchaseOneTime`.
6. Avalie permissões e consuma cotas com `HasFeature`, `CheckQuota`, `ConsumeQuota` ou `billing.NewResolver(svc, policy)` para modelos mistos (usuário + equipe).
7. Gere faturas com `GenerateInvoice`, renderize HTML pronto para PDF com `RenderInvoiceHTML` e processe pagamentos/reembolsos com `MarkInvoicePaid` e `RefundInvoice`.

```go
svc := billing.NewService(billing.NewMemoryStore())
ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	return err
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
	return err
}

subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"}
_, err = svc.Subscribe(ctx, billing.SubscribeRequest{
	Subject: subj,
	PlanID:  plan.ID,
})
```

## Regras Práticas

- **Centavos em `int64`**: nunca use `float64` para valores monetários.
- **Fail-closed**: toda chamada ao `Service` exige tenant válido no contexto (`tenant.ErrMissingTenant`).
- **Ordem de consumo**: `ConsumeQuota` consome automaticamente grants FIFO por expiração -> franquia do plano -> `CreditsDebitFunc` -> política (`hard_cap`, `soft_cap`, `overage`).
- **Rotinas agendadas**: conecte `ProcessTrialExpirations`, `ProcessDunning` e `ResetQuotaCycles` ao seu scheduler periódico.

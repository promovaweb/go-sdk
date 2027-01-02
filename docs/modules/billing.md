# Módulo `modules/billing`

O módulo `github.com/promovaweb/go-sdk/modules/billing` implementa um motor financeiro headless multi-tenant em modo fail-closed para assinaturas, compras avulsas, add-ons, trials, Free Tier, grants gratuitos, entitlements, cotas, log de consumo, faturas próprias com HTML pronto para PDF, reembolsos, cupons e auditoria financeira.

## Visão Geral e Casos de Uso

Escolha `modules/billing` quando sua aplicação precisar de:

- **Assinaturas e cobranças SaaS em Go**: gerencie planos, add-ons, cupons, trials, upgrades/downgrades com proration exata em centavos.
- **Entidades cobráveis flexíveis**: cobre por conta/equipe (`SubjectAccount`), usuário individual (`SubjectUser`), entidade customizada (`SubjectCustom`) ou modelo misto via `Resolver`.
- **Entitlements e cotas nativas**: controle limites, overrides e políticas `QuotaHardCap` diretamente no serviço de billing.
- **Gateways desacoplados**: conecte Asaas (`modules/billing/gateway/asaas`), Stripe (`modules/billing/gateway/stripe`) ou implemente seu próprio gateway sem alterar o domínio.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/billing`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` validam o tenant ativo via `tenant.Require(ctx)`.
- **Precisão monetária em `int64`**: todos os valores financeiros, descontos, overages e prorations usam `int64` centavos, sem `float64`.
- **PCI-safe**: `BillingProfile` e `PaymentMethod` armazenam apenas dados fiscais e tokens/metadados de pagamento — nunca PAN ou CVV.
- **Middleware HTTP pronto**: `RequireActiveSubscription` e `RequireFeature` protegem rotas HTTP com base no estado real da assinatura.

## Exemplos Completos de Código

### 1. Setup básico com plano Free Tier e consumo de cota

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

	freePlan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "free",
		Name:       "Free Tier",
		PriceCents: 0,
		Quotas: map[string]billing.QuotaRule{
			"docs": {Metric: "docs", Limit: 50, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"}
	if _, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: subj,
		PlanID:  freePlan.ID,
	}); err != nil {
		log.Fatal(err)
	}

	res, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{
		Metric:   "docs",
		Quantity: 1,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res)
}
```

### 2. Geração de fatura HTML e registro de pagamento

```go
inv, err := svc.GenerateInvoice(ctx, subj)
if err != nil {
	return err
}

html, err := svc.RenderInvoiceHTML(ctx, inv.ID)
if err != nil {
	return err
}

paid, err := svc.MarkInvoicePaid(ctx, inv.ID, "gw_ref_123")
if err != nil {
	return err
}
_ = html
_ = paid
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/billing"
)

func setupBillingSQL(ctx context.Context, sqlDB *sql.DB) (*billing.Service, error) {
	migrator := db.NewMigrator(sqlDB, billing.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := billing.NewSQLStore(sqlDB, billing.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return billing.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules billing --format laravel
```

## Referência Completa da API

- **Catálogo e Perfis:**
  - `UpsertPlan`, `GetPlan`, `ListPlans`, `UpsertAddOn`, `UpsertCoupon`, `UpsertBillingProfile`, `GetBillingProfile`, `AddPaymentMethod`.
- **Assinaturas:**
  - `Subscribe`, `ExtendTrial`, `ChangePlan`, `UpdateQuantity`, `AddSubscriptionAddOn`, `CancelSubscription`, `PauseSubscription`, `ResumeSubscription`.
- **Faturas e Reembolsos:**
  - `PurchaseOneTime`, `GenerateInvoice`, `RenderInvoiceHTML`, `MarkInvoicePaid`, `MarkInvoiceFailed`, `RefundInvoice`.
- **Entitlements e Cotas:**
  - `GrantAllowance`, `SetOverride`, `HasFeature`, `GetLimit`, `CheckQuota`, `ConsumeQuota`, `Resolver`.
- **Observabilidade e Operação:**
  - `ListUsage`, `SummarizeUsage`, `ListAuditLogs`, `GetBillingOverview`, `ProcessTrialExpirations`, `ProcessDunning`, `ResetQuotaCycles`.
- **Middlewares HTTP:**
  - `RequireActiveSubscription`, `RequireFeature`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/billing && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/billing/README.md)
- [Gateway Asaas](./billing-asaas.md)
- [Gateway Stripe](./billing-stripe.md)
- [Código-fonte](../../modules/billing/)

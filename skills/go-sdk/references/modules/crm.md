# Usar `modules/crm`

O módulo `github.com/promovaweb/go-sdk/modules/crm` fornece uma suíte de CRM comercial headless multi-tenant com empresas, pipelines, estágios (com `RottenDays`), deals, propostas com HTML para PDF, atividades comerciais, timeline 360 e forecast/analytics em `int64` centavos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

## Fluxo Padrão

1. Anexe o tenant no contexto com `tenant.WithTenant` e, opcionalmente, o ator com `identity.WithActor`.
2. Instancie `crm.NewService(store, crm.WithEventBus(bus), crm.WithClock(clock))` usando `NewMemoryStore()` ou `NewSQLStore(db)`.
3. Crie pipelines (`CreatePipeline`) e estágios (`AddStage`) definindo `Probability` (0..100), `Kind` (`open`/`won`/`lost`) e `RottenDays`.
4. Cadastre empresas (`CreateCompany`), vincule contatos (`LinkContact`) e crie oportunidades (`CreateDeal`).
5. Vincule conversas de chat (`LinkConversation`), mova estágios (`MoveStage`), transfira (`MoveToPipeline`) ou clone deals entre funis (`CloneToPipeline`, ex.: Vendas -> Onboarding).
6. Gere propostas (`CreateProposal`), renderize HTML pronto para `infra/pdf` (`RenderProposalHTML`), registre visualizações (`RecordProposalView`) e aceite (`AcceptProposal`, que atualiza `Deal.ValueCents` automaticamente).
7. Consulte `GetTimeline` para visão 360 unificada, `ListRottenDeals` para deals estagnados e `GetForecast`/`GetPipelineAnalytics` para métricas comerciais.

## Regras Práticas

- **Centavos em `int64`**: nunca use `float64` para valores monetários.
- **Fail-closed**: toda operação exige tenant válido no contexto (`tenant.ErrMissingTenant`).
- **Migrations**: aplique `crm.Migrations()` com `infra/db.Migrator` antes de usar `SQLStore`.

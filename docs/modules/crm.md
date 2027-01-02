# Módulo `modules/crm`

O módulo `github.com/promovaweb/go-sdk/modules/crm` implementa uma suíte completa de CRM comercial headless multi-tenant em modo fail-closed.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

## Garantias de Arquitetura

- **Fail-closed por tenant**: todas as operações de `Service` exigem tenant válido via `tenant.Require(ctx)`.
- **Precisão monetária em `int64`**: todos os valores de deals, itens de proposta, descontos, totais e forecast usam `int64` centavos, sem `float64`.
- **Integração omnichannel**: deals suportam `ConversationIDs` do módulo de chat e a Timeline 360 agrega eventos de empresa, contato, deal e conversas.
- **SQL pronto para produção**: `Migrations() fs.FS` embarcado e `SQLStore` sobre `*sql.DB` compatível com PostgreSQL e SQLite sem CGO.

## Operações Principais

- **Empresas**: `CreateCompany`, `GetCompany`, `UpdateCompany`, `ListCompanies`, `LinkContact`.
- **Pipelines e Estágios**: `CreatePipeline`, `AddStage`, `ListPipelines`.
- **Negócios (Deals)**: `CreateDeal`, `GetDeal`, `UpdateDeal`, `ListDeals`, `LinkConversation`, `MoveStage`, `MoveToPipeline`, `CloneToPipeline`, `MarkWon`, `MarkLost`, `ListRottenDeals`, `ListStageTransitions`.
- **Propostas**: `CreateProposal` (`PROP-AAAA-00001`), `SendProposal`, `RecordProposalView`, `AcceptProposal`, `RejectProposal`, `ListProposals`, `RenderProposalHTML`.
- **Atividades Comerciais**: `CreateActivity`, `CompleteActivity`, `ListActivities`.
- **Timeline 360**: `RecordEvent`, `GetTimeline` (visão unificada por `CompanyID`/`ContactID`/`DealID` ou filtrada por `Kind`, `Channel`, `ConversationID` e período).
- **Forecast e Analytics**: `GetForecast`, `GetPipelineAnalytics`.

# Família `modules/` — Módulos de Domínio Multi-Tenant

Módulos de domínio independentes e *fail-closed* do **Promovaweb Go SDK**, construídos sobre `core/identity` e `core/tenant` em biblioteca padrão pura.

## Módulos disponíveis

- **[`modules/users`](users/README.md)** — Gestão de usuários, status, papéis e ponte direta para `identity.Actor`.
- **[`modules/contacts`](contacts/README.md)** — Gestão de contatos multi-tenant com normalização de e-mail/telefone, `@usuario`, deduplicação, `Merge` e importação/exportação CSV sobre `infra/csv`.
- **[`modules/accounts`](accounts/README.md)** — Contas multi-tenant, membros, papéis, proteção do último `owner` e convites com expiração.
- **[`modules/activitylog`](activitylog/README.md)** — Trilha de auditoria imutável com builder fluente, diff `Old`/`New` e captura automática de ator.
- **[`modules/billing`](billing/README.md)** — Suíte financeira headless completa: catálogo flexível (mensal, anual com reset mensal de cota, vitalício, avulso, add-ons), sujeito polimórfico (`account`/`user`/misto com `Resolver`), trial + Free Tier + grants gratuitos, entitlements/cotas (`hard_cap`/`soft_cap`/`overage`/`rollover`), `UsageLog` + `SummarizeUsage`, faturas próprias + `RenderInvoiceHTML`, reembolsos, cupons, auditoria financeira e `GetBillingOverview`. Gateways: [`asaas`](billing/gateway/asaas/README.md) · [`stripe`](billing/gateway/stripe/README.md).
- **[`modules/tags`](tags/README.md)** — Taxonomia com `Slugify` e associação polimórfica (`Attach`/`Detach`/`Sync`).
- **[`modules/timeline`](timeline/README.md)** — Feed cronológico por entidade com pin, arquivamento e filtros.
- **[`modules/calendar`](calendar/README.md)** — Motor completo de agendas multi-tenant com múltiplas agendas, participantes, valor, link de reunião, blocos livres/ocupados, cálculo de slots disponíveis e sync com Google Agenda ([`sync/google`](calendar/sync/google/README.md) via `connectors/composio/google-calendar`).
- **[`modules/chat`](chat/README.md)** — Motor headless de chat omnichannel multi-tenant (WhatsApp, Instagram, Web e canais customizados) com multi-inbox, conversas, mensagens (`text`, mídia, `story_reply`, notas internas, reações), `ContactSyncFunc`, eventos em tempo real via `runtime/events` (SSE) e provider oficial da Orkesio ([`provider/orkesio`](chat/provider/orkesio/README.md): `Syncer`, `WebhookHandler` e `SSEBridge`).
- **[`modules/comments`](comments/README.md)** — Comentários polimórficos multi-tenant *fail-closed* com Markdown seguro anti-XSS, threads, menções `@usuario`, reações, histórico de edições, anexos de mídia, `Migrations() fs.FS` e `SQLStore`.
- **[`modules/kanban`](kanban/README.md)** — Quadros e Kanban de Deals multi-tenant com múltiplos pipelines, dono (`OwnerID`), participantes (`AssigneeIDs`), valor em centavos (`ValueCents`), contato associado (`ContactID`), limite WIP, `FilterCards`, `GetBoardSummary` e `MarkWon`/`MarkLost`.
- **[`modules/pipeline`](pipeline/README.md)** — Funis comerciais e operacionais com estágios, probabilidades, histórico e resumo em centavos (`int64`).
- **[`modules/credits`](credits/README.md)** — Ledger de créditos e consumo por tenant com expiração FIFO, `Reserve`/`Commit`/`Release`, `RateTable` e `MeteredDebit` em `int64`.
- **[`modules/licensing`](licensing/README.md)** — Chaves seriais com checksum SHA-256, ativação de assentos e verificação offline assinada com Ed25519.
- **[`modules/medialibrary`](medialibrary/README.md)** — Biblioteca de mídias e gestão de cota de armazenamento (`int64` bytes) sobre `infra/storage` (Local/R2/Supabase), `Owner` polimórfico (`account`/`user`), associações em cadeia (`DeleteByTarget`), variantes, `QuotaChecker`, `Migrations() fs.FS` e `SQLStore`.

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

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.


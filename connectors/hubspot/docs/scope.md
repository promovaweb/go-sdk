# Escopo e versões da API

A API pública da HubSpot possui cerca de 959 endpoints distribuídos em mais de 15 domínios. Este SDK adota um recorte intencionalmente enxuto na `v0.1.0` focado nas **53 operações essenciais de CRM, Files, OAuth e Webhooks** com 100% biblioteca padrão do Go.

Se você precisa de cobertura ampla de CMS, Marketing, Automation ou Commerce hoje, avalie também o SDK oficial [HubSpot/hubspot-sdk-go](https://github.com/HubSpot/hubspot-sdk-go) (atualmente em estágio alpha).

## Coberto na `v0.1.0` (Prioridade 1 — 53 operações)

- **CRM Objects v3** (`Objects` genérico + atalhos `Contacts`, `Companies`, `Deals`, `Tickets` e `Notes`): CRUD, `All`, 5 operações em lote (`BatchCreate`, `BatchRead`, `BatchUpdate`, `BatchUpsert`, `BatchArchive`), `Search`, `SearchAll`, `Merge` e `GDPRDelete`.
- **CRM Associations v4**: `List`, `All`, `CreateDefault`, `Create`, `Delete`, `BatchRead`, `BatchCreate`, `BatchArchive` e `ListLabels`.
- **CRM Pipelines & Stages v3**: CRUD de pipelines e estágios (9 operações).
- **CRM Owners v3**: `List`, `All` e `Get`.
- **CRM Properties v3**: `List`, `Create`, `Get`, `Update` e `Delete`.
- **Files v3**: `Upload` em fluxo (`multipart/form-data`), `Search`, `SearchAll`, `Get`, `Update`, `Delete` e `GetSignedURL`.
- **OAuth v1**: `ExchangeToken`, `RefreshToken`, `GetAccessTokenInfo`, `GetRefreshTokenInfo` e `DeleteRefreshToken`.
- **Webhooks v3**: `GetSettings`, `UpdateSettings`, `ListSubscriptions`, `CreateSubscription`, `UpdateSubscription`, `DeleteSubscription` + verificação local `VerifyWebhookSignatureV3`, `VerifyWebhookSignatureV2` e `ParseWebhookEvents`.

## Ainda não coberto (Prioridades 2 e 3)

### Prioridade 2 (previsto para `v0.2.0`)

- **CRM Lists** (`/crm/v3/lists/*`)
- **CRM Imports** (`/crm/v3/imports/*`)
- **CRM Schemas / Custom Objects** (`/crm/v3/schemas/*`)
- **CRM Engagements dedicados** (`Calls`, `Emails`, `Meetings`, `Tasks` — já acessíveis hoje via motor genérico `client.Objects`)
- **Files Folders e importação assíncrona** (`/files/v3/folders/*`, `/files/v3/files/import-from-url/async`)
- **Properties Groups e batch de propriedades** (`/crm/v3/properties/{objectType}/groups/*`, `batch/*`)
- **Pipelines audit e substituição completa (`PUT`)**

### Prioridade 3 (fora do escopo inicial)

- **Marketing** (`/marketing/v3/*`: Forms, Emails, Transactional Email, Campaigns)
- **Automation** (`/automation/v4/*`: Workflows, Sequences)
- **CMS** (`/cms/v3/*`: Pages, Blog Posts, HubDB, Domains)
- **Conversations** (`/conversations/v3/*`)
- **Commerce** (`/crm/v3/objects/invoices`, Payments, Quotes)
- **Account / Settings / Business Units / Events** (`/account-info/v3/*`, `/settings/v3/*`, `/events/v3/*`)

## Versões da API e migração para `2026-03`

A HubSpot está migrando das versões numéricas (`v3`, `v4`) para versões por data (`2026-03`, `2026-09`), onde a posição do segmento de versão muda na URL (`/crm/v3/objects/contacts` vs `/crm/objects/2026-03/contacts`).

Na `v0.1.0`, o SDK usa como padrão as versões estáveis abaixo e concentra toda montagem de caminho em `APIVersions`:

| Domínio | Padrão (`v0.1.0`) | Como trocar |
| --- | --- | --- |
| CRM Objects | `v3` | `WithAPIVersions(APIVersions{Objects: "2026-03"})` |
| CRM Associations | `v4` | `WithAPIVersions(APIVersions{Associations: "2026-03"})` |
| CRM Pipelines | `v3` | `WithAPIVersions(APIVersions{Pipelines: "2026-03"})` |
| CRM Owners | `v3` | `WithAPIVersions(APIVersions{Owners: "2026-03"})` |
| CRM Properties | `v3` | `WithAPIVersions(APIVersions{Properties: "2026-03"})` |
| Files | `v3` | `WithAPIVersions(APIVersions{Files: "2026-03"})` |
| OAuth | `v1` | `WithAPIVersions(APIVersions{OAuth: "v1"})` |
| Webhooks | `v3` | `WithAPIVersions(APIVersions{Webhooks: "2026-03"})` |

## Tipos tipados vs campos preservados

Todos os recursos e entradas declarados nas especificações oficiais possuem tipos Go próprios, sem entregar objetos conhecidos como `json.RawMessage`. Campos abertos do contrato (como o mapa `properties` de objetos CRM e o `subCategory` variável de erros em lote) mantêm o formato flexível, e campos desconhecidos em respostas de recursos são preservados em `Extra` para ida e volta em JSON.

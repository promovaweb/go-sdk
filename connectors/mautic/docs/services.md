# Serviços e tipos

A versão `0.1.0` cobre todas as **363 rotas** da API REST v1 do Mautic
(compatível com Mautic 5, 6 e 7) em **34 serviços tipados**.

## 30 entidades padrão (10 rotas cada + iterador `All`)

Cada serviço abaixo expõe `List`, `All`, `Get`, `Create`, `BatchCreate`,
`Replace` (`PUT`), `Update` (`PATCH`), `BatchReplace` (`PUT`),
`BatchUpdate` (`PATCH`), `Delete` e `BatchDelete`:

- **Prioridade 1**: `Contacts`, `Segments`, `Campaigns`, `Emails`, `Forms`, `Companies`, `Points`, `PointTriggers`, `Tags`, `Webhooks`, `Fields` (`contact` e `company`).
- **Prioridade 2**: `PointGroups`, `Notes`, `Stages`, `Categories`, `Projects` (Mautic 7+), `Assets`, `Pages`, `DynamicContents`, `SMSes`, `Reports`, `Users`, `Roles`.
- **Prioridade 3**: `CampaignEvents`, `PointInsights`, `Devices`, `Messages`, `Notifications`, `Focus`, `Tweets`.

Atenção ao `PUT` (`Replace` / `BatchReplace`): no Mautic, `PUT` apaga campos
omitidos e cria um novo registro caso o ID não exista. Para edição parcial,
use sempre `PATCH` (`Update` / `BatchUpdate`).

## Serviços dedicados (rotas customizadas)

- `Stats`: `ListTables` (`GET /api/stats`) e `GetTable` (`GET /api/stats/{table}`).
- `Files`: `List`, `Upload` (multipart seguro) e `Delete` para `images` e `assets`.
- `Themes`: `List`, `Download` (stream ZIP), `Upload` (multipart ZIP) e `Delete`.
- `Dashboard`: `ListWidgets` (`GET /api/data`) e `GetWidgetData` (`GET /api/data/{type}`).

## O que é tipado e o que fica em `json.RawMessage`

Todo objeto aninhado com propriedades documentadas possui tipo Go próprio:

- `UserSummary` (`Contact.Owner`, `Company.Owner`)
- `CategorySummary` (`Category` nas entidades)
- `StageSummary` (`Contact.Stage`)
- `ContactSummary` (`Note.Lead`, `FormSubmission.Lead`)
- `FormSummary` (`Campaign.Forms`, `FormSubmission.Form`)
- `SegmentSummary` (`Campaign.Lists`, `Email.Lists`)
- `PointGroupSummary` (`PointAction.Group`, `PointTrigger.Group`)
- `IPAddress` (`Contact.IPAddresses`, `FormSubmission.IPAddress`)
- `EntityFields` e `ContactFieldValue` (`Contact.Fields`, `Company.Fields`)
- `UserPasswordInput` (`UserInput.PlainPassword`, usando `Secret`)
- `Webhook.Secret` e `WebhookInput.Secret` (usando `Secret`)
- `FilterRule` (`Segment.Filters`, `SegmentInput.Filters`, `DynamicContent.Filters`, `DynamicContentInput.Filters`)
- `ReportFilter` (`Report.Filters`, `ReportInput.Filters`)
- `FormField` e `FormAction` (`Form.Fields`, `Form.Actions`, `FormInput.Fields`, `FormInput.Actions`)
- `FormSubmissionResults` (`FormSubmission.Results`, mapa `string -> FlexValue`)
- `CampaignEventInput`, `FormRefInput` e `SegmentRefInput` (`CampaignInput.Events`, `CampaignInput.Forms`, `CampaignInput.Lists`)
- `PointTriggerEvent` (`PointTrigger.Events`, `PointTriggerInput.Events`)
- `MarketingMessageChannel` (`MarketingMessage.Channels`, `MarketingMessageInput.Channels`)
- `FlexValue` (valor tolerante a `string`, número, `bool` e lista de strings do PHP/Mautic)

Campos deixados livres ou dinâmicos pela documentação e por plugins do Mautic
permanecem em `json.RawMessage` (`properties`, `details`, `rawPermissions`,
`data`, `types`, `triggers`, `tableColumns`, `metadata`, `ipDetails`), além de
`Extra map[string]json.RawMessage` para preservar campos futuros/desconhecidos
sem perda de dados.

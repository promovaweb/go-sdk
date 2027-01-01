# Arquitetura

O `chatwoot-sdk-go` usa exclusivamente a biblioteca padrão do Go e separa o núcleo HTTP interno (`transport`) em três clientes públicos distintos:

- `Client`: Application API (`/api/v1` e `/api/v2`), autenticada com User API Token ou Agent Bot Token.
- `PlatformClient`: Platform API (`/platform/api/v1`), autenticada com Platform App Token (Super Admin).
- `PublicClient`: Client API (`/public/api/v1`), sem header de credencial (usa `inbox_identifier` e `contact_identifier` no caminho).

## Rotas fora do escopo do OpenAPI

Das 166 operações presentes em `openapi/openapi.json`, **163 operações REST** estão implementadas na `v0.1.0` e **3 ficam documentadas fora do escopo**:

1. `GET /accounts/{account_id}/conversations/{conversation_id}/messages`: rota malformada no OpenAPI oficial (falta `/api/v1`, duplicando `GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages`).
2. `GET /api/v2/accounts/{account_id}/reports/conversations/`: duplicata com barra final de `GET /api/v2/accounts/{account_id}/reports/conversations` (coberta por `ReportsService.ConversationMetrics`).
3. `GET /survey/responses/{conversation_uuid}`: página HTML pública de pesquisa CSAT, fora do escopo de cliente REST JSON.

## Próximos passos

- **Action Cable (WebSocket)**: eventos ao vivo (`wss://<host>/cable`) ficaram fora da `v0.1.0` para manter o módulo raiz sem dependências externas e estão previstos como subpacote opcional em versão futura.

## Objetos tipados vs. campos brutos (`json.RawMessage` / `map[string]any`)

Todo objeto ou lista cujo schema OpenAPI define propriedades conhecidas recebe um tipo Go próprio, no pedido e na resposta, com credenciais sensíveis protegidas por `Secret` (como senhas IMAP/SMTP, tokens de bot Telegram/LINE e segredos de provedor WhatsApp/SMS em `InboxChannelConfig` e `InboxProviderConfig`).

- **Tipados**: horários de atendimento (`WorkingHour`), configuração de CSAT (`CSATConfig`, `CSATSurveyRules`), canais e provedores de inbox (`InboxChannelConfig`, `InboxProviderConfig`), metadados de templates (`MessageTemplatesResult`, `MessageTemplatesMeta`), portal da Central de Ajuda (`PortalConfig`, `PortalLocale`, `PortalLogo`, `PortalMeta`), ações e condições de automação (`AutomationRuleCondition`, `AutomationRuleAction`), anexos de respostas prontas (`CannedResponseFile`), parâmetros de templates WhatsApp (`TemplateParams`, `TemplateProcessedParams`, `TemplateHeaderParams`, `TemplateButtonParam`), audiência e regras de campanha (`CampaignAudienceItem`, `CampaignTriggerRules`), metadados de conversa e navegador (`ConversationMeta`, `ConversationAdditionalAttributes`, `ConversationBrowser`, `ConversationInitiatedAt`), atributos de conta e contato (`AccountSettings`, `AccountCustomAttributes`, `ContactAdditionalAttributes`), filtros e capacidade de exportação (`DataExportCapacity`, `DataExportFilters`, `DataExportDateRange`, `DataExportInitiatedBy`), eventos de relatório (`ReportingEventsResult`, `ReportingEventMeta`), resumo por entidade (`EntitySummaryReport`, `AgentConversationMetrics`) e resposta CSAT pública (`PublicSubmittedValues`, `PublicCSATSurveyResponse`).
- **Mantidos brutos (`json.RawMessage` ou `map[string]any`)**: apenas campos livres no contrato sem propriedades fixas (`custom_attributes` livres de contato/conversa/usuário, `pre_chat_form_options`, `features`, `cache_keys`, `ui_settings`, `settings` de hooks de integração, payload livre de templates WhatsApp e relatórios agregados sem schema fixo) e o campo polimórfico `Message.Sender`, que acompanha decodificadores tipados por variante (`DecodeSenderContact`, `DecodeSenderAgent`, `DecodeSenderBot`).

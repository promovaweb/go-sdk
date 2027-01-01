# Arquitetura

O `n8n-sdk-go` foi desenhado com zero dependências externas (`go.mod` usa apenas a biblioteca padrão do Go) e cobertura integral das 227 operações da API Pública do n8n (`n8n@3.7.9`) mais disparo de webhooks.

## Organização de serviços

O `*n8n.Client` expõe 22 serviços concorrentes:

- **Automação central**: `Workflows` (24 ops, incluindo `Evaluation`), `Executions` (8), `Credentials` (9), `DataTables` (16), `Users` (5), `Projects` (13, incluindo `Folders`), `Tags` (5), `Variables` (4), `Audit` (1).
- **Operação, pacotes e IA (v3+)**: `SourceControl` (3), `CommunityPackages` (4), `Packages` (3, gzip/multipart em fluxo), `Insights` (2, incluindo `Discover`), `Agents` (14), `Skills` (5), `AIPreferences` (5).
- **Governança Enterprise**: `ExecutionLimits` (19), `Promotions` (33), `Policies` (22: node types e credential types), `Settings` (22: rate limits, security policy, LDAP, OTel, OIDC, SAML, log streaming), `Roles` (10: roles e mapping rules).
- **Webhooks**: `Webhooks` (produção, teste, espera e streaming, sem `X-N8N-API-KEY`).

## Especificação OpenAPI em dois arquivos

O n8n divide o OpenAPI da Public API entre `openapi.yml` (metadados, tags e esquemas de segurança) e `openapi.decorator-routes.generated.yml` (as 227 rotas). Em `openapi/source.json`, `spec_url` aponta para `openapi/openapi.json` e `extra_specs` aponta para `openapi/decorator-routes.json` (com os `$ref` relativos da tag `n8n@3.7.9` consolidados localmente, sem alterar o contrato oficial).

## O que é tipado e o que fica bruto

- Todos os objetos com propriedades definidas no contrato possuem structs Go centrais e reaproveitados (`Workflow`, `Execution`, `Credential`, `DataTable`, `User`, `Project`, `Folder`, `Tag`, `Variable`, `Agent`, `Skill`, `AIPreference`, `Role`, `PromotionEnvironment`, etc.), validados por `gosdk check openapi-fields` e por reflexão em `contract_fields_test.go`.
- Os structs de recurso expõem `Extra map[string]json.RawMessage` (`json:"-"`) com `UnmarshalJSON` e `MarshalJSON` customizados para preservar campos desconhecidos retornados pelo servidor. Em operações de escrita cujo esquema OpenAPI exige `additionalProperties: false` ou declara campos `readOnly` (como `Workflows.Create`/`Update`, `Tags`, `Variables`, `Projects`, `Settings`, `Policies`, `ExecutionLimits`, `Roles`, `Skills`, `Agents`, `AIPreferences` e `Promotions`), o SDK remove automaticamente os campos `readOnly` e o `Extra` da raiz ao montar o corpo da requisição. Em fluxos (`Workflow`), campos desconhecidos de nós (`WorkflowNode.Extra`) e configurações (`WorkflowSettings.Extra`) são preservados e reenviados em `Create` e `Update`, enquanto `Workflow.Extra` permanece disponível apenas para leitura na struct.
- Campos deixados abertos pela API (como `WorkflowNode.Parameters`, `Workflow.Connections`, `Workflow.PinData`, `Workflow.StaticData`, `Agent.Config`, `Agent.Tools`, `DataTableRow.Values`) permanecem em `json.RawMessage` ou `map[string]any`.
- Inconsistências conhecidas da API real são absorvidas por tipos tolerantes: `FlexID` (string/número/null em IDs de execução), `BoolOrDefault` (bool/`"DEFAULT"`/null em settings de workflow) e `Nullable[T]` (ausente/null/valor).

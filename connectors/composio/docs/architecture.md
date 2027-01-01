# Arquitetura

O módulo `github.com/promovaweb/go-sdk/connectors/composio` organiza o código em dois pacotes de biblioteca sem dependências externas:

- `composio` (raiz): cliente HTTP, autenticação isolada por esquema de rota, erros tipados (`*APIError`, `*ToolExecutionError`, `ErrWriteResponseUnreadable`), upload pré-assinado em fluxo (`Files.PutPresigned`), Standard Webhooks e todos os 14 serviços das 110 operações da Platform API v3.1 (`openapi/openapi.json`).
- `composio/composiotest`: servidor falso em memória e assinatura Standard Webhooks para testes de aplicação e de pacotes construídos sobre esta base.

## O que é tipado e o que permanece em `json.RawMessage`

- Todos os objetos e listas cujas propriedades são definidas no contrato OpenAPI v3.1 possuem structs Go próprios deduplicados (incluindo uniões polimórficas como `InstantConfig`, `TagsFilter`, `HookAppliesTo` e `ScopeRequirementItem`), verificados em `contract_fields_test.go` e por `gosdk check openapi-fields`.
- Recursos principais preservam campos desconhecidos em `Extra map[string]json.RawMessage` e os reenviam na serialização JSON.
- `json.RawMessage` permanece apenas onde o contrato OpenAPI deixa o formato aberto (sem propriedades definidas), como `arguments`, `data`, `input_parameters`, `output_parameters`, `body`, `headers`, `config`, `payload`, `credentials` e `session_info`.

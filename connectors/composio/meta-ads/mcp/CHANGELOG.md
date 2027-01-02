# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp` ficam registradas aqui.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e o versionamento segue [Semantic Versioning](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- Servidor MCP do Meta Ads sobre `github.com/promovaweb/go-sdk/runtime/mcp v0.3.1`, `github.com/promovaweb/go-sdk/connectors/composio v0.2.0` e `github.com/promovaweb/go-sdk/connectors/composio/meta-ads v0.1.2`.
- `AccountRegistry` isolado por usuário autenticado com `UserID` e `ConnectedAccountID` fixos e verificação de posse do toolkit `metaads` no Composio.
- Perfil padrão somente leitura para contas de anúncios, gasto e resultados com moeda e período, campanhas (incluindo paradas ou com erro), conjuntos, anúncios, leitura por ID e atividades.
- Grupo `write` para ações sem gasto (`metaads_create_paused_campaign` sempre em `PAUSED`, `metaads_pause_object` e `metaads_rename_object`).
- Grupo isolado `spend` (`WithSpend()`) para ativação (`metaads_activate_object`) e ajuste de orçamento (`metaads_adjust_budget`) com moeda conferida, centavos/unidades mínimas em aritmética inteira exata e antes/depois na confirmação.
- Grupo isolado `permanent_delete` (`WithPermanentDelete()`) para exclusão permanente (`metaads_delete_object`).
- Catálogo completo `OperationCatalog()`, exemplos STDIO e HTTP + OAuth 2.1, documentação com prévias reais em `docs/tools.md` e `docs/tools.json`, e cobertura de testes em 100.0%.

# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/mcp` são registradas neste arquivo.

O formato segue o [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e o projeto adota o [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.3.1] - 2027-01-01

<!-- resumo -->
- Atualização para `go-sdk-mcp` v0.3.1, refazendo a prévia na confirmação, bloqueando gravações quando o estado muda e exibindo a prévia completa na Elicitation.
- Conferência de posse endurecida para nunca aceitar dono ausente em logs de execução, com validação de formato para identificadores de URL.
<!-- /resumo -->

### Alterado

- Spec: `../pkgspec/0004-mcp-confirmacao-reforcada-posse-ids.md`.
- **Atualização para `github.com/promovaweb/go-sdk/runtime/mcp v0.3.1`**: a confirmação refaz a prévia, recusa com `preview_changed` quando o estado mudou e exibe a prévia completa na Elicitation, coberta por `mcptest.AssertRejectsChangedPreview` e `mcptest.AssertElicitationShowsFullPreview` nos grupos `connections`, `triggers`, `disconnect` e `tool_execute`.

### Corrigido

- **Conferência de posse em `verifyExecutionLogOwner`**: recusa registros de execução quando o campo de dono está ausente na consulta de verificação.
- **Validação de identificadores de URL**: recusa identificadores com barras, espaços, `?`, `#`, `%` ou `..` antes de montar caminhos HTTP.

## [0.3.0] - 2027-01-01

<!-- resumo -->
- Administre contas conectadas, serviços, ferramentas, registros de execução e gatilhos do Composio direto do seu assistente de IA com segurança por padrão.
- Confirme prévias claras com serviço, conta e argumentos completos antes de gerar links de conexão, gerenciar gatilhos, desconectar contas ou executar ferramentas autorizadas.
<!-- /resumo -->

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- Servidor MCP do Composio construído sobre `github.com/promovaweb/go-sdk/runtime/mcp v0.2.1` e `github.com/promovaweb/go-sdk/connectors/composio`.
- Perfil padrão somente leitura com isolamento estrito por `UserID` fixo no cadastro, verificação de posse em contas conectadas, gatilhos e registros de execução, e janelas limitadas em `America/Sao_Paulo` com `complete` real.
- Grupos opcionais (`toolkits`, `tools`, `triggers`, `auth_configs`, `connections`) e grupos isolados `disconnect` (`WithDisconnect()`) e `tool_execute` (`WithAllowedTools(...)`), com `egress_url` liberado somente mediante `WithEgressHosts(...)`.
- Exemplos executáveis em STDIO (`examples/stdio`) e Streamable HTTP com OAuth 2.1 (`examples/http`), além da referência gerada em `docs/tools.md` e `docs/tools.json` com prévias reais gravadas por `mcptest.RecordPreviews`.

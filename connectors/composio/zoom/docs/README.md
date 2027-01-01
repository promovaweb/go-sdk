# Documentação do Zoom SDK para Go

Guias completos para usar `github.com/promovaweb/go-sdk/connectors/composio/zoom`, construído sobre [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

## Guias

- [Primeiros passos](getting-started.md): instalação, configuração de variáveis e primeiras chamadas.
- [Conectar conta no Composio](connect-account.md): OAuth gerenciado ou app próprio no Zoom App Marketplace.
- [Reuniões, presença, gravações e resumos](meetings.md): atalhos de alto nível, fuso horário, `ProtectedValue`, `IdentityUncertain` e codificação de UUID.
- [Lista de ferramentas](tools.md): tabela completa das ações tipadas do toolkit Zoom.
- [Tratamento de erros](errors.md): `*ProviderError`, sentinelas do pacote e proteção de segredos em logs.
- [Testes com servidor falso](testing.md): testes unitários sem chamar o Zoom nem a Composio.
- [Limites do Zoom](limits.md): cotas, janelas de consulta, planos necessários e ações irreversíveis.
- [Arquitetura do pacote](architecture.md): relação com o `composio-sdk-go`, segurança e versão fixada.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): módulo separado para conectar assistentes de IA ao Zoom pelo Composio.

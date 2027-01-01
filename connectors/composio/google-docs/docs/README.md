# Documentação do Google Docs SDK para Go, pelo Composio

Guias de uso, autenticação, atalhos de alto nível, ferramentas tipadas, tratamento de erros, testes e limites do pacote `docs` (`github.com/promovaweb/go-sdk/connectors/composio/google-docs`).

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiro cliente.
- [Conectar conta no Composio](connect-account.md) — OAuth gerenciado ou próprio, permissões e gatilhos.
- [Atalhos de alto nível](helpers.md) — `CreateFromMarkdown`, `FillTemplate`, `AppendText`, `ReadText` e `ExportPDF`.
- [Lista de ferramentas](tools.md) — referência completa das ferramentas do toolkit `GOOGLEDOCS`.
- [Tratamento de erros](errors.md) — separação entre `*ProviderError` e `*composio.ToolExecutionError`.
- [Testes com servidor falso](testing.md) — testes determinísticos com `composiotest.NewServer`.
- [Limites do Google Docs](limits.md) — cotas, refresh tokens, tamanho de upload e ações irreversíveis.
- [Arquitetura do pacote](architecture.md) — camadas, segurança e política de não-repetição de escrita.
- [Servidor MCP](../mcp/README.md) e [referência de ferramentas MCP](../mcp/docs/tools.md) — integração com agentes de IA via `go-sdk-mcp`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

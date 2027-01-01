# Documentação do Gmail SDK para Go, pelo Composio

Guias práticos para conectar, operar e testar o pacote `gmail` construído sobre o `composio-sdk-go`.

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiro uso.
- [Conectar a conta no Composio](connect-account.md) — app gerenciado da Composio, OAuth próprio no Google Cloud e escopos.
- [Mensagens, rascunhos e anexos](messaging.md) — uso dos cinco atalhos (`SendMessage`, `ReplyThread`, `SearchMessages`, `ComposeDraft` e `DownloadAttachment`) e cuidados com ações irreversíveis.
- [Tratamento de erros](errors.md) — separação entre `*ProviderError` (Gmail) e `*composio.ToolExecutionError` (Composio), privacidade e sem retry em escrita.
- [Testes com servidor falso](testing.md) — testes determinísticos com `composiotest` sem rede nem risco de envio real.
- [Limites e permissões do Gmail](limits.md) — cotas do Google, paginação, lotes, refresh tokens e escopos restritos.
- [Lista de ferramentas](tools.md) — referência completa dos métodos, slugs e atalhos.
- [Servidor MCP](../mcp/README.md) — guia do módulo separado `gmail-composio-sdk-go/mcp` e [referência de ferramentas MCP](../mcp/docs/tools.md).
- [Arquitetura](architecture.md) — organização dos arquivos, contratos e decisões de desenho do pacote.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

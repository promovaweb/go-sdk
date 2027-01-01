# Documentação do Notion SDK para Go

Guias completos para instalar, conectar a conta Notion no Composio, usar os atalhos, tratar erros e testar sem chamadas reais à API.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, `NewClient` compartilhado e primeira chamada.
- [Conectar conta no Composio](connect-account.md): OAuth gerenciado, OAuth próprio, API Key interna, Capabilities e compartilhamento de páginas/bases.
- [Atalhos do Notion](shortcuts.md): criar página em Markdown, acrescentar conteúdo com divisão automática acima de 2.000 caracteres, consultar base com filtro simples, criar item na base e buscar.
- [Lista de ferramentas](tools.md): referência completa das ferramentas do toolkit `NOTION` (`20261211_00`).
- [Servidor MCP](../mcp/README.md): guia do módulo separado `notion-composio-sdk-go/mcp` e [referência das ferramentas MCP](../mcp/docs/tools.md).
- [Tratamento de erros](errors.md): diferença entre erros da Composio e `*ProviderError` da API do Notion, além de `ErrPageCreateUncertain` e `ErrItemCreateUncertain`.
- [Testes com servidor falso](testing.md): testes determinísticos com `composiotest.Server` sem chave real nem chamadas de rede externas.
- [Limites do Notion](limits.md): limite de 2.000 caracteres por bloco de texto, 100 blocos por chamada, lixeira vs exclusão definitiva e atraso de indexação na busca.
- [Arquitetura do pacote](architecture.md): relação com `composio-sdk-go`, camada de ferramentas tipadas, atalhos e políticas de segurança.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

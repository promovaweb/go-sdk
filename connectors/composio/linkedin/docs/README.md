# Documentação

Este índice cobre o uso completo do pacote `linkedin` (`github.com/promovaweb/go-sdk/connectors/composio/linkedin`), SDK da Promovaweb para você integrar o LinkedIn, pelo Composio, no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, cliente compartilhado `NewClient` e variáveis de ambiente.
- [Conectar a conta no Composio](connect-account.md): OAuth gerenciado para perfil pessoal e Custom Auth Config para Company Pages.
- [Publicar conteúdo](publishing.md): post de texto, artigo/URL, imagem com upload seguro, vídeo, documento (`UploadDocumentAndWait`) e exclusão de posts.
- [Comentários e reações](comments-and-engagement.md): criação e remoção de comentários, reações, estatísticas e escopo de mensagens diretas.
- [Erros e proteção contra duplicação](errors.md): `*ProviderError`, separação entre API do LinkedIn e plataforma Composio, redação de credenciais e sentinelas.
- [Testes com servidor falso](testing.md): testes sem rede usando `composiotest.NewServer` e `testing/synctest`.
- [Limites e permissões do LinkedIn](limits.md): escopos OAuth, papéis em organizações, versão fixada do toolkit e ações legadas.
- [Lista de ferramentas](tools.md): referência das ferramentas do toolkit LinkedIn com fonte e data.
- [Arquitetura](architecture.md): organização dos arquivos e relação com `composio-sdk-go`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): módulo separado para conectar assistentes de IA ao LinkedIn pelo Composio.

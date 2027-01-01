# Documentação

Guia completo do pacote `instagram` (`github.com/promovaweb/go-sdk/connectors/composio/instagram`),
SDK da Promovaweb para você integrar o Instagram, pelo Composio, no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, `NewClient` compartilhado e opções.
- [Conectar a conta no Composio](connect-account.md): conta Business/Creator, Auth Config, Custom Meta App e `connected_account_id`.
- [Publicação de conteúdo](publishing.md): foto, vídeo/Reel, Story, carrossel, polling de container e proteção contra duplicidade.
- [Comentários e mensagens](comments-and-messages.md): leitura, moderação, respostas privadas, DMs, anexos e fluxos de boas-vindas.
- [Erros](errors.md): `*ProviderError`, `ErrProviderAPI`, `ErrMediaNotReady`, `ErrPublishResultUncertain` e separação de erros da plataforma Composio.
- [Testes com servidor falso](testing.md): testes determinísticos com `composiotest` e `testing/synctest`.
- [Limites do Instagram e da Meta](limits.md): limites de conta, legenda, hashtags, carrossel, validade de container e App Review.
- [Catálogo de ferramentas](tools.md): referência completa dos métodos e slugs do toolkit Instagram (`20261225_00`).
- [Arquitetura](architecture.md): organização dos arquivos, contratos e decisões de segurança.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): uso, lista de domínios de mídia e opções do módulo `mcp/`.
- [Ferramentas do servidor MCP](../mcp/docs/tools.md): referência das ferramentas e prévias reais de confirmação.

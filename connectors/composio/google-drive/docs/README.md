# Documentação

Guias de uso do cliente Go para o toolkit Google Drive na Composio (`github.com/promovaweb/go-sdk/connectors/composio/google-drive`).

- [Primeiros passos](getting-started.md) — instalação, configuração por ambiente e primeira consulta.
- [Conectar conta no Composio](connect-account.md) — OAuth2 gerenciado, OAuth próprio e escopos do Google Drive.
- [Arquivos e pastas](files-and-folders.md) — envio em fluxo (`UploadStream`), download (`Download` e `DownloadTo`), busca (`Search`) e criação de pastas (`MakeFolder`).
- [Compartilhamento e permissões](sharing-and-permissions.md) — `Share`, travas para acesso público e transferência de propriedade, e operações irreversíveis.
- [Lista de ferramentas](tools.md) — referência completa das ferramentas geradas a partir do catálogo.
- [Tratamento de erros](errors.md) — `*ProviderError`, `ErrProviderAPI`, `composio.ErrProviderError` e proteção de URLs assinadas e dados pessoais.
- [Testes com servidor falso](testing.md) — como testar chamadas de Drive sem acessar a API real.
- [Limites do Google Drive](limits.md) — cotas, tamanho de envio, exportação e refresh tokens.
- [Arquitetura do pacote](architecture.md) — separação entre a base `composio-sdk-go` e o cliente tipado `drive`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): guia do servidor MCP e [referência de ferramentas](../mcp/docs/tools.md).

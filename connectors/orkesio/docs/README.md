# Documentação do Orkesio SDK para Go

SDK da Promovaweb para você integrar a Orkesio no seu sistema desenvolvido em Go (`github.com/promovaweb/go-sdk/connectors/orkesio`).

- [Referência de métodos do SDK](methods.md): todos os serviços, métodos, opções, helpers, webhooks, tipos e exemplos em Go.
- [Primeiros passos](getting-started.md): instalação, configuração inicial e primeiro envio.
- [Autenticação](authentication.md): headers `token`, `inboxid`, `admintoken` e rotas públicas.
- [Configuração](configuration.md): opções de `NewClient`, `ForInbox` e variáveis de ambiente.
- [Transporte HTTP, retries e limites](http.md): timeouts, retry apenas em leitura, redirects e download de mídia.
- [Erros](errors.md): `*APIError`, códigos estáveis da Orkesio, sentinelas e `ErrOneChangePerRequest`.
- [Paginação](pagination.md): cursor opaco com `List` e iterador `All` (`iter.Seq2`).
- [Webhooks e SSE](webhooks.md): Standard Webhooks e `GET /events` em tempo real.
- [Testes e servidor falso](testing.md): pacote `orkesiotest` e testes de contrato contra o OpenAPI.
- [Arquitetura](architecture.md): organização dos serviços, rotas `preview` e exclusão do WebSocket `GET /calls/agent`.
- [Servidor MCP](../mcp/docs/mcp.md): conectar assistentes de IA à Orkesio por STDIO ou Streamable HTTP com OAuth 2.1, múltiplas contas e confirmação de envio.
- [Referência das ferramentas MCP](../mcp/docs/tools.md): cada ferramenta do servidor MCP, com parâmetros, permissões, confirmação, exemplos e erros.

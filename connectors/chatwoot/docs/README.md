# Documentação do Chatwoot SDK para Go

- [Primeiros passos](getting-started.md) — instalação, URL base self-hosted e primeiro envio de mensagem.
- [Autenticação](authentication.md) — três superfícies isoladas (`Client`, `PlatformClient`, `PublicClient`) e cabeçalhos `Bearer` vs `api_access_token`.
- [Configuração](configuration.md) — `Option`, variáveis de ambiente, `WithAllowInsecureHTTP` e limites.
- [Transporte HTTP e retries](http.md) — timeouts, retry apenas em leitura, `Retry-After` e bloqueio de redirecionamento em escrita.
- [Erros](errors.md) — `*APIError`, formatos de erro do Chatwoot e sentinelas HTTP.
- [Paginação](pagination.md) — paginação por página (`List`/`All`) e por cursor (`Before`/`After`).
- [Webhooks](webhooks.md) — verificação HMAC-SHA256 (`X-Chatwoot-Signature` / `X-Chatwoot-Timestamp`) e eventos.
- [Testes e servidor falso](testing.md) — uso do pacote `chatwoottest` sem rede.
- [Arquitetura](architecture.md) — organização dos arquivos, rotas fora do escopo do OpenAPI e próximos passos (Action Cable).
- [Servidor MCP](mcp.md) — módulo separado para assistentes com perfil padrão somente leitura, confirmação humana e grupos isolados ([catálogo de ferramentas](../mcp/docs/tools.md)).
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

# Documentação do `hubspot-sdk-go`

- [Escopo e versões da API](scope.md) — operações cobertas na `v0.1.0`, prioridades futuras e `WithAPIVersions`.
- [Primeiros passos](getting-started.md) — instalação, configuração inicial e primeira chamada.
- [Autenticação](authentication.md) — Private App token (`WithAccessToken`), OAuth 2.0 (`NewRefreshTokenSource`) e `TokenStore`.
- [Configuração](configuration.md) — opções de `NewClient`, variáveis de ambiente e `WithAPIVersions`.
- [HTTP, retry e logs](http.md) — política de retry sem repetição de escritas, `POST` de leitura, redirecionamentos e logs.
- [Erros](errors.md) — `*APIError`, HTTP `207 Multi-Status`, `ErrWriteResponseUnreadable`, `ErrSearchLimitReached` e redação de segredos/PII.
- [Paginação](pagination.md) — cursor `after`, `Page[T]`, `iter.Seq2` e teto de 10.000 resultados em buscas.
- [Webhooks](webhooks.md) — `X-HubSpot-Signature-v3`, proxy reverso (`WithWebhookRequestURL`) e fallback v2.
- [Testes com `hubspottest`](testing.md) — servidor falso em memória e assinadores de webhook.
- [Cobertura contra sandbox](sandbox-coverage.md) — como rodar testes opcionais em Developer Test Accounts.
- [Arquitetura](architecture.md) — organização interna do pacote.
- [Servidor MCP](mcp.md) — módulo separado para assistentes com perfil padrão somente leitura, sandbox padrão, somas exatas por moeda e confirmação humana ([catálogo de ferramentas](../mcp/docs/tools.md)).
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

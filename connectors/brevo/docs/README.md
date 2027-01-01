# Documentação do Brevo SDK para Go

Guias de uso, segurança, arquitetura e testes do `brevo-sdk-go`, SDK da Promovaweb para você integrar a Brevo no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md) — instalação, primeira chamada e envio seguro com `IdempotencyKey`
- [Autenticação](authentication.md) — `WithAPIKey`, `WithPartnerKey` (`/corporate/*`), OAuth 2.0 e `Secret`
- [Configuração](configuration.md) — variáveis de ambiente e opções do `Client`
- [HTTP, retry e logs](http.md) — política de repetição, idempotência, cotas `RateLimit-*` / `X-RateLimit-*`, streaming multipart e download
- [Erros](errors.md) — `*APIError`, sentinelas HTTP, `ErrWriteResponseUnreadable` e redação de segredos e dados pessoais
- [Paginação e processos](pagination.md) — paginação por offset (`All`), cursor e `Processes.Wait`
- [Webhooks](webhooks.md) — verificação sem HMAC (Bearer, Basic e faixas CIDR com `net/netip`) e eventos tipados
- [Testes com `brevotest`](testing.md) — servidor falso em memória sem rede e sem envio real
- [Arquitetura](architecture.md) — organização dos serviços, modelos tipados (`Decimal`, `Nullable[T]`, `ContactIdentifier`, `Extra`) e contratos
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [catálogo de ferramentas MCP](../mcp/docs/tools.md): servidor Model Context Protocol em módulo separado sobre `go-sdk-mcp`.

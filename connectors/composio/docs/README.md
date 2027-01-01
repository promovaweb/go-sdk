# Documentação do Composio SDK para Go

- [Primeiros passos](getting-started.md) — instalação, primeira chamada e variáveis de ambiente.
- [Autenticação](authentication.md) — as três chaves (`x-api-key`, `x-org-api-key`, `x-user-api-key`), escopo por rota e proteção de `Secret`.
- [Configuração](configuration.md) — opções do `NewClient`, URL base, prazos e `WithIdleTimeout`.
- [HTTP, retry e logs](http.md) — política de retry apenas em leitura, redirecionamentos, `Files.PutPresigned` e logs `slog`.
- [Erros](errors.md) — `*APIError`, `*ToolExecutionError` (provedor externo vs Composio), `ErrWriteResponseUnreadable` e redação de segredos.
- [Paginação](pagination.md) — páginas `Page[T]` e iteradores `*All` com `iter.Seq2`.
- [Webhooks](webhooks.md) — verificação **Standard Webhooks** (`webhook-id`, `webhook-timestamp`, `webhook-signature`, `whsec_`).
- [Testes com `composiotest`](testing.md) — servidor falso em memória, simulação de ferramentas e assinatura de webhooks.
- [Arquitetura](architecture.md) — organização dos pacotes, contrato OpenAPI v3.1, tipos próprios vs JSON bruto e `Extra`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [referência de ferramentas MCP](../mcp/docs/tools.md): administração segura do Composio por assistentes de IA.

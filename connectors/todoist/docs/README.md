# Documentação do Todoist SDK para Go

Este diretório reúne os guias de uso e referência da arquitetura do `todoist-sdk-go`, SDK da Promovaweb para você integrar o Todoist no seu sistema desenvolvido em Go.

## Guias

- [Primeiros passos](getting-started.md): instalação, criação do cliente, prioridade invertida, datas de vencimento e `Optional[T]`.
- [Autenticação e OAuth 2.0](authentication.md): Personal API Token, `AuthorizeURL` com PKCE, `ExchangeCode`, `RefreshTokenSource` rotativo e revogação.
- [Configuração](configuration.md): options do `NewClient`, variáveis de ambiente e `WithIdleTimeout`.
- [Transporte HTTP e retries](http.md): política de novas tentativas, redirecionamentos, limites de resposta e streaming de arquivos.
- [Erros](errors.md): `*APIError`, sentinelas, redação de segredos ecoados, `ErrWriteResponseUnreadable` e `*SyncError`.
- [Paginação](pagination.md): `Page[T]`, `ListOptions` (limite 200) e iteradores `All` com `iter.Seq2`.
- [Sync API v1](sync.md): contrato de `POST /api/v1/sync`, limite de 100 comandos, `uuid`, `temp_id` e sucesso parcial.
- [Webhooks](webhooks.md): verificação `X-Todoist-Hmac-SHA256`, deduplicação por `X-Todoist-Delivery-ID`, exigência de HTTP 200 e eventos tipados.
- [Testes e servidor falso](testing.md): uso de `todoisttest` em testes determinísticos sem rede.
- [Arquitetura](architecture.md): organização dos pacotes, objetos tipados, campos livres e preservação de `Extra`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): servidor MCP em submódulo separado com confirmação humana e exemplos STDIO e HTTP.

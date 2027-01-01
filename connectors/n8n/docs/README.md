# Documentação do n8n-sdk-go

Guias práticos para configurar, autenticar, disparar webhooks e testar integrações com o `n8n-sdk-go`.

- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Primeiros passos](getting-started.md): instalação, configuração self-hosted e primeira chamada.
- [Autenticação](authentication.md): `X-N8N-API-KEY`, Bearer JWT e isolamento de credenciais em webhooks.
- [Configuração](configuration.md): `WithBaseURL`, subcaminho, `WithWebhookBaseURL`, HTTP interno e variáveis de ambiente.
- [Transporte HTTP e retries](http.md): `WithIdempotencyKey`, política de retry, limites de tamanho e fluxos.
- [Erros](errors.md): `*APIError`, sentinelas, `ErrWriteResponseUnreadable`, `ErrWebhookNotRegistered` e redação de segredos.
- [Paginação](pagination.md): paginação por cursor (`data` e `nextCursor`) com `List` e `All` (`iter.Seq2`).
- [Webhooks](webhooks.md): produção (`/webhook`), teste (`/webhook-test`), espera (`/webhook-waiting`) e streaming (`CallRaw`).
- [Testes e servidor falso](testing.md): uso do pacote `n8ntest` sem rede nem credenciais.
- [Arquitetura](architecture.md): organização dos serviços, OpenAPI em dois arquivos e tipos tipados.
- [Servidor MCP](../mcp/docs/mcp.md): conectar assistentes de IA ao n8n em modo somente leitura com confirmação em escritas e grupos isolados.
- [Referência das ferramentas MCP](../mcp/docs/tools.md): cada ferramenta do servidor MCP, com parâmetros, permissões, prévias reais e erros.

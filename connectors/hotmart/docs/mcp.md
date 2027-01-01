# Servidor MCP da Hotmart

O servidor MCP da Hotmart vive no módulo separado `github.com/promovaweb/hotmart-sdk-go/mcp`,
construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp), para
que o SDK principal continue usando apenas a biblioteca padrão do Go.

## Instalação

```bash
go get github.com/promovaweb/hotmart-sdk-go/mcp
```

## Segurança por padrão

- **Somente leitura no perfil padrão**: consultas de vendas, comissões,
  assinaturas, produtos, cupons, alunos no Hotmart Club e perfil autenticado.
- **Somente sandbox por padrão**: contas de produção exigem
  `hotmartmcp.WithProduction()` explícito. Contas sandbox com endereço de
  produção da Hotmart são recusadas.
- **Escrita e exclusão separadas**: escrita exige `sdkmcp.AllowWrite()`;
  exclusão (`hotmart_delete_coupon`) exige `sdkmcp.AllowDelete()`; operações em
  lote exigem `sdkmcp.AllowBulkWrite()`.
- **Grupos financeiros e cancelamento isolados**: reembolsos, boletos,
  negociação de parcelas e reativação ficam no grupo isolado `money` (exigem
  `hotmartmcp.WithMoney()`). Cancelamento de assinaturas fica no grupo isolado
  `subscription_cancel` (exige `hotmartmcp.WithSubscriptionCancel()`).
  Operações que exigem `payment_token` (segredo de cartão salvo) ficam fora do
  MCP.
- **Prévia obrigatória**: toda escrita ou exclusão consulta a Hotmart para
  confirmar nome, estado atual e ambiente antes de gerar o token de confirmação,
  recusando a prévia quando o alvo não existe ou está em estado incompatível.
- **Proteção de dados e erros**: emails, telefones e documentos são mascarados
  nas listagens; textos vindos de terceiros saem em `untrusted_content`;
  falhas de rede ou `5xx` após escrita retornam `uncertain_outcome` com a
  ferramenta de conferência, sem repetir a operação sozinho.

## Exemplos executáveis

- **STDIO local**: [mcp/examples/stdio/main.go](../mcp/examples/stdio/main.go)
- **Streamable HTTP com OAuth 2.1**: [mcp/examples/http/main.go](../mcp/examples/http/main.go)

## Catálogo de ferramentas

Consulte todas as ferramentas, parâmetros, retornos, erros e operações excluídas
em [mcp/docs/tools.md](../mcp/docs/tools.md) e no guia do módulo em
[mcp/README.md](../mcp/README.md).

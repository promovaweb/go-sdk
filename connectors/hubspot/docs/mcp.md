# Servidor MCP da HubSpot

O servidor MCP da HubSpot vive no módulo separado `github.com/promovaweb/go-sdk/connectors/hubspot/mcp`,
construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp), para
que o SDK principal continue usando apenas a biblioteca padrão do Go.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/hubspot/mcp
```

## Segurança por padrão

- **Somente leitura e somente sandbox por padrão**: contas de produção exigem
  `hubspotmcp.WithProduction()` explícito; hosts customizados exigem
  `hubspotmcp.WithCustomHosts()`.
- **Somas decimais exatas por moeda**: valores de negócios são somados em
  decimal exato (`hubspot.Decimal` / `*big.Rat`), nunca em `float64`, nunca
  misturando moedas diferentes e contando negócios sem valor separadamente.
- **Limites de busca explícitos**: a busca CRM da HubSpot tem consistência
  eventual e limite de resultados; as ferramentas informam `complete: false` e
  `notice` sempre que atingirem limite de busca, página ou falha parcial.
- **Validação de funil e etapa da conta**: etapas são conferidas contra os
  funis reais da conta, recusando etapas inválidas com a lista das etapas
  permitidas.
- **Escrita com confirmação e aviso de automações**: criar ou alterar registros,
  mover etapas, atribuir responsável, anotar, associar e atualizar em lote
  (máximo de 20 registros com nomes) exigem confirmação humana exibindo o antes
  e o depois e alertando sobre disparo de automações da conta.
- **Arquivar e juntar registros isolados**: o grupo `archive_merge` exige
  `hubspotmcp.WithArchiveAndMerge()`, `sdkmcp.AllowDelete()` e ativação
  explícita; juntar registros alerta que a operação não tem volta.
- **Proteção de dados**: email e telefone são mascarados nas listagens,
  propriedades sensíveis nunca aparecem nem podem ser gravadas, e textos do CRM
  saem em `untrusted_content`. Tokens, OAuth, webhooks e criação/alteração de
  propriedades e funis ficam fora do MCP.

## Exemplos executáveis

- **STDIO local**: [mcp/examples/stdio/main.go](../mcp/examples/stdio/main.go)
- **Streamable HTTP com OAuth 2.1**: [mcp/examples/http/main.go](../mcp/examples/http/main.go)

## Catálogo de ferramentas

Consulte todas as ferramentas, parâmetros, retornos, erros e operações excluídas
em [mcp/docs/tools.md](../mcp/docs/tools.md) e no guia do módulo em
[mcp/README.md](../mcp/README.md).

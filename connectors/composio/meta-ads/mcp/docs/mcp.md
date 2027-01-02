# Servidor MCP do Meta Ads

Este guia explica como conectar assistentes de IA às suas contas do Meta Ads pelo Composio usando o módulo `github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp`, construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp).

## Modelo de segurança

1. **Somente leitura por padrão**: sem flags extras, o servidor expõe apenas consultas de contas de anúncios, gasto e resultados com moeda e período, campanhas (incluindo paradas ou com erro), conjuntos, anúncios, detalhes de objeto e atividades.
2. **Posse de conta conferida**: cada conta no `AccountRegistry` fixa `UserID` e `ConnectedAccountID` no servidor; antes de cada chamada, o servidor confirma no Composio que a conexão pertence ao usuário cadastrado e ao toolkit `metaads`.
3. **Criar nasce pausado**: `metaads_create_paused_campaign` cria campanhas estritamente em status `PAUSED` para que nenhum valor seja gasto antes de ativação explícita.
4. **Tudo que gasta fica no grupo isolado `spend`**: ativar objetos (`metaads_activate_object`) e alterar orçamentos (`metaads_adjust_budget`) exigem `WithSpend()`, permissão de escrita, seleção explícita do grupo `spend` e confirmação humana.
5. **Dinheiro exato sem ponto flutuante**: valores monetários entram como texto decimal exato (`"80.00"` para moedas com 2 casas como BRL/USD ou `"2000"` para moedas sem casas como JPY), validados contra a moeda real da conta de anúncios e exibidos com antes/depois, unidade mínima (centavos) e tipo (diário ou total).
6. **Proteção contra prévia desatualizada**: se o orçamento atual ou o estado do objeto mudar entre a prévia e a confirmação, o token é recusado com `preview_changed` (`go-sdk-mcp v0.3.0`).
7. **Exclusão permanente isolada**: `metaads_delete_object` fica no grupo isolado `permanent_delete` (`WithPermanentDelete()`).

## Catálogo de ferramentas

Veja a referência completa gerada em [tools.md](tools.md) e [tools.json](tools.json).

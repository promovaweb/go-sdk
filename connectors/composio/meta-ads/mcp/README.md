# Servidor MCP do Meta Ads (`meta-ads-composio-sdk-go/mcp`)

Módulo Go independente que expõe um servidor Model Context Protocol (MCP) seguro para o Meta Ads via Composio, construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp) e o [meta-ads-composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio/meta-ads).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp
```

## Destaques

- **Perfil padrão somente leitura**: consulta contas de anúncios, gasto e resultados com moeda e período, campanhas paradas ou com erro, conjuntos, anúncios, detalhes de objeto e atividades.
- **Criar nasce pausado**: `metaads_create_paused_campaign` sempre cria em `PAUSED`.
- **Grupo isolado `spend` (`WithSpend()`)**: ativações e alterações de orçamento com moeda conferida, aritmética inteira exata em centavos/unidades mínimas, distinção clara entre orçamento diário e total e conferência antes/depois na confirmação.
- **Grupo isolado `permanent_delete` (`WithPermanentDelete()`)**: exclusão permanente sob permissão explícita.

## Documentação e exemplos

- Guia completo: [docs/mcp.md](docs/mcp.md)
- Referência de ferramentas com prévias reais: [docs/tools.md](docs/tools.md)
- Exemplo STDIO: [examples/stdio/main.go](examples/stdio/main.go)
- Exemplo Streamable HTTP + OAuth 2.1: [examples/http/main.go](examples/http/main.go)

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

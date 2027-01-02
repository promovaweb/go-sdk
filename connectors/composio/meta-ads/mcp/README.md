# Servidor MCP do Meta Ads (`meta-ads-go-sdk/connectors/composio/mcp`)

Módulo Go independente que expõe um servidor Model Context Protocol (MCP) seguro para o Meta Ads via Composio, construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp) e o [meta-ads-go-sdk/connectors/composio](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio/meta-ads).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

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


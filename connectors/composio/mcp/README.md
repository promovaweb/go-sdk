# Composio MCP (`github.com/promovaweb/go-sdk/connectors/composio/mcp`)

Servidor MCP do Composio construído sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para administrar contas conectadas, serviços (toolkits), ferramentas, registros de execução e gatilhos direto do seu assistente de IA.

## Segurança por padrão

- **Somente leitura por padrão**: o perfil padrão expõe apenas consultas de contas conectadas, saúde/reconexão, serviços, ferramentas, registros de execução (com limite de período e itens) e gatilhos.
- **Identidade fixa no cadastro**: cada conta registrada vincula um `UserID` imutável (nunca recebido como argumento). Respostas sem dono verificado são recusadas em ações/detalhes e omitidas nas listagens com `complete: false`.
- **Sem segredos nas respostas**: tokens, chaves, credenciais de `auth_config`, `link_token` e links de conexão em registros são removidos ou redigidos; descrições de ferramentas, registros e resultados externos saem como `Untrusted`.
- **Grupos isolados**: desconexão e exclusão (`disconnect` via `WithDisconnect()`) e execução controlada de ferramentas (`tool_execute` via `WithAllowedTools(...)`) nunca ligam com `WithAllGroups()`. Lista vazia em `WithAllowedTools()` recusa qualquer execução; proxy livre e Tool Router ficam fora.
- **Sem desvio de eventos**: `egress_url` só existe nos gatilhos quando o servidor configura explicitamente `WithEgressHosts(...)` com hosts HTTPS permitidos.
- **Prévia completa e confirmação humana**: toda escrita, desconexão ou execução exibe serviço, conta, estado atual e argumentos completos (preservando números inteiros grandes e sem cortar destinatários), com proteção `uncertain_outcome` em falhas após envio.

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

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/mcp
```

## Referência das ferramentas

Veja a lista completa de grupos, ferramentas, parâmetros, retornos e erros em [docs/tools.md](docs/tools.md) (e o espelho estruturado em [docs/tools.json](docs/tools.json)).

## Exemplos prontos

- STDIO local: [`examples/stdio/`](examples/stdio/)
- Streamable HTTP com OAuth 2.1: [`examples/http/`](examples/http/)


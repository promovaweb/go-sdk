# Hotmart MCP (`github.com/promovaweb/go-sdk/connectors/hotmart/mcp`)

Servidor MCP da Hotmart construído sobre [`go-sdk-mcp`](https://github.com/promovaweb/go-sdk-mcp) para consultar vendas, comissões, reembolsos, assinaturas, produtos, cupons, links de pagamento, alunos do Hotmart Club e eventos direto do seu assistente de IA.

## Segurança por padrão

- **Somente leitura e sandbox por padrão**: contas de produção exigem `hotmartmcp.WithProduction()` no registro e no servidor.
- **Contas isoladas por usuário**: gerenciadas por `accounts.Registry`, sem misturar contas entre usuários nem expor credenciais.
- **Grupos isolados**: ações financeiras (`money`) e cancelamento de assinaturas (`subscription_cancel`) só ligam quando ativados pela option própria e pelo nome do grupo, nunca por "todos os grupos".
- **Prévia completa e confirmação humana**: toda escrita e exclusão exibe ambiente, conta, dados atuais lidos da API e indicação de envio de email ao cliente.
- **Proteção contra duplicidade**: falhas de rede, prazo, `WriteResponseError` ou HTTP 5xx após escrita retornam `uncertain_outcome` com a ferramenta de leitura que confere o estado antes de qualquer nova tentativa.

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
go get github.com/promovaweb/go-sdk/connectors/hotmart/mcp
```

## Referência das ferramentas

Veja a lista completa de grupos, ferramentas, parâmetros, retornos e erros em [docs/tools.md](docs/tools.md) (e o espelho estruturado em [docs/tools.json](docs/tools.json)).

## Exemplos prontos

- STDIO local: [`examples/stdio/`](examples/stdio/)
- Streamable HTTP com OAuth 2.1: [`examples/http/`](examples/http/)


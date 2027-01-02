# Documentação do Asaas SDK para Go

SDK da Promovaweb para você integrar o Asaas no seu sistema desenvolvido em Go (`github.com/promovaweb/go-sdk/connectors/asaas`).

- [Referência de métodos do SDK](methods.md): todos os serviços, métodos, opções, helpers, webhooks, tipos e exemplos em Go.
- [Primeiros passos](getting-started.md): instalação do módulo e primeira chamada no Sandbox.
- [Cobranças, parcelamentos e cartão](payments.md): Pix, boleto, cartão de crédito, parcelamentos, carnê em PDF, splits, documentos e segurança em escrita.
- [Assinaturas, links e checkout](subscriptions.md): assinaturas recorrentes, carnê, notas fiscais, links de pagamento e sessões de checkout.
- [Pix, Pix Automático e Pix Recorrente](pix.md): chaves, QR Codes, pagamentos Pix, autorizações e recorrências.
- [Transferências, contas, antecipações e financeiro](transfers.md): Pix/TED, contas Asaas, pagamento de boletos, antecipações, saldo e extrato.
- [Notas fiscais e informações fiscais](invoices.md): emissão de NFS-e, certificado digital, Portal Nacional e tabelas de códigos tributários.
- [Subcontas, escrow, minha conta e White Label](subaccounts.md): subcontas com chave única em `Secret`, conta escrow, taxas, BC Protege+ e documentos.
- [Catálogo completo de serviços e métodos](services.md): índice de todos os serviços e métodos do SDK.
- [Autenticação](authentication.md): chave de API no header `access_token`, tipo `Secret` e `User-Agent`.
- [Configuração e ambientes](configuration.md): options, variáveis `ASAAS_*`, `Production` e `Sandbox`.
- [Transporte HTTP, retries e limites](http.md): timeouts, segurança de escrita (sem retry), `RateLimit-*`, `Retry-After` em 403 e limite de 50 `GET` simultâneos.
- [Erros](errors.md): `*APIError`, array `errors[]`, `HasCode` e sentinelas HTTP.
- [Paginação](pagination.md): `offset` e `limit` (1 a 100), `hasMore`, `totalCount`, `List` e `All`.
- [Webhooks](webhooks.md): verificação do header `asaas-access-token` em tempo constante e rotação de token.
- [Testes e servidor falso](testing.md): testes determinísticos com `asaastest` e testes opcionais no Sandbox.
- [Arquitetura](architecture.md): organização de arquivos, `Money`, `Date` e padrão de recursos.
- [Servidor MCP](../mcp/docs/mcp.md): conecte assistentes de IA ao Asaas com modo somente leitura por padrão, confirmação em escritas e trava para produção e saídas de dinheiro.
- [Referência das ferramentas MCP](../mcp/docs/tools.md): cada ferramenta do servidor MCP, com parâmetros, permissões, confirmação, exemplos e erros.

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

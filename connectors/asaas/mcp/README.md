# Asaas MCP (`github.com/promovaweb/go-sdk/connectors/asaas/mcp`)

Servidor MCP (Model Context Protocol) da Promovaweb para você integrar o Asaas
a assistentes de IA em Go, construído sobre
[`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) e
[`connectors/asaas`](https://github.com/promovaweb/go-sdk/tree/main/connectors/asaas).

## O que o assistente consegue responder de imediato

O servidor nasce **somente leitura** e em **sandbox**, com ferramentas no
perfil padrão (`asaas_*`) pensadas para perguntas do dia a dia de quem tem
empresa:

- Quanto recebi neste mês ou nesta semana (`asaas_financial_summary`, `asaas_payment_statistics`)
- Qual é o saldo disponível agora (`asaas_get_balance`)
- Quem está atrasado ou o que vence esta semana (`asaas_list_payments` com presets no fuso `America/Sao_Paulo`)
- Se uma cobrança específica foi paga (`asaas_get_payment`, com linha digitável e Pix copia e cola)
- Dados e cobranças de um cliente (`asaas_list_customers` com CPF/CNPJ mascarado; `asaas_get_customer` com documento completo)
- Assinaturas ativas, parcelamentos, extrato e transferências (`asaas_list_subscriptions`, `asaas_get_subscription`, `asaas_list_installments`, `asaas_list_transactions`, `asaas_list_transfers`)
- Contas configuradas (`asaas_list_accounts`, exibindo apelido e ambiente `sandbox` ou `production`)

Todos os totais são somados com `asaas.Money` (centavos BRL, nunca `float64`), e
quando a página não traz todos os registros a resposta avisa explicitamente
(`total_scope: "page"` e `total_warning`).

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

## Proteções de segurança

- **Ambiente sempre visível**: toda resposta e toda prévia de confirmação trazem `environment: sandbox` ou `production`. Contas de produção são recusadas no registro e na subida do servidor sem a opção explícita `asaasmcp.WithProduction()`.
- **Movimentação de dinheiro isolada**: transferências, pagamento de Pix QR Code, pagamento de boletos, recarga de celular, antecipações e estornos vivem no grupo `money_out`, desligado por padrão. Exige `asaasmcp.WithMoneyOut()`, permissão de escrita e confirmação humana mostrando o valor por extenso em reais, o destino completo e o saldo atual. Nunca repete sozinho; falha de rede, prazo ou 5xx retorna `uncertain_outcome`.
- **Cobranças com aviso controlado**: criar ou alterar cobrança exige confirmação com nome do cliente consultado na API, valor por extenso, vencimento, forma e aviso ao cliente. Notificações ao cliente começam desligadas e só ligam com `notify_customer: true` explícito.
- **Alteração segura**: toda ferramenta de alteração lê o registro atual e preserva os campos omitidos.
- **Exclusões de segurança**: criar/encerrar/mudar conta e subcontas, chaves de API, dados de cartão (número, CVV), senhas, `walletId` e envio/download de documentos em arquivo ficam fora do servidor.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/asaas/mcp
```

## Exemplos prontos

- STDIO local: [`examples/stdio`](examples/stdio/main.go)
- HTTP com login OAuth 2.1 e isolamento por usuário: [`examples/http`](examples/http/main.go)

## Documentação

- [Guia do servidor MCP](docs/mcp.md): configuração, segurança, perfis e exemplos de uso.
- [Referência completa das ferramentas](docs/tools.md): todas as ferramentas MCP, parâmetros, permissões, prévia de confirmação, retorno e erros.
- [Esquema estruturado das ferramentas](docs/tools.json): catálogo em JSON gerado da mesma fonte para sites e automações.


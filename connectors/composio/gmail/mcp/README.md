# Servidor MCP do Gmail pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp`, package `gmailmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do Gmail via Composio a assistentes de IA com perfil padrão somente
leitura, confirmação humana em todas as escritas e isolamento por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp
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

## Segurança e garantias

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `gmail`) é verificada no servidor antes de executar ações.
- **Proteção contra injeção em e-mail:** assunto, corpo, remetente, destinatários, trechos e nomes de anexo são devolvidos como `sdkmcp.Untrusted`. Texto escondido ou fora da tela em HTML (`display:none`, `visibility:hidden`, `opacity:0`, `font-size:0`, `height:0`/`width:0`, `position:absolute` fora da tela, `clip`/`clip-path`, `transform`, cor igual ao fundo, texto branco/transparente, comentários, `<script>`, `<style>` e caracteres invisíveis) é removido e sinalizado como proteção de melhor esforço (a lista não cobre todas as técnicas visuais possíveis). O destino dos links é exibido ao lado do texto com alerta quando o domínio do texto difere do destino; links e imagens nunca são abertos ou baixados.
- **Perfil padrão somente leitura:** expõe apenas 10 ferramentas para triagem diária (não lidos de hoje em `America/Sao_Paulo`, busca por pessoa/assunto/período, leitura de mensagem e conversa inteira, rascunhos pendentes e marcadores).
- **Grupos isolados desligados por padrão:**
  - `send` (`gmailmcp.WithSendEmail()`): enviar, responder (com `reply_all` listando cada pessoa), encaminhar e enviar rascunho. A confirmação exibe conta, todos os destinatários (`to`, `cc`, `bcc` sem cortar), assunto, corpo inteiro e anexos, destacando destinatários fora da conversa. Nunca reenvia automaticamente.
  - `permanent_delete` (`gmailmcp.WithPermanentDelete()`): exclusão permanente de mensagens, conversas, lotes (até 20), rascunhos e marcadores sem passar pela Lixeira.
- **Lotes limitados e anexos seguros:** arquivamento, lixeira e exclusão em lote aceitam no máximo 20 IDs únicos e exibem remetente e assunto de cada mensagem na prévia. O download de anexos (`attachments`) impõe limite de 2 MiB em memória e nunca grava em disco nem abre URLs remotas.
- **Filtros e encaminhamento automático fora do MCP:** `CreateFilter`, `DeleteFilter`, `GetAutoForwarding`, `ListForwardingAddresses` e configurações administrativas ficam excluídos com motivo registrado em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := gmailmcp.NewAccountRegistry()
_ = reg.Register("local", gmailmcp.Account{
	Alias:              "trabalho",
	Label:              "Gmail Trabalho",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GMAIL_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID"),
})
srv, _ := gmailmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).


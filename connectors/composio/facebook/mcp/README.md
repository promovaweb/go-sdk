# Servidor MCP do Facebook pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp`, package `facebookmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações de Páginas do Facebook via Composio a assistentes de IA com perfil
padrão somente leitura, confirmação humana em toda ação de escrita e isolamento
por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `facebook`) é verificada no servidor antes de executar ações.
- **Conteúdo externo marcado como `Untrusted`:** nomes de Páginas, textos de publicações, comentários, mensagens do Messenger, nomes de autores e links saem marcados como `sdkmcp.Untrusted`, com remoção de caracteres Unicode invisíveis e mascaramento de segredos e Page access tokens (`EAA...`). Links e mídias remotas nunca são abertos ou baixados.
- **Perfil padrão somente leitura:** expõe consulta de contas, perfil conectado, Páginas gerenciadas (sem Page access tokens), detalhes da Página, publicações, agendamentos, comentários, métricas da Página e do post e leitura de conversas e mensagens do Messenger.
- **Escrita comum opcional (`write`):** desligada por padrão (`sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`). Cobre edição de post, reagendamento dentro da janela aceita pela Meta, criação e edição de comentários, sempre com confirmação mostrando o nome da Página, antes/depois e aviso de visibilidade pública na internet.
- **Grupos isolados desligados por padrão:**
  - `publish` (`facebookmcp.WithPublish()`): publicação imediata de texto/link, foto por URL `https://` e agendamento na Página, com aviso em destaque de visibilidade pública na internet.
  - `messenger` (`facebookmcp.WithMessenger()`): envio de mensagens privadas no Messenger da Página para pessoas externas, exibindo nome da Página, destinatário pelo nome (ou aviso destacado quando indisponível) e corpo integral.
  - `delete` (`facebookmcp.WithDelete()` + `sdkmcp.AllowDelete()`): exclusão permanente de publicações e comentários, exibindo na prévia o autor, o texto e a quantidade de comentários ou respostas que serão perdidos.
- **Operações fora do servidor MCP:** anúncios e contas de anúncios da Meta (cobertos pelo pacote dedicado `meta-ads-go-sdk/connectors/composio`), administração de papéis/agências/aplicativos, bloqueio de usuários, uploads binários e formatos avançados ficam excluídos com motivo objetivo em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := facebookmcp.NewAccountRegistry()
_ = reg.Register("local", facebookmcp.Account{
	Alias:              "pagina",
	Label:              "Página Principal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_FACEBOOK_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID"),
})
srv, _ := facebookmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).


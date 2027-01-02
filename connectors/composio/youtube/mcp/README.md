# Servidor MCP do YouTube pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp`, package `youtubemcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do YouTube via Composio a assistentes de IA com perfil padrão somente
leitura, confirmação humana completa nas escritas e isolamento estrito por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `youtube`) é conferida no servidor antes de executar ações.
- **Proteção contra conteúdo externo e segredos de transmissão:** títulos, descrições, nomes de canais, playlists, comentários e legendas saem como `sdkmcp.Untrusted`. Chaves e URLs de transmissão ao vivo (`streamName`, `rtmp://`, `rtmps://`) são removidas automaticamente de saídas e erros.
- **Perfil padrão somente leitura:** expõe apenas consultas de contas, canais, estatísticas, vídeos do canal, detalhes de vídeos, busca, playlists, itens de playlist, comentários, respostas, analytics e faixas de legenda.
- **Grupos opcionais e isolados desligados por padrão:**
  - `write` (`sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`): criar/editar playlists (preservando campos existentes), adicionar vídeo em playlist e editar metadados de vídeo sem alterar `privacy_status` (listando campos não controlados na prévia e relatando `unrequested_changes` após releitura).
  - `publish` (`youtubemcp.WithPublish()` + `sdkmcp.AllowWrite()`): alterar a privacidade/publicação de vídeo (`youtube_set_video_privacy`) com conferência de canal próprio e aviso de exposição pública na internet.
  - `comments` (`youtubemcp.WithComments()` + `sdkmcp.AllowWrite()`): publicar, responder e editar comentários públicos na internet com texto completo na prévia.
  - `delete` (`youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()`): exclusão permanente de vídeos, playlists, itens de playlist e comentários (mostrando o que será perdido, incluindo respostas perdidas).
- **Operações fora do MCP:** transmissões ao vivo/chaves RTMP, chat ao vivo, uploads binários de vídeo/capa/legenda/banner, moderação de spam/abuso, inscrições/avaliações, Posts PILOT-ONLY e administração avançada ficam excluídos com justificativa em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := youtubemcp.NewAccountRegistry()
_ = reg.Register("local", youtubemcp.Account{
	Alias:              "canal",
	Label:              "Canal Principal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_YOUTUBE_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID"),
})
srv, _ := youtubemcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).


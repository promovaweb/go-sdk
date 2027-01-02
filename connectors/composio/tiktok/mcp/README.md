# Servidor MCP do TikTok pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/tiktok/mcp`, package `tiktokmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do TikTok via Composio a assistentes de IA com perfil padrão somente
leitura, confirmação humana completa nas escritas e isolamento estrito por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/tiktok/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `tiktok`) é conferida no servidor antes de executar ações.
- **Proteção contra conteúdo externo:** nome de exibição, bio, títulos, descrições, legendas, nomes de colaboradores, HTML/título de oEmbed e motivos de falha do provedor são devolvidos como `sdkmcp.Untrusted` com mascaramento de segredos. Links e mídias externas nunca são abertos ou baixados pelo servidor, e IDs de vídeos e publicações são sempre tratados como string exata sem conversão por ponto flutuante.
- **Perfil padrão somente leitura:** expõe apenas consultas de contas cadastradas, estatísticas de perfil, regras de publicação do criador (`QueryCreatorInfo`), listagem e consulta de vídeos públicos, resumo de vídeos recentes, status de publicação, oEmbed e colaborações.
- **Grupos isolados desligados por padrão:**
  - `write` (`tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()`): envio de rascunhos de vídeo (`publish=false`) e fotos (`MEDIA_UPLOAD`) para a caixa de entrada sem publicar no perfil, cancelamento de download por URL e resposta a convites de colaboração (com aviso explícito de vínculo público ao aceitar).
  - `publish` (`tiktokmcp.WithPublish()` + `sdkmcp.AllowWrite()`): publicação direta de vídeo e carrossel de fotos por URL HTTPS. Toda prévia consulta `QueryCreatorInfo`, bloqueia níveis de privacidade não permitidos pela conta (como aplicativos não auditados restritos a `SELF_ONLY`), exibe URLs, legenda/título/descrição inteiros, divulgação de conteúdo pago ou de marca (`brand_content_toggle` e `brand_organic_toggle`), aviso de visibilidade pública e o alerta de que o toolkit do TikTok não possui ferramenta para apagar publicações.
  - `destructive` (`tiktokmcp.WithDestructive()` + `sdkmcp.AllowDelete()`): saída irreversível de colaboração aceita (`tiktok_leave_collaboration`).
- **Operações fora do MCP:** leitura de arquivos locais (`UploadVideoStream`, `UploadVideos`), polling prolongado (`WaitPublishStatus`), wrappers brutos cobertos pelos atalhos validados (`PublishPhoto`, `LeaveCollaboration`) e portabilidade/download de dados pessoais (`AddDataRequest`, `CancelDataRequest`, `CheckDataRequest`, `DownloadUserData`) ficam excluídos com justificativa em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := tiktokmcp.NewAccountRegistry()
_ = reg.Register("local", tiktokmcp.Account{
	Alias:              "principal",
	Label:              "TikTok Principal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_TIKTOK_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID"),
})
srv, _ := tiktokmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).


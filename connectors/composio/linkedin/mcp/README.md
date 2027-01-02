# Servidor MCP do LinkedIn pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp`, package `linkedinmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do LinkedIn via Composio a assistentes de IA com perfil padrão
somente leitura, confirmação humana em toda publicação ou exclusão e isolamento
por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `linkedin`) é verificada no servidor antes de executar ações.
- **Conteúdo externo marcado como `Untrusted`:** nomes, títulos profissionais, textos de publicações, comentários e descrições de empresas saem marcados como `sdkmcp.Untrusted`, com remoção de caracteres Unicode invisíveis e mascaramento de segredos e tokens.
- **Perfil padrão somente leitura:** expõe consulta de contas, perfil autenticado, empresas administradas, tamanho da rede, estatísticas de página e publicações, leitura de post, listagem de reações e perfil por URN, com conferência de URN/ID em toda leitura por identificador, listas vazias sempre como `[]` e paginação fiel sem inventar totais.
- **Grupos isolados desligados por padrão:**
  - `publish` (`linkedinmcp.WithPublish()` + `sdkmcp.AllowWrite()`): publicação de post de texto, compartilhamento de artigo/URL `https://` e criação de comentário em post existente. A confirmação identifica o perfil ou empresa publicadora pelo nome, verifica o papel `APPROVED` da conta ao publicar por empresa, valida o limite em caracteres Unicode conforme o LinkedIn, mostra o texto integral, lista menções que serão notificadas e destaca aviso de visibilidade pública.
  - `permanent_delete` (`linkedinmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()`): exclusão permanente de publicações e comentários. A prévia lê a publicação ou o comentário real na API do LinkedIn antes de confirmar (recusando se não conseguir ler) e mostra exatamente o conteúdo que será perdido irreversivelmente.
- **Operações fora do servidor MCP:** uploads binários de imagem, vídeo e documento (incluindo URLs pré-assinadas), exclusões legadas redundantes, segmentação de anúncios, definição de grupos e identidade redundante ficam excluídos com motivo objetivo em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := linkedinmcp.NewAccountRegistry()
_ = reg.Register("local", linkedinmcp.Account{
	Alias:              "pessoal",
	Label:              "LinkedIn Pessoal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_LINKEDIN_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID"),
})
srv, _ := linkedinmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).


<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Instagram SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Instagram SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/instagram.svg" alt="Instagram" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Instagram, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/instagram/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/instagram/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/instagram/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/instagram-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/instagram"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/instagram.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/instagram-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/instagram-composio-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar o Instagram neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: publicar uma foto aguardando o container ficar FINISHED e listar comentários recentes da publicação]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/instagram-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Instagram ao seu assistente de IA (MCP)**

```text
Quero conectar o Instagram ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/instagram-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar as credenciais no Composio e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar publicação, resposta pública a comentários ou exclusão permanente) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas tipadas do Instagram**: publicação, containers, perfil, mídias, Stories, lives, insights, comentários, menções, mensagens diretas (DM), anexos, templates, perfil do Messenger, fluxos de boas-vindas e webhooks.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Instagram direto do ambiente; `NewClient(base, ...)` reaproveita um `*composio.Client` de `github.com/promovaweb/go-sdk/connectors/composio`.
- **Publicação segura sem post duplicado**: `PublishPhoto`, `PublishVideo` e `PublishCarousel` aguardam obrigatoriamente `FINISHED`, devolvem os IDs de containers já criados em falha, nunca repetem escritas sozinhos e retornam `ErrPublishResultUncertain` se a publicação responder sem `media_id`.
- **Versão fixada do toolkit**: todas as chamadas fixam `DefaultVersion = "20261225_00"` por padrão (substituível por `WithVersion` ou `COMPOSIO_INSTAGRAM_VERSION`), evitando quebras silenciosas com mudanças upstream.
- **Classificação de erros da Meta**: `*ProviderError` (`ErrProviderAPI` e `composio.ErrProviderError`) separa erros da Meta / Instagram Graph API (código, subcódigo, status HTTP, tipo e `fbtrace_id`) de erros da plataforma Composio, preservando a redação de credenciais e dados pessoais.
- **Dependência única e testes sem rede**: depende apenas de `github.com/promovaweb/go-sdk/connectors/composio` e funciona com o servidor falso `composiotest` e `testing/synctest`.
- **Servidor MCP em módulo separado (`mcp/`)**: expõe consulta de perfil, posts, métricas e comentários sem resposta no perfil padrão somente leitura, com moderação opcional e publicação, resposta pública e exclusão permanente isoladas por padrão, sem adicionar dependências ao módulo raiz. Veja [mcp/README.md](mcp/README.md) e [Referência das ferramentas MCP](mcp/docs/tools.md).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/instagram@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela (`COMPOSIO_API_KEY`) e de uma conta **Instagram Comercial (Business) ou de Criador (Creator)** conectada lá ([como conectar](docs/connect-account.md)); contas pessoais são recusadas pela Meta.

Defina a chave da Composio e o ID da conta Instagram conectada:

```bash
export COMPOSIO_API_KEY="ak_sua_chave_composio"
export COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID="ca_sua_conta_instagram"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

func main() {
	ig, err := instagram.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := ig.GetUserInfo(context.Background(), instagram.GetUserInfoParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var profile map[string]any
	if err := res.Decode(&profile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%v (log=%s)\n", profile["username"], res.LogID)
}
```

Você também pode reaproveitar uma conexão `composio.Client` já existente com `NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
ig, err := instagram.NewClient(base,
	instagram.WithConnectedAccountID(os.Getenv("COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID")),
)
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=instagram-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=instagram-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=instagram-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=instagram-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Publicar foto aguardando `FINISHED`

```go
res, err := ig.PublishPhoto(ctx, instagram.PublishPhotoRequest{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/foto.jpg",
	Caption:  "Foto publicada em Go pelo Composio",
	AltText:  "Descrição acessível da imagem",
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

### Publicar carrossel com fotos e vídeos

```go
res, err := ig.PublishCarousel(ctx, instagram.PublishCarouselRequest{
	IGUserID: "17841400000000001",
	Caption:  "Carrossel de exemplo",
	Items: []instagram.CarouselItem{
		{ImageURL: "https://cdn.example.com/slide-1.jpg", AltText: "Slide 1"},
		{VideoURL: "https://cdn.example.com/slide-2.mp4"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

Exemplos executáveis curtos por caso de uso em [examples/profile](examples/profile/main.go), [examples/publish-photo](examples/publish-photo/main.go), [examples/publish-reel](examples/publish-reel/main.go), [examples/publish-carousel](examples/publish-carousel/main.go), [examples/comments](examples/comments/main.go) e [examples/shared-client](examples/shared-client/main.go). Todos os exemplos de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`.

## Erros e novas tentativas

Erros da Meta / Instagram Graph API chegam como `*instagram.ProviderError`, compatível com `errors.Is` em `instagram.ErrProviderAPI`, `composio.ErrProviderError` e `composio.ErrToolExecution`, enquanto erros da plataforma Composio permanecem como `*composio.ToolExecutionError` ou `*composio.APIError`:

```go
res, err := ig.PublishPhoto(ctx, req)
if errors.Is(err, instagram.ErrProviderAPI) {
	var provErr *instagram.ProviderError
	if errors.As(err, &provErr) {
		return fmt.Errorf("meta code=%s subcode=%s log=%s: %w", provErr.Code, provErr.Subcode, provErr.LogID, err)
	}
}
if errors.Is(err, instagram.ErrPublishResultUncertain) || errors.Is(err, composio.ErrWriteResponseUnreadable) {
	return fmt.Errorf("verifique a conta antes de repetir (container=%s): %w", res.ContainerID, err)
}
```

Detalhes completos em [Erros](docs/errors.md) e [Publicação de conteúdo](docs/publishing.md).

## Testes na sua aplicação

Use `composiotest` (de `github.com/promovaweb/go-sdk/connectors/composio/composiotest`) para testar integrações sem rede e sem publicar nada de verdade:

```go
srv := composiotest.NewServer(t)
srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
	return composio.ToolExecuteResponse{
		Successful: true,
		Data:       json.RawMessage(`{"username":"promovaweb"}`),
	}
})

ig, err := instagram.NewClient(srv.Client(), instagram.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Publicação de conteúdo](docs/publishing.md)
- [Comentários e mensagens](docs/comments-and-messages.md)
- [Erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Instagram e da Meta](docs/limits.md)
- [Catálogo de ferramentas](docs/tools.md)
- [Servidor MCP (módulo `mcp/`)](mcp/README.md)
- [Ferramentas do servidor MCP](mcp/docs/tools.md)
- [Arquitetura](docs/architecture.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/instagram-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/instagram-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/instagram/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

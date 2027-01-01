<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="LinkedIn SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">LinkedIn SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/linkedin.svg" alt="LinkedIn" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o LinkedIn, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/linkedin/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/linkedin/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/linkedin/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/linkedin-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/linkedin"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/linkedin.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/linkedin-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/linkedin-composio-sdk-go"></a>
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
Quero integrar o LinkedIn neste projeto com o SDK da Promovaweb para Go, pelo Composio.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: publicar um post com imagem na Página da empresa quando sair uma nova versão]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/linkedin-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o LinkedIn ao seu assistente de IA (MCP)**

```text
Quero conectar o LinkedIn ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go, pelo Composio.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/linkedin-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais variáveis preciso configurar, suba com o perfil padrão somente leitura (pergunte antes de ligar publicação ou exclusão permanente) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit LinkedIn**: métodos tipados com nomes naturais em Go para posts, artigos/URLs, imagens, vídeos, documentos, comentários, reações, perfis, Company Pages, estatísticas e segmentação de anúncios, com validação de campos obrigatórios antes do envio.
- **Atalhos multi-etapa prontos para produção**: `PublishImagePost` (inicializa upload, envia bytes sem chaves da Composio, aguarda `AVAILABLE` e publica com `ImageFromURN`), `PublishVideoPost` (envia vídeo, aguarda `AVAILABLE` e publica) e `UploadDocumentAndWait` (envia PDF/PPTX/DOCX e aguarda `AVAILABLE` sem publicar).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente LinkedIn em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261225_00"`) em toda chamada para evitar quebras silenciosas de `latest`, configurável por `WithVersion` ou `COMPOSIO_LINKEDIN_VERSION`.
- **Erros do LinkedIn separados da Composio**: falhas da API do LinkedIn retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, preservando a redação de credenciais e dados pessoais.
- **Proteção contra post duplicado**: publicar, comentar, enviar mídia e apagar nunca se repetem sozinhos nem seguem redirecionamentos; falhas preservam o URN já criado, nunca publicam fora do estado `AVAILABLE` (`ErrAssetNotReady`) e devolvem `ErrPublishResultUncertain` quando o retorno vem sem `post_id`.
- **Servidor MCP em módulo separado (`mcp/`)**: conecta assistentes de IA ao LinkedIn pelo Composio com perfil padrão somente leitura, grupos isolados de publicação e exclusão permanente sob confirmação completa e exemplos STDIO e HTTP OAuth 2.1 ([saiba mais](mcp/README.md)).
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/linkedin@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela (`COMPOSIO_API_KEY`) e da sua conta do LinkedIn conectada lá ([como conectar](docs/connect-account.md)). O OAuth gerenciado publica no perfil pessoal; para Páginas de Empresa, use seu próprio app aprovado pelo LinkedIn como Custom Auth Config.

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta LinkedIn conectada em `COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID="ca_sua_conta_linkedin"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

func main() {
	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := li.GetMyInfo(context.Background(), linkedin.GetMyInfoParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente LinkedIn (e outros toolkits da Composio):

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

li, err := linkedin.NewClient(base,
	linkedin.WithConnectedAccountID("ca_sua_conta_linkedin"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=linkedin-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=linkedin-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=linkedin-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=linkedin-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Publicar um post com imagem (`PublishImagePost`)

```go
res, err := li.PublishImagePost(ctx, linkedin.PublishImagePostRequest{
	Author:      "urn:li:person:abc123",
	Commentary:  "Novo post com imagem publicado pelo Composio.",
	Body:        imageReader,
	ContentType: "image/png",
})
if err != nil {
	return fmt.Errorf("imagem %s (status=%s): %w", res.ImageURN, res.Status, err)
}
fmt.Println(res.PostID)
```

### Publicar um post de vídeo (`PublishVideoPost`)

```go
res, err := li.PublishVideoPost(ctx, linkedin.PublishVideoPostRequest{
	Title:      "Demonstração rápida",
	Commentary: "Confira a novidade em vídeo.",
	UploadParams: linkedin.UploadVideoParams{
		VideoURL: "https://cdn.example.com/demo.mp4",
	},
})
if err != nil {
	return fmt.Errorf("vídeo %s (status=%s): %w", res.VideoURN, res.Status, err)
}
fmt.Println(res.PostID)
```

Exemplos executáveis e curtos para cada caso principal (os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Consultar perfil autenticado](examples/profile/main.go)
- [Publicar post de texto](examples/text-post/main.go)
- [Publicar post com imagem](examples/image-post/main.go)
- [Publicar post com vídeo](examples/video-post/main.go)
- [Enviar documento e aguardar processamento](examples/document-upload/main.go)
- [Comentar em um post](examples/comment/main.go)
- [Compartilhar um `*composio.Client`](examples/shared-client/main.go)

## Erros e novas tentativas

Falhas da API do LinkedIn retornam `*linkedin.ProviderError`, compatível com `errors.Is(err, linkedin.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando problemas de escopo ou política do LinkedIn (como `403` sem `w_organization_social`) de falhas da plataforma Composio (`composio.ErrToolExecution`):

```go
_, _, err := li.CreatePost(ctx, linkedin.CreatePostParams{
	Author:     "urn:li:organization:123",
	Commentary: "Atualização da empresa",
})
if errors.Is(err, linkedin.ErrProviderAPI) {
	var pe *linkedin.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("linkedin status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Erros e proteção contra duplicação](docs/errors.md) e [Limites e permissões do LinkedIn](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar chamadas do LinkedIn sem rede e sem risco de publicar em contas reais:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"id":"urn:li:share:123"}`),
	})
})

li, err := linkedin.NewClient(srv.Client(), linkedin.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP (`mcp/`)](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Publicar conteúdo](docs/publishing.md)
- [Comentários e reações](docs/comments-and-engagement.md)
- [Erros e proteção contra duplicação](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites e permissões do LinkedIn](docs/limits.md)
- [Lista de ferramentas](docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/linkedin-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/linkedin-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/linkedin/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

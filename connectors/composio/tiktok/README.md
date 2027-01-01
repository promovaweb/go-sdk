<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="TikTok SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">TikTok SDK para Go, pelo Composio</h1>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tiktok-dark.svg">
    <img alt="TikTok" src="docs/assets/tiktok.svg" height="48">
  </picture>
</p>

<p align="center">
  <img alt="Composio" src="docs/assets/composio.svg" height="24">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o TikTok, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/tiktok/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/tiktok/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/tiktok/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/tiktok-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/tiktok"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/tiktok.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/tiktok-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/tiktok-composio-sdk-go"></a>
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
Quero integrar o TikTok, pelo Composio, neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar um vídeo para a caixa de entrada como rascunho e acompanhar o status de processamento]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/tiktok-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o TikTok ao seu assistente de IA (MCP)**

```text
Quero conectar o TikTok, pelo Composio, ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/tiktok-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde obter a chave da Composio e a conta conectada do TikTok e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de rascunhos, publicação direta ou saída de colaborações) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit TikTok**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente TikTok em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261228_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_TIKTOK_VERSION`.
- **Erros do TikTok separados da Composio**: falhas da API do TikTok retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Atalhos seguros para as tarefas mais comuns**: envio contínuo de vídeo para rascunho por padrão (`UploadVideoStream`), carrossel de 1 a 35 fotos (`PublishPhotos`), consulta de status com `ready` e `in_inbox` (`WaitPublishStatus`), painel de vídeos recentes em lotes de 20 (`RecentVideosSummary`) e saída confirmada de colaboração (`LeaveCollab`).
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/tiktok@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela (`COMPOSIO_API_KEY`) e da sua conta do TikTok conectada lá ([como conectar](docs/connect-account.md)). Aplicativos ainda não auditados pelo TikTok só publicam vídeos diretos como privados (`SELF_ONLY`); para publicar publicamente, é preciso aprovação do aplicativo no TikTok ou enviar para a caixa de entrada como rascunho.

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta TikTok conectada em `COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

func main() {
	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	summary, err := client.RecentVideosSummary(context.Background(), tiktok.RecentVideosInput{
		PageSize: 10,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Vídeos públicos: %d\n", len(summary.Videos))
}
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=tiktok-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=tiktok-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=tiktok-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=tiktok-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Enviar vídeo para o rascunho e acompanhar status (`UploadVideoStream` + `WaitPublishStatus`)

```go
f, err := os.Open("corte.mp4")
if err != nil {
	return err
}
defer f.Close()

// Publish fica false por padrão: envia para a caixa de entrada como rascunho.
up, err := client.UploadVideoStream(ctx, tiktok.UploadVideoStreamInput{
	FileName: "corte.mp4",
	MIMEType: "video/mp4",
	Body:     f,
})
if err != nil {
	return err
}

status, err := client.WaitPublishStatus(ctx, tiktok.WaitPublishStatusInput{
	PublishID: up.PublishID,
})
if err != nil {
	return err
}
fmt.Println(status.State, status.RawStatus)
```

### Carrossel de fotos (`PublishPhotos`)

```go
posted, err := client.PublishPhotos(ctx, tiktok.PublishPhotosInput{
	PhotoURLs:  []string{"https://seu-dominio-verificado.com/1.jpg", "https://seu-dominio-verificado.com/2.jpg"},
	CoverIndex: 0,
	Title:      "Carrossel",
})
if err != nil {
	return err
}
fmt.Println(posted.PublishID, posted.Mode)
```

Exemplos executáveis e curtos (veja [examples/README.md](examples/README.md); os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Enviar vídeo para o rascunho](examples/upload-draft/main.go)
- [Publicar carrossel de fotos](examples/post-photos/main.go)
- [Enviar cortes em lote](examples/upload-batch/main.go)
- [Painel dos últimos vídeos](examples/recent-videos/main.go)
- [Embed público via oEmbed](examples/oembed/main.go)

## Erros e novas tentativas

Falhas da API do TikTok retornam `*tiktok.ProviderError`, compatível com `errors.Is(err, tiktok.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando limites ou permissões do TikTok de erros da plataforma Composio. Operações de escrita ou irreversíveis nunca se repetem sozinhas; se `publish_id` não vier na resposta, o pacote avisa para conferir no TikTok antes de repetir.

```go
_, err := client.PublishPhotos(ctx, in)
if errors.Is(err, tiktok.ErrProviderAPI) {
	var pe *tiktok.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("tiktok status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Tratamento de erros](docs/errors.md) e [Limites do TikTok](docs/limits.md).

## Testes na sua aplicação

Use `httptest.NewServer` (ou `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest`) com `composio.WithBaseURL` para testar chamadas do TikTok sem rede e sem alterar a conta real:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"data":{"status":"SEND_TO_USER_INBOX"},"log_id":"log_1"}`))
}))
defer srv.Close()

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
if err != nil {
	t.Fatal(err)
}
client, err := tiktok.NewClient(base, tiktok.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Servidor MCP

O módulo separado [`github.com/promovaweb/go-sdk/connectors/composio/tiktok/mcp`](mcp/README.md)
expõe o TikTok via Composio para assistentes de IA com perfil padrão somente
leitura, isolamento por conta, proteção contra conteúdo externo (`Untrusted`) e
confirmação humana completa nos grupos isolados de rascunhos, publicação direta
e saída de colaborações. Veja a referência completa em [Ferramentas MCP](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP](mcp/README.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Publicação de vídeos, fotos e status](docs/publishing.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do TikTok](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Exemplos executáveis](examples/README.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/tiktok-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/tiktok-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/tiktok/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

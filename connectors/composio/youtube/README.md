<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="YouTube SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">YouTube SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/youtube.svg" alt="YouTube" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o YouTube, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/youtube/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/youtube/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/youtube/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/youtube-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/youtube"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/youtube.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/youtube-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/youtube-composio-sdk-go"></a>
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
Quero integrar o YouTube neste projeto com o SDK da Promovaweb para Go, pelo Composio.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: consultar estatísticas em lote dos vídeos do canal e subir um vídeo privado com legenda usando o servidor falso nos testes]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/youtube-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o YouTube ao seu assistente de IA (MCP)**

```text
Quero conectar o YouTube ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go, pelo Composio.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/youtube-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde pegar a chave do Composio e o ID da conta conectada do YouTube e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, publicação, comentários ou exclusão) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit YouTube**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Seis atalhos prontos para produção**: `UploadVideoStream` (envio em fluxo, sempre `"private"` por padrão), `SetThumbnail`, `VideoStats` (lotes automáticos de até 50 vídeos), `ListComments` (paginação com proteção contra cursor repetido), `ReplyComment` e `UploadCaption` (legendas até 100 MiB).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente YouTube em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261221_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_YOUTUBE_VERSION`.
- **Erros do YouTube separados da Composio e proteção de segredos**: falhas da API do YouTube retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`) e chaves de transmissão ao vivo (`streamName`, `rtmp://`, `rtmps://`) nunca aparecem em erros nem em `String()`.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/youtube@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela (`COMPOSIO_API_KEY`) e da sua conta do YouTube conectada lá ([como conectar](docs/connect-account.md)). Recursos como upload público e verificação de canal seguem as regras e cotas da API de Dados do YouTube.

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta YouTube conectada em `COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

func main() {
	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.VideoStats(context.Background(), youtube.VideoStatsInput{
		VideoIDs: []string{"dQw4w9WgXcQ"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range res.Videos {
		if v.ViewCount != nil {
			fmt.Printf("%s: %d visualizações\n", v.Title, *v.ViewCount)
		}
	}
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=youtube-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=youtube-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=youtube-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=youtube-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Enviar vídeo privado por leitura contínua (`UploadVideoStream`)

```go
f, err := os.Open("aula.mp4")
if err != nil {
	return err
}
defer f.Close()

// Sem PrivacyStatus informado, o vídeo sobe sempre como "private".
res, err := client.UploadVideoStream(ctx, youtube.UploadVideoStreamInput{
	FileName:    "aula.mp4",
	MIMEType:    "video/mp4",
	Body:        f,
	Title:       "Aula 01",
	Description: "Resumo prático da aula.",
	CategoryID:  "27",
})
if err != nil {
	return err
}
fmt.Println(res.VideoID, res.PrivacyStatus)
```

### Raio-X em lote de vários vídeos (`VideoStats`)

```go
stats, err := client.VideoStats(ctx, youtube.VideoStatsInput{
	VideoIDs: []string{"dQw4w9WgXcQ", "9bZkp7q19f0"},
})
if err != nil {
	return err
}
for _, v := range stats.Videos {
	if v.ViewCount != nil && v.LikeCount != nil {
		fmt.Printf("%s: %d visualizações, %d curtidas\n", v.ID, *v.ViewCount, *v.LikeCount)
	}
}
```

Exemplos executáveis e curtos (veja [examples/README.md](examples/README.md); os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Raio-X de 50 vídeos de uma vez](examples/video-xray/main.go)
- [Legendas automáticas no canal](examples/upload-captions/main.go)
- [Moderação e resposta a comentários](examples/moderate-comments/main.go)
- [Organizador de séries em playlists](examples/organize-playlist/main.go)
- [Relatório semanal do canal](examples/weekly-analytics/main.go)

## Erros e novas tentativas

Falhas da API do YouTube retornam `*youtube.ProviderError`, compatível com `errors.Is(err, youtube.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando cotas ou permissões do YouTube de erros da plataforma Composio. Chaves de transmissão ao vivo (`streamName`, `rtmp://`, `rtmps://`) são redigidas automaticamente em erros e em `String()`. Operações de escrita ou exclusão nunca se repetem sozinhas.

```go
_, err := client.SetThumbnail(ctx, youtube.SetThumbnailInput{
	VideoID:      "dQw4w9WgXcQ",
	ThumbnailURL: "https://example.com/capa.jpg",
})
if errors.Is(err, youtube.ErrProviderAPI) {
	var pe *youtube.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("youtube status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Tratamento de erros](docs/errors.md) e [Limites do YouTube](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` (ou `httptest.NewServer`) para testar chamadas do YouTube sem rede e sem alterar o canal real:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"items":[]}`),
	})
})

client, err := youtube.NewClient(srv.Client(), youtube.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Servidor MCP

O módulo separado [`github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp`](mcp/README.md)
expõe o YouTube via Composio para assistentes de IA com perfil padrão somente
leitura, isolamento por conta, proteção contra conteúdo externo (`Untrusted`),
redação de chaves de transmissão ao vivo e confirmação humana completa nos
grupos de playlists/metadados, publicação/privacidade, comentários públicos e
exclusão permanente. Veja a referência completa em [Ferramentas MCP](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP](mcp/README.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Atalhos de alto nível](docs/shortcuts.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros e redação de segredos](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites e recursos piloto do YouTube](docs/limits.md)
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
Leia https://raw.githubusercontent.com/promovaweb/youtube-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/youtube-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/youtube/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

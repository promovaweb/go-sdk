<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Drive SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Drive SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-drive.svg" alt="Google Drive" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Drive, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-drive/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-drive/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-drive/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-drive-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-drive"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-drive.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-drive-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-drive-composio-sdk-go"></a>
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
Quero integrar o Google Drive neste projeto com o SDK da Promovaweb para Go, pelo Composio.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar um PDF para uma pasta do cliente e gerar o link de leitura]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-drive-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Drive ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Drive ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go, pelo Composio.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-drive-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais variáveis preciso configurar, suba com o perfil padrão somente leitura (pergunte antes de ligar qualquer escrita, compartilhamento ou exclusão) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Drive**: métodos tipados com nomes naturais em Go para arquivos, pastas, permissões, comentários, revisões, drives compartilhados, alterações e Google Workspace, com validação de parâmetros obrigatórios antes do envio.
- **Atalhos seguros para o dia a dia**: `UploadStream` (envio em fluxo sem carregar o arquivo inteiro na memória), `Download` e `DownloadTo` (download e exportação em fluxo sem enviar chaves da Composio, com timeout de inatividade e proteção contra truncamento), `Search`, `MakeFolder` e `Share` (com trava explícita para acesso público e transferência de propriedade).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Drive em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261228_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_GOOGLEDRIVE_VERSION`.
- **Erros do Google Drive separados da Composio**: falhas da API do Google Drive retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, sem expor URLs assinadas, tokens ou dados pessoais.
- **Proteção contra escrita duplicada**: operações de escrita e exclusão nunca se repetem sozinhas; exclusões irreversíveis ficam claramente marcadas na documentação.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-drive@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google Drive conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google Drive conectada em `COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID="ca_sua_conta_drive"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

func main() {
	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := client.Search(context.Background(), drive.SearchRequest{
		Query:    "trashed = false",
		PageSize: 10,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, f := range res.Files {
		fmt.Printf("%s (%s)\n", f.Name, f.ID)
	}
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente Google Drive (e outros toolkits da Composio):

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

client, err := drive.NewClient(base,
	drive.WithConnectedAccountID("ca_sua_conta_drive"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-drive-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-drive-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-drive-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-drive-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Enviar arquivo em fluxo (`UploadStream`)

```go
up, err := client.UploadStream(ctx, drive.UploadStreamRequest{
	Name:     "relatorio.pdf",
	MIMEType: "application/pdf",
	Body:     fileReader,
	FolderID: "id_da_pasta",
})
if err != nil {
	return err
}
fmt.Println(up.FileID)
```

### Baixar em fluxo (`DownloadTo`) e compartilhar (`Share`)

```go
res, err := client.DownloadTo(ctx, drive.DownloadRequest{
	FileID: "id_do_arquivo",
}, outFile)
if err != nil {
	return err
}
fmt.Println(res.String()) // URL assinada nunca aparece em String()

perm, err := client.Share(ctx, drive.ShareRequest{
	FileID:       "id_do_arquivo",
	Type:         "user",
	Role:         "reader",
	EmailAddress: "equipe@exemplo.com",
})
```

Exemplos executáveis e curtos (os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Organizador automático de pasta (PDFs)](examples/organize-pdfs/main.go)
- [Auditoria de links públicos](examples/audit-public-links/main.go)
- [Backup de URL direto para o Drive](examples/backup-from-url/main.go)
- [Kit de pastas por cliente](examples/client-folder-kit/main.go)
- [Monitor de novos documentos](examples/watch-new-docs/main.go)
- [Guia dos exemplos](examples/README.md)

## Erros e novas tentativas

Falhas da API do Google Drive retornam `*drive.ProviderError`, compatível com `errors.Is(err, drive.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`. Operações de escrita e exclusão nunca são repetidas automaticamente, URLs assinadas nunca aparecem em erros e `Share` exige `AllowPublic: true` para acesso público e `AllowOwnershipTransfer: true` para transferir propriedade.

```go
var pe *drive.ProviderError
if errors.As(err, &pe) {
	return fmt.Errorf("drive status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
}
```

Detalhes completos em [Tratamento de erros](docs/errors.md) e [Limites do Google Drive](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` (ou `net/http/httptest`) para testar chamadas do Google Drive sem acessar a API real:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"id":"fld_1","name":"Projetos"}`),
	})
})

client, err := drive.NewClient(srv.Client(), drive.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Servidor MCP (`mcp/`)](mcp/README.md) — guia do servidor MCP, exemplos STDIO/HTTP e [referência de ferramentas](mcp/docs/tools.md)
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Arquivos e pastas](docs/files-and-folders.md)
- [Compartilhamento e permissões](docs/sharing-and-permissions.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Google Drive](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/google-drive-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-drive-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-drive/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

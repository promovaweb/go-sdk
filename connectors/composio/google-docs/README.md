<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Docs SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Docs SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-docs.svg" alt="Google Docs" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Docs, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-docs/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-docs/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-docs/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-docs-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-docs"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-docs.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-docs-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-docs-composio-sdk-go"></a>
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
Quero integrar o Google Docs pelo Composio neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar um documento a partir de Markdown e preencher um modelo com marcadores quando uma proposta for gerada]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-docs-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Docs ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Docs ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-docs-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais credenciais do Composio preciso criar e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, sobrescrita ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Docs**: métodos tipados com nomes naturais em Go para documentos, Markdown, texto, abas, cabeçalhos, rodapés, tabelas, imagens, Drive e planilhas, com validação de campos obrigatórios antes do envio.
- **Cinco atalhos de alto nível sem JSON cru**: `CreateFromMarkdown` (criar documento formatado a partir de Markdown), `FillTemplate` (copiar modelo e preencher `{{marcadores}}` avisando quando algum não for encontrado), `AppendText` (acrescentar texto ao final), `ReadText` (ler texto simples) e `ExportPDF` (exportar PDF inline ou por referência).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Docs em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261214_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_GOOGLEDOCS_VERSION`.
- **Erros do Google Docs separados da Composio**: falhas da API do Google Docs retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, preservando a redação de credenciais e dados pessoais.
- **Segurança em escritas e exclusões**: operações de escrita e exclusão definitiva (como `DeleteTab`) nunca se repetem sozinhas; conteúdo de documentos, valores preenchidos e tokens não aparecem nas mensagens de erro.
- **Servidor MCP opcional (`mcp/`)**: submódulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp`) sobre [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp), somente leitura por padrão, com escrita sob confirmação e sobrescrita ou exclusões em grupos isolados.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-docs@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google Docs conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google Docs conectada em `COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID="ca_sua_conta_googledocs"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

func main() {
	cli, err := docs.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{
		DocumentID: os.Getenv("GOOGLEDOCS_DOCUMENT_ID"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(res.Text)
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente Google Docs e outros toolkits da Composio:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

cli, err := docs.NewClient(base,
	docs.WithConnectedAccountID("ca_sua_conta_googledocs"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-docs-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-docs-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-docs-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-docs-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Criar documento a partir de Markdown (`CreateFromMarkdown`)

```go
res, _, err := cli.CreateFromMarkdown(ctx, docs.CreateFromMarkdownInput{
	Title:    "Pauta da Semana",
	Markdown: "# Pauta\n\n- Revisar entregas\n- Priorizar próxima sprint\n",
})
if err != nil {
	return err
}
fmt.Println(res.DocumentID, res.URL)
```

### Preencher modelo com marcadores (`FillTemplate`)

```go
res, _, err := cli.FillTemplate(ctx, docs.FillTemplateInput{
	TemplateID: "id-do-modelo",
	Title:      "Proposta Acme",
	Values: map[string]string{
		"cliente": "Acme Ltda",
		"valor":   "R$ 12.000,00",
		"prazo":   "30 dias",
	},
})
if errors.Is(err, docs.ErrPlaceholdersUnmatched) {
	fmt.Println("Marcadores ausentes:", res.Unmatched)
} else if err != nil {
	return err
}
fmt.Println(res.DocumentID, res.URL)
```

Exemplos executáveis e curtos (os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes` — veja [examples/README.md](examples/README.md)):

- [Markdown para Google Doc formatado](examples/markdown-to-doc/main.go)
- [Gerador de propostas a partir de modelo](examples/proposal-template/main.go)
- [Exportação instantânea em PDF](examples/export-pdf/main.go)
- [Relatório com tabela automática](examples/table-report/main.go)
- [Conferência de marcadores pendentes](examples/check-placeholders/main.go)

## Erros e novas tentativas

Falhas da API do Google Docs retornam `*docs.ProviderError`, compatível com `errors.Is(err, docs.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando problemas de cota, permissão ou documento inexistente de falhas da plataforma Composio (`composio.ErrToolExecution`):

```go
_, _, err := cli.ReadText(ctx, docs.ReadTextInput{DocumentID: "doc_123"})
if errors.Is(err, docs.ErrProviderAPI) {
	var pe *docs.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("docs status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Tratamento de erros](docs/errors.md) e [Limites do Google Docs](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar chamadas do Google Docs sem rede e sem alterar documentos reais:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"text":"Conteúdo de teste"}`),
	})
})

cli, err := docs.NewClient(srv.Client(), docs.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Atalhos de alto nível](docs/helpers.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Google Docs](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Servidor MCP (módulo separado)](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/google-docs-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-docs-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-docs/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

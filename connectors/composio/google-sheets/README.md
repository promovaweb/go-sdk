<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Planilhas SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Planilhas SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-sheets.svg" alt="Google Sheets" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Planilhas, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-sheets/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-sheets/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-sheets/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-sheets-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-sheets"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-sheets.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-sheets-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-sheets-composio-sdk-go"></a>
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
Quero integrar o Google Planilhas neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: ler linhas de vendas por cabeçalho e acrescentar novos pedidos com ValueInputRaw usando composiotest nos testes]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-sheets-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Planilhas ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Planilhas ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-sheets-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da Composio e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita ou exclusão de abas) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Sheets**: métodos tipados com nomes naturais em Go para leitura, escrita, upsert por chave, consultas SQL, agregações, formatação, gráficos, exportação em PDF/XLSX e gestão de abas, com validação de campos obrigatórios antes do envio.
- **Atalhos prontos para o dia a dia**: `ReadRows` (lê intervalo como linhas mapeadas por cabeçalho preservando números grandes e colunas duplicadas), `AppendRows` (acrescenta linhas), `UpdateRange` (atualiza célula ou intervalo) e `Create` (cria planilha e opcionalmente grava dados iniciais na primeira aba devolvida).
- **Segurança contra injeção de fórmulas**: os atalhos de escrita enviam `ValueInputOption: "RAW"` por padrão; `USER_ENTERED` só é usado quando solicitado explicitamente.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Sheets em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261224_00"`) em toda chamada para evitar quebras silenciosas de `latest`, configurável por `WithVersion` ou `COMPOSIO_GOOGLESHEETS_VERSION`.
- **Erros do Google Sheets separados da Composio**: falhas da API do Google Sheets retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, sem expor dados das células nem credenciais.
- **Escritas sem repetição automática**: operações de escrita e exclusão nunca são repetidas sozinhas; ações irreversíveis ficam marcadas na documentação.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-sheets@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google Planilhas conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google Sheets conectada em `COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID="ca_sua_conta_google_sheets"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

func main() {
	client, err := sheets.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := client.ReadRows(context.Background(), sheets.ReadRowsRequest{
		SpreadsheetID: "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms",
		Range:         "'Vendas'!A1:E100",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("colunas=%v linhas=%d log_id=%s\n", res.Headers, len(res.Rows), res.LogID)
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente Google Sheets (e outros toolkits da Composio):

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

client, err := sheets.NewClient(base,
	sheets.WithConnectedAccountID("ca_sua_conta_google_sheets"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-sheets-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-sheets-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-sheets-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-sheets-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Acrescentar linhas com `RAW` por padrão (`AppendRows`)

```go
res, err := client.AppendRows(ctx, sheets.AppendRowsRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Clientes'!A:C",
	Rows: [][]any{
		{"ana@example.com", "Ana Silva", "Pro"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.UpdatedRange)
```

### Criar planilha com cabeçalhos e linhas iniciais (`Create`)

```go
res, err := client.Create(ctx, sheets.CreateRequest{
	Title:   "Vendas 2027",
	Headers: []string{"Data", "Cliente", "Valor"},
	Rows: [][]any{
		{"2027-01-01", "Ana Silva", 1500},
	},
})
if err != nil {
	return fmt.Errorf("planilha %s: %w", res.SpreadsheetID, err)
}
fmt.Println(res.SpreadsheetURL)
```

Exemplos executáveis e curtos em [examples/README.md](examples/README.md) (os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Upsert de clientes por e-mail sem duplicar linhas](examples/upsert-customers/main.go)
- [Consulta SQL SELECT direto na aba](examples/query-sales/main.go)
- [Exportar aba como relatório em PDF paisagem](examples/export-pdf-report/main.go)
- [Agregação de coluna e referência de gatilho de meta](examples/monitor-metric-trigger/main.go)
- [Limpeza com localizar/substituir e ordenação da tabela](examples/clean-and-sort/main.go)

## Erros e novas tentativas

Falhas da API do Google Sheets retornam `*sheets.ProviderError`, compatível com `errors.Is(err, sheets.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando limites de cota (`429`) ou permissão (`403`) de falhas da plataforma Composio (`composio.ErrToolExecution`):

```go
_, err := client.UpdateRange(ctx, sheets.UpdateRangeRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Vendas'!B2",
	Values:        [][]any{{"Aprovado"}},
})
if errors.Is(err, sheets.ErrProviderAPI) {
	var pe *sheets.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("sheets status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Tratamento de erros e segurança](docs/errors.md) e [Limites e cotas do Google Sheets](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar chamadas do Google Sheets sem rede e sem alterar planilhas reais:

```go
srv := composiotest.NewServer(t)
srv.HandleTool(sheets.SlugGetValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
	return composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"range":"'Vendas'!A1:B2","values":[["Nome","Valor"],["Ana",100]]}`),
	}
})

client, err := sheets.NewClient(srv.Client(), sheets.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Atalhos de leitura e escrita](docs/helpers.md)
- [Tratamento de erros e segurança](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites e cotas do Google Sheets](docs/limits.md)
- [Lista de ferramentas](docs/tools.md)
- [Servidor MCP do Google Planilhas](mcp/README.md)
- [Ferramentas MCP](mcp/docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/google-sheets-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-sheets-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-sheets/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

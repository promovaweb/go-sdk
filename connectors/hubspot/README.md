<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="HubSpot SDK para Go" height="96">
</p>

<h1 align="center">HubSpot SDK para Go</h1>

<p align="center">
  <img src="docs/assets/hubspot.svg" alt="HubSpot" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar a HubSpot no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/hubspot/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/hubspot/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/hubspot/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/hubspot-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/hubspot"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/hubspot.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/hubspot-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/hubspot-sdk-go"></a>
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
Quero integrar a HubSpot neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar um contato, abrir um negócio com valor Decimal e associar os dois no CRM]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/hubspot-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar a HubSpot ao seu assistente de IA (MCP)**

```text
Quero conectar a HubSpot ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/hubspot-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar o token de Private App e em qual variável colocar, suba com o perfil padrão somente leitura e sandbox (pergunte antes de ligar produção, escrita, arquivamento ou fusão de registros) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Recorte focado no CRM essencial**: CRM Objects (motor genérico + atalhos `Contacts`, `Companies`, `Deals`, `Tickets` e `Notes`), Associations v4, Pipelines & Stages v3, Owners v3, Properties v3, Files v3 (upload em fluxo), OAuth v1 e Webhooks v3. O detalhe do escopo está em [Escopo e versões](docs/scope.md).
- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Leitura tipada de propriedades**: `Properties` preserva o valor original em texto e oferece `String`, `Decimal` (sem `float64`), `Int64`, `Bool` e `Time` (RFC 3339 ou milissegundos).
- **Versão de API configurável**: caminhos montados em um único ponto (`WithAPIVersions`), permitindo migrar de `v3`/`v4` para versões por data (`2026-03`) sem alterar assinaturas Go.
- **Retries seguros sem duplicação**: a HubSpot não possui cabeçalho de idempotência; nenhum `POST`, `PUT`, `PATCH` ou `DELETE` se repete sozinho. Apenas `Search` e `BatchRead` (`POST` de leitura) repetem em falha temporária e sem redirecionamento.
- **Suporte explícito a HTTP 207 Multi-Status**: operações em lote devolvem `BatchResult[T]` junto com `*PartialBatchError` (`errors.Is(err, hubspot.ErrPartialSuccess)`) sem inventar itens omitidos pelo servidor.
- **Segurança de segredos e dados pessoais**: credenciais em `Secret`, redação automática de tokens (inclusive no caminho `/oauth/v1/access-tokens/{token}`), URLs assinadas de arquivos e dados pessoais ecoados em erros ou logs.
- **OAuth 2.0 com renovação única**: `NewRefreshTokenSource` com single-flight, `TokenStore` opcional (protegido contra gravação acidental de `[REDACTED]`) e invalidação em 401 sem derrubar tokens novos.
- **Webhooks v3 nativos**: verificação `X-HubSpot-Signature-v3` em tempo constante com janela de 5 minutos, suporte a proxy via `WithWebhookRequestURL` e fallback explícito para v2.
- **Servidor falso em memória**: pacote `hubspottest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/hubspot@latest
```

## Primeiro uso

Defina o token de Private App na variável `HUBSPOT_ACCESS_TOKEN`:

```bash
export HUBSPOT_ACCESS_TOKEN="pat-na1-seu-token"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

func main() {
	client, err := hubspot.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	contact, resp, err := client.Contacts.Create(context.Background(), hubspot.CreateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{
			"email":     "ada@example.test",
			"firstname": "Ada",
			"lastname":  "Lovelace",
		}),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	email, _ := contact.Properties.String("email")
	fmt.Printf("%s %s (%s)\n", contact.ID, email, resp.RequestID)
}
```

Você também pode configurar o cliente diretamente sem variáveis de ambiente:

```go
client, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret(os.Getenv("HUBSPOT_ACCESS_TOKEN"))),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=hubspot-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=hubspot-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=hubspot-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=hubspot-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Criar, ler propriedades tipadas e atualizar um negócio

```go
amount, err := hubspot.ParseDecimal("1950.75")
if err != nil {
	return err
}
props := hubspot.NewProperties(map[string]string{"dealname": "Contrato Anual"})
props.SetDecimal("amount", amount)

created, _, err := client.Deals.Create(ctx, hubspot.CreateObjectParams{Properties: props})
if err != nil {
	return err
}

parsedAmount, ok, err := created.Properties.Decimal("amount")
if err == nil && ok {
	fmt.Println(created.ID, parsedAmount.String())
}
```

### Buscar contatos com iterador (teto de 10.000 resultados)

```go
for contact, err := range client.Contacts.SearchAll(ctx, hubspot.SearchObjectsParams{
	Query:      "ada",
	Properties: []string{"email", "firstname"},
	Limit:      100,
}) {
	if errors.Is(err, hubspot.ErrSearchLimitReached) {
		break
	}
	if err != nil {
		return err
	}
	email, _ := contact.Properties.String("email")
	fmt.Println(contact.ID, email)
}
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/oauth2](examples/oauth2/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

`ParseWebhookEvents` confere a assinatura `X-HubSpot-Signature-v3` em tempo constante, valida a janela de 5 minutos do cabeçalho `X-HubSpot-Request-Timestamp` e decodifica a lista JSON de eventos enviada pela HubSpot. Atrás de proxy reverso, informe a URL pública via `WithWebhookRequestURL`:

```go
events, err := hubspot.ParseWebhookEvents(
	r.Method,
	r.URL.String(),
	body,
	r.Header,
	clientSecret,
	hubspot.WithWebhookRequestURL("https://sua-app.example/webhooks/hubspot"),
)
if errors.Is(err, hubspot.ErrInvalidSignature) {
	http.Error(w, "invalid signature", http.StatusUnauthorized)
	return
}
```

Para assinaturas legadas v2 (apenas quando necessário), use `VerifyWebhookSignatureV2`.

## Erros e novas tentativas

Respostas não `2xx` retornam `*hubspot.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com `CorrelationID`, `Category`, `Errors` e redação automática de segredos e dados pessoais ecoados. Lotes que respondem HTTP `207 Multi-Status` devolvem o `BatchResult[T]` junto com `*PartialBatchError` (`ErrPartialSuccess`):

```go
res, _, err := client.Contacts.BatchCreate(ctx, params)
if errors.Is(err, hubspot.ErrPartialSuccess) {
	var partial *hubspot.PartialBatchError
	if errors.As(err, &partial) {
		fmt.Printf("criados=%d falhas=%d\n", len(res.Results), partial.NumErrors)
	}
}
```

Detalhes completos sobre retries, HTTP 207, escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`) e erros em [Erros](docs/errors.md) e [HTTP, retry e logs](docs/http.md).

## Testes na sua aplicação

Use o pacote `hubspottest` para testar integrações sem rede:

```go
srv := hubspottest.NewServer(t)
srv.AddObject("contacts", hubspot.Object{
	ID:         "501",
	Properties: hubspot.NewProperties(map[string]string{"email": "ada@example.test"}),
})
client := srv.Client()
```

## Servidor MCP

O servidor MCP para assistentes fica no módulo separado `github.com/promovaweb/go-sdk/connectors/hubspot/mcp`, mantendo o SDK principal só na biblioteca padrão do Go. Ele começa em modo somente leitura e somente sandbox para consultar contatos, empresas, negócios com somas exatas por moeda, negócios parados ou vencidos, histórico de contatos, tickets abertos e responsáveis; escrita exige confirmação humana com antes/depois e aviso de automações, e arquivar ou juntar registros fica em grupo isolado.

Veja o [guia do servidor MCP](docs/mcp.md) e o [catálogo de ferramentas](mcp/docs/tools.md).

## Documentação

- [Servidor MCP](docs/mcp.md) e [catálogo de ferramentas](mcp/docs/tools.md)
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Escopo e versões da API](docs/scope.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [HTTP, retry e logs](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes com `hubspottest`](docs/testing.md)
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
Leia https://raw.githubusercontent.com/promovaweb/hubspot-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/hubspot-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/hubspot/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Eduzz SDK para Go" height="96">
</p>

<h1 align="center">Eduzz SDK para Go</h1>

<p align="center">
  <img src="docs/assets/eduzz.svg" alt="Eduzz" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar a Eduzz no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/eduzz/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/eduzz/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/eduzz/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/eduzz-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/eduzz"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/eduzz.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/eduzz-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/eduzz-sdk-go"></a>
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
Quero integrar a Eduzz neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: consultar vendas do MyEduzz e processar webhooks de fatura paga com validação HMAC e DeliveryStore]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/eduzz-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar a Eduzz ao seu assistente de IA (MCP)**

```text
Quero conectar a Eduzz ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/eduzz-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar as credenciais da API e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar cobranças extras, cancelamento de assinaturas ou bloqueio de matrículas) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cobertura completa da API Pública (`https://api.eduzz.com`)**: `Accounts`, `MyEduzz`, `Webhooks`, `Sun`, `Nutror`, `Alpaclass`, `Blinket`, `HeyCamp` e `SafeVideo`, além do fluxo OAuth 2.0 e dos eventos de webhook.
- **OAuth 2.0 com `TokenStore`**: suporta Bearer estático, `client_credentials` (corpo JSON) e `authorization_code` (`AuthorizeURL` + `ExchangeCode`), respeitando o limite de **um único token ativo por aplicativo** via `TokenStore` compartilhado e releitura após HTTP 401.
- **Segurança de credenciais**: tokens e segredos de webhook (`WebhookSecret.Secret`, `originSecret`) sempre em `Secret`, com redação automática de segredos ecoados em erros da API e do endpoint de token.
- **Dinheiro e datas exatas**: valores monetários em `Money` e `Decimal` sem `float64`; filtros de data sempre em UTC com sufixo `Z`.
- **Escritas seguras**: operações que afetam cobrança, apagam dados ou enviam e-mails nunca se repetem sozinhas; `ErrWriteResponseUnreadable` sinaliza escrita aceita com resposta ilegível.
- **Paginação e iteradores**: `Page[T]` (`page`/`itemsPerPage`) e iteradores `iter.Seq2` (`SalesIter`, `SubscriptionsIter`, `ProductsIter`, `CustomersIter`, `AffiliatesIter`, `FinancialStatementIter`, `TransfersIter`, `EventsIter` e mais).
- **Webhooks seguros**: validação `x-signature` HMAC-SHA256 em hexadecimal com comparação em tempo constante e limite de tamanho do corpo.
- **Servidor falso em memória**: pacote `eduzztest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/eduzz@latest
```

## Primeiro uso

Defina o token Bearer na variável `EDUZZ_ACCESS_TOKEN`:

```bash
export EDUZZ_ACCESS_TOKEN="seu-token"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

func main() {
	client, err := eduzz.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	me, resp, err := client.Accounts.Me(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%s <%s> (%s)\n", me.Name, me.Email, resp.RequestID)
}
```

Você também pode configurar o cliente diretamente com OAuth 2.0 `client_credentials` e um `TokenStore` compartilhado:

```go
source, err := eduzz.ClientCredentials(eduzz.ClientCredentialsConfig{
	ClientID:     os.Getenv("EDUZZ_CLIENT_ID"),
	ClientSecret: eduzz.NewSecret(os.Getenv("EDUZZ_CLIENT_SECRET")),
	Store:        mySharedRedisStore,
})
if err != nil {
	return err
}

client, err := eduzz.NewClient(
	eduzz.WithAuth(eduzz.TokenAuth(source)),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=eduzz-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=eduzz-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=eduzz-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=eduzz-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Consultar vendas em um período (datas em UTC)

```go
for sale, err := range client.MyEduzz.SalesIter(ctx, eduzz.ListSalesOptions{
	PageOptions: eduzz.PageOptions{ItemsPerPage: 50},
	StartDate:   time.Now().AddDate(0, 0, -7),
	EndDate:     time.Now(),
	Status:      eduzz.SaleStatusPaid,
}) {
	if err != nil {
		return err
	}
	fmt.Printf("%s %s %s\n", sale.ID, sale.Total.Currency, sale.Total.Value)
}
```

### Listar todos os produtos com iterador

```go
for product, err := range client.MyEduzz.ProductsIter(ctx, eduzz.PageOptions{ItemsPerPage: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(product.ID, product.Name)
}
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/oauth2](examples/oauth2/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

`ParseWebhookRequest` limita o tamanho do corpo (padrão de 1 MiB), confere a assinatura HMAC-SHA256 hexadecimal no header `x-signature` em tempo constante e decodifica o `WebhookEvent` (incluindo `ping` e os eventos documentados da Eduzz):

```go
func newWebhookHandler(secret eduzz.Secret) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		event, err := eduzz.ParseWebhookRequest(r, secret)
		if err != nil {
			switch {
			case errors.Is(err, eduzz.ErrWebhookPayloadTooLarge):
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			case errors.Is(err, eduzz.ErrInvalidSignature):
				http.Error(w, "invalid signature", http.StatusUnauthorized)
			default:
				http.Error(w, "invalid event payload", http.StatusBadRequest)
			}
			return
		}

		// Use event.ID para deduplicar reenvios.
		fmt.Println(event.ID, event.Event)
		w.WriteHeader(http.StatusOK)
	})
}
```

## Erros e novas tentativas

Respostas não `2xx` retornam `*eduzz.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrUnprocessableEntity`, `ErrRateLimited`, `ErrServer`), com redação automática de segredos ecoados pelo servidor e suporte a vários erros em `apiErr.Errors` e `apiErr.HasCode(...)`:

```go
sale, _, err := client.MyEduzz.GetSale(ctx, "99887766")
if errors.Is(err, eduzz.ErrNotFound) {
	return fmt.Errorf("venda não encontrada: %w", err)
}
if err != nil {
	var apiErr *eduzz.APIError
	if errors.As(err, &apiErr) {
		return fmt.Errorf("eduzz: status %d, código %s, link %s: %w", apiErr.StatusCode, apiErr.Code, apiErr.Link, err)
	}
	return err
}
fmt.Println(sale.ID, sale.Total.Value)
```

Escritas aceitas (`2xx`) cujo corpo de resposta vem vazio, cortado ou inválido retornam `ErrWriteResponseUnreadable` junto da `*Response` — não repita a escrita sem consultar o estado antes. Detalhes completos em [Erros](docs/errors.md), [HTTP, retry e logs](docs/http.md) e [Configuração](docs/configuration.md).

## Testes na sua aplicação

Use o pacote `eduzztest` para testar integrações sem rede nem credenciais:

```go
srv := eduzztest.NewServer(t, eduzztest.WithProducts(eduzz.Product{
	ID:   "prod_100",
	Name: "Curso Go",
}))
client := srv.Client()
```

## Servidor MCP

O módulo separado `github.com/promovaweb/go-sdk/connectors/eduzz/mcp` expõe a Eduzz a
assistentes de IA sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp),
mantendo o pacote principal sem dependências externas. O perfil padrão liga
apenas consultas de leitura; escrita em alunos ou eventos e alterações de
assinatura e cobrança dependem de opções explícitas e confirmação humana.

Veja o módulo em [mcp/README.md](mcp/README.md) e o catálogo em
[mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [HTTP, retry e logs](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes com `eduzztest`](docs/testing.md)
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
Leia https://raw.githubusercontent.com/promovaweb/eduzz-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/eduzz-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/eduzz/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="../../assets/logo-light.svg">
    <img src="../../assets/logo-light.svg" alt="Hotmart SDK para Go" width="260">
  </picture>
</p>

<h1 align="center">Hotmart SDK para Go</h1>

<p align="center">
  <img src="docs/assets/hotmart.svg" alt="Hotmart" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar a Hotmart no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/tree/main/connectors/hotmart/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/tree/main/connectors/hotmart/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/tree/main/connectors/hotmart/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/go-sdk"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/hotmart"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/hotmart.svg"></a>
  <a href="../../LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/go-sdk"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este connector faz parte do **[Promovaweb Go SDK](https://github.com/promovaweb/go-sdk)**.
> Instale a skill oficial no seu agente de IA com `npx skills add promovaweb/go-sdk`.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar a Hotmart neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: consultar vendas aprovadas e receber webhook de compra para liberar acesso]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar a Hotmart ao seu assistente de IA (MCP)**

```text
Quero conectar a Hotmart ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais credenciais preciso criar e em quais variáveis colocar, suba com o perfil padrão somente leitura no Sandbox (pergunte antes de ligar produção, escrita, reembolso ou cancelamento) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](../../COMECE-COM-AGENTE.md).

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

## Recursos

- Biblioteca padrão pura: zero dependências externas no `go.mod`.
- Cobertura completa das operações documentadas da API Hotmart Developers: Vendas, Assinaturas, Negociação de Parcelas, Links de Pagamento, Produtos, Cupons, Hotmart Club (v1 e v2), Eventos/Ingressos, Usuário, Conta (GraphQL) e Produtos Físicos/Logística.
- OAuth 2.0 `client_credentials` no formato da Hotmart (`Authorization: Basic` + parâmetros na URL), renovação única concorrente isolada de cancelamentos individuais e proteção contra vazamento de credenciais em erros, logs e redirecionamentos. Suporta também token `Bearer` externo.
- Ambientes `Production` (`https://developers.hotmart.com`), `Sandbox` (`https://sandbox.hotmart.com`) e `DefaultTokenURL` (`https://api-sec-vlc.hotmart.com/security/oauth/token`).
- Segurança em escritas: `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. `Reactivate` e `ReactivateBatch` exigem escolha explícita de `Charge *bool`. Resposta 2xx ilegível em escrita devolve `*WriteResponseError` (`ErrWriteResponseUnreadable`) junto com `*Response`.
- Valores monetários exatos em `Decimal` e `Money` (sem `float64`), datas em milissegundos com `EpochMillis` (rejeitando timestamps inequivocamente em segundos nos filtros) e Custom Response (`select` / `WithSelect`).
- Webhooks v2.0.0 com validação de `X-HOTMART-HOTTOK` em tempo constante, limite de tamanho do corpo, `ID` para deduplicação e decodificadores tipados para os eventos documentados.
- Módulo separado [mcp/](mcp/README.md) com servidor MCP para assistentes de IA, perfil padrão somente leitura, confirmação humana em escritas e suporte a STDIO e HTTP com login OAuth 2.1.
- Objetos com propriedades documentadas modelados como structs Go tipados; servidor falso rigoroso em `hotmarttest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/hotmart
```

## Primeiro uso

Produção e Sandbox usam **credenciais diferentes** criadas em
**Ferramentas > Credenciais Developers** no painel da Hotmart (uma credencial
não muda de ambiente depois de criada). Defina as variáveis de ambiente para
começar no Sandbox:

```bash
export HOTMART_CLIENT_ID="seu-client-id-sandbox"
export HOTMART_CLIENT_SECRET="seu-client-secret-sandbox"
export HOTMART_ENVIRONMENT="sandbox"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

func main() {
	client, err := hotmart.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	me, _, err := client.User.Me(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(me.UCode, me.Name)
}
```

Você também pode configurar o cliente explicitamente em código:

```go
src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
	ClientID:     clientID,
	ClientSecret: hotmart.NewSecret(clientSecret),
})
if err != nil {
	return err
}

client, err := hotmart.NewClient(
	hotmart.WithSandbox(),
	hotmart.WithAuth(hotmart.TokenAuth(src)),
)
```

## Exemplos

### Listar produtos com paginação automática

```go
for prod, err := range client.Products.All(ctx, hotmart.ProductsListOptions{}) {
	if err != nil {
		return err
	}
	fmt.Printf("product=%d %s\n", prod.ID, prod.Name)
}
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/oauth2](examples/oauth2/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

A Hotmart **não assina o corpo** do webhook (não há HMAC sobre o payload). A
autenticação usa o token compartilhado `X-HOTMART-HOTTOK`, verificado em tempo
constante por `ParseWebhookRequest`, com limite de tamanho do corpo e `ev.ID`
para deduplicação (Webhooks v2.0.0):

```go
hottok := hotmart.NewSecret(os.Getenv("HOTMART_HOTTOK"))

http.HandleFunc("/webhooks/hotmart", func(w http.ResponseWriter, r *http.Request) {
	ev, err := hotmart.ParseWebhookRequest(r, hottok)
	if err != nil {
		http.Error(w, "invalid webhook", http.StatusUnauthorized)
		return
	}
	if ev.Event == hotmart.EventPurchaseApproved {
		data, err := ev.PurchaseData()
		if err == nil {
			fmt.Println(ev.ID, data.Purchase.Transaction, data.Purchase.Price.Value)
		}
	}
	w.WriteHeader(http.StatusOK)
})
```

## Erros e novas tentativas

Respostas não-2xx retornam `*hotmart.APIError` compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais e segredos ecoados pelo servidor.

- **Retries apenas em leitura**: somente `GET`, `HEAD` e `OPTIONS` seguem `RetryPolicy`, respeitando `Retry-After` e `RateLimit-Reset`.
- **Escritas protegidas**: `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. Se um `2xx` vier com corpo ilegível, o SDK devolve `*hotmart.WriteResponseError` (`ErrWriteResponseUnreadable`) junto com `*hotmart.Response`.
- **Datas em milissegundos**: filtros de data que recebem timestamp em segundos falham localmente com `ErrSecondsTimestamp`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP, retries e limites](docs/http.md).

## Testes na sua aplicação

Use o pacote `hotmarttest` para testar integrações sem rede:

```go
srv := hotmarttest.NewServer(t)
client := srv.Client()

me, _, err := client.User.Me(t.Context())
```

## Servidor MCP

O módulo separado `github.com/promovaweb/go-sdk/connectors/hotmart/mcp` expõe a Hotmart a
assistentes de IA sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp),
mantendo o pacote principal sem dependências externas. O perfil padrão liga
apenas consultas de leitura em sandbox; produção, escrita, exclusão, operações
financeiras e cancelamento de assinaturas dependem de opções explícitas e
confirmação humana.

Veja o guia em [docs/mcp.md](docs/mcp.md), o módulo em [mcp/README.md](mcp/README.md)
e o catálogo em [mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Catálogo de serviços e operações](docs/services.md)
- [Referência de métodos](docs/methods.md)
- [Servidor MCP](docs/mcp.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Autenticação](docs/authentication.md)
- [Configuração e ambientes](docs/configuration.md)
- [Transporte HTTP, retries e limites](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes e servidor falso](docs/testing.md)
- [Arquitetura](docs/architecture.md)
- [Cobertura de sandbox](docs/sandbox-coverage.md)

## Parte do Promovaweb Go SDK

> Este módulo faz parte do [Promovaweb Go SDK](https://github.com/promovaweb/go-sdk), com módulos independentes, testes 100% offline e skill oficial (`npx skills add promovaweb/go-sdk`).

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/go-sdk/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/go-sdk. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](../../CONTRIBUTING.md) e [LICENSE](../../LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.


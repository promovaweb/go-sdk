<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Brevo SDK para Go" height="96">
</p>

<h1 align="center">Brevo SDK para Go</h1>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brevo-dark.svg">
    <img src="docs/assets/brevo.svg" alt="Brevo" height="48">
  </picture>
</p>

<p align="center">
  SDK da Promovaweb para você integrar a Brevo no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/brevo/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/brevo/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/brevo/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/brevo-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/brevo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/brevo.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/brevo-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/brevo-sdk-go"></a>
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
Quero integrar a Brevo neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar um e-mail transacional com IdempotencyKey quando um pedido for confirmado]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/brevo-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar a Brevo ao seu assistente de IA (MCP)**

```text
Quero conectar a Brevo ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/brevo-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da API e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de mensagens, campanhas ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Cobertura completa da API v3**: serviços tipados cobrindo o OpenAPI oficial (e-mail transacional, contatos, campanhas, remetentes, domínios, webhooks, processos, eventos, SMS, WhatsApp, CRM, automação, conversas, e-commerce, fidelidade e conta principal).
- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Segurança e LGPD**: credenciais (`api-key`, `partner-key`, senhas e tokens) em `Secret`, `partner-key` restrita às rotas `/corporate/*`, e redação automática de credenciais e dados pessoais (e-mail, telefone, nome e conteúdo da mensagem) quando ecoados em erros.
- **Envio seguro sem duplicidade**: operações que enviam mensagens, gastam créditos ou apagam dados nunca se repetem sozinhas; `POST /smtp/email` só repete com `IdempotencyKey` explícita no campo `headers` do JSON (validade de 15 a 30 minutos na Brevo).
- **Tipos precisos**: `Decimal` para dinheiro e pontos (sem `float64`), `ContactIdentifier` para ID, e-mail, identificador externo ou telefone escapado no caminho, `Nullable[T]` para campos opcionais de três estados, e preservação de campos extras em `Extra`.
- **Processos assíncronos e streaming**: `Processes.Wait` com intervalo configurável e contexto, upload multipart em fluxo com prazo de inatividade e validação de cabeçalho, e download em fluxo com limite por chamada.
- **Webhooks sem HMAC**: validação em tempo constante por token Bearer e HTTP Basic, além de faixa de IP com `net/netip`, com erro explícito quando nenhum verificador é configurado.
- **Servidor falso em memória**: pacote `brevotest` para testes determinísticos sem rede e sem disparo real de mensagens.

> **Consentimento e LGPD:** antes de enviar e-mail, SMS, WhatsApp ou campanhas
> para pessoas, garanta o consentimento e a base legal adequados (como a LGPD)
> e siga as políticas e guias oficiais na
> [documentação da Brevo](https://developers.brevo.com/).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/brevo@latest
```

## Primeiro uso

Defina a chave da API na variável `BREVO_API_KEY`:

```bash
export BREVO_API_KEY="xkeysib-sua-chave"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

func main() {
	client, err := brevo.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	account, resp, err := client.Account.Get(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%s (%s) req=%s\n", account.CompanyName, account.Email, resp.RequestID)
}
```

Você também pode configurar o cliente diretamente com `WithAPIKey` (e `WithPartnerKey` para contas Master):

```go
client, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret(os.Getenv("BREVO_API_KEY"))),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=brevo-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=brevo-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=brevo-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=brevo-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Consultar um contato por e-mail e listar contatos com iterador

```go
contact, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("ada@example.test"), nil)
if err != nil {
	return err
}
fmt.Println(contact.ID, contact.Email)

limit := int64(50)
for item, err := range client.Contacts.All(ctx, &brevo.ContactsListOptions{Limit: &limit}) {
	if err != nil {
		return err
	}
	fmt.Println(item.ID, item.Email)
}
```

### Enviar e-mail transacional com `IdempotencyKey`

```go
res, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
	IdempotencyKey: "550e8400-e29b-41d4-a716-446655440000",
	Subject:        "Confirmação do pedido",
	HTMLContent:    "<p>Seu pedido foi confirmado.</p>",
	Sender:         &brevo.EmailSender{Name: "Loja", Email: "pedidos@example.test"},
	To:             []brevo.EmailRecipient{{Name: "Ada", Email: "ada@example.test"}},
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/webhook](examples/webhook/main.go). O exemplo básico exige `BREVO_CONFIRM_SEND=true` para enviar qualquer e-mail.

## Webhooks

A Brevo não assina webhooks com HMAC. `ParseWebhook` exige ao menos um verificador explícito (`WithWebhookBearerToken`, `WithWebhookBasicAuth` ou `WithWebhookAllowedCIDRs` com `WithWebhookRemoteAddr`) e retorna `ErrWebhookNoVerifier` se nenhum for informado:

```go
func newWebhookHandler(token brevo.Secret) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		event, err := brevo.ParseWebhook(body, r.Header, brevo.WithWebhookBearerToken(token))
		if err != nil {
			if errors.Is(err, brevo.ErrWebhookUnauthorized) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "invalid event payload", http.StatusBadRequest)
			return
		}

		fmt.Println(event.Event, event.MessageID)
		w.WriteHeader(http.StatusOK)
	})
}
```

## Erros e novas tentativas

Respostas não `2xx` retornam `*brevo.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrPaymentRequired`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrUnprocessableEntity`, `ErrRateLimited`, `ErrServer`, `ErrWriteResponseUnreadable`), com redação automática de credenciais e dados pessoais ecoados pelo servidor:

```go
contact, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("nao-existe@example.test"), nil)
if errors.Is(err, brevo.ErrNotFound) {
	return fmt.Errorf("contato não encontrado: %w", err)
}
if err != nil {
	var apiErr *brevo.APIError
	if errors.As(err, &apiErr) {
		return fmt.Errorf("brevo: status %d (%s): %w", apiErr.StatusCode, apiErr.Code, err)
	}
	return err
}
fmt.Println(contact.ID)
```

Detalhes completos em [Erros](docs/errors.md), [HTTP, retry e logs](docs/http.md) e [Configuração](docs/configuration.md).

## Testes na sua aplicação

Use o pacote `brevotest` para testar integrações sem rede e sem disparar mensagens reais:

```go
srv := brevotest.NewServer(t)
client := srv.Client(t)

acc, _, err := client.Account.Get(ctx)
if err != nil {
	t.Fatal(err)
}
```

## Servidor MCP

O repositório inclui um servidor MCP em módulo separado (`github.com/promovaweb/go-sdk/connectors/brevo/mcp`) sobre [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp), sem adicionar dependências ao SDK principal. O perfil padrão liga apenas leitura (créditos, remetentes, campanhas, contatos, listas e entregas transacionais), mantendo envio de mensagens, disparo de campanhas e exclusões em grupos isolados com confirmação humana.

Veja o guia em [mcp/README.md](mcp/README.md), o catálogo em [mcp/docs/tools.md](mcp/docs/tools.md) e os exemplos em [mcp/examples/stdio](mcp/examples/stdio/main.go) e [mcp/examples/http](mcp/examples/http/main.go).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP (`mcp/`)](mcp/README.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [HTTP, retry e logs](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes com `brevotest`](docs/testing.md)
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
Leia https://raw.githubusercontent.com/promovaweb/brevo-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/brevo-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/brevo/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

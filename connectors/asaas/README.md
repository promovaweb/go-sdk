<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Asaas SDK para Go" height="96">
</p>

<h1 align="center">Asaas SDK para Go</h1>

<p align="center">
  <img src="docs/assets/asaas.png" alt="Asaas" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Asaas no seu sistema desenvolvido em Go. Escrito apenas com a biblioteca padrão do Go (zero dependências externas).
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/asaas/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/asaas/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/asaas/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/asaas-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/asaas"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/asaas.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/asaas-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/asaas-sdk-go"></a>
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
Quero integrar o Asaas neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: gerar uma cobrança Pix quando um pedido for criado e confirmar o pagamento por webhook]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/asaas-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Asaas ao seu assistente de IA (MCP)**

```text
Quero conectar o Asaas ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/asaas-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave no Sandbox e em qual variável colocar, suba no perfil padrão somente leitura e em sandbox (pergunte antes de ligar produção, escrita ou saída de dinheiro) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cobertura completa da API v3 do Asaas**: clientes, cobranças (Pix, boleto, cartão), parcelamentos, assinaturas, links de pagamento, checkout, Pix, Pix Automático, Pix Recorrente, transferências, pagamento de contas, antecipações, financeiro, notas fiscais, informações fiscais, subcontas, conta escrow, minha conta, White Label, webhooks, notificações, negativações, Serasa, chargebacks, recebíveis, recargas e ações em Sandbox.
- **Autenticação protegida**: header `access_token` com credenciais em `Secret`, validação do prefixo da chave (`$aact_prod_` / `$aact_hmlg_`) contra o ambiente (`Production` ou `Sandbox`) e redação automática de segredos ecoados em erros.
- **Proteção contra duplicidade**: operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) nunca se repetem automaticamente e nunca seguem redirecionamentos.
- **Controle de concorrência**: limite configurável de requisições `GET` simultâneas (`WithMaxConcurrentGETs(DefaultMaxConcurrentGETs)` para o teto de 50 do Asaas).
- **Erros tipados**: `*APIError` (`errors[]`, `HasCode`, sentinelas HTTP, `RateLimit-*` e `Retry-After` em `403`) e `*ResponseDecodeError` para respostas `2xx` ambíguas.
- **Tipos exatos**: valores monetários em `Money` (centavos `BRL`, sem `float64`), taxas em `Decimal` e datas sem hora em `Date` (`AAAA-MM-DD`).
- **Webhooks seguros**: verificação pelo header `asaas-access-token` em tempo constante, rotação de token, constantes tipadas `WebhookEventType` e decodificadores tipados em `WebhookEvent`.
- **Servidor falso em memória**: pacote `asaastest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/asaas
```

## Primeiro uso

Crie uma conta de Sandbox em `https://sandbox.asaas.com`, gere uma chave de API
de Sandbox (prefixo `$aact_hmlg_`) e defina as variáveis de ambiente:

```bash
export ASAAS_API_KEY="sua-chave-de-sandbox"
export ASAAS_ENVIRONMENT="sandbox"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

func main() {
	client, err := asaas.NewClientFromEnv(
		asaas.WithApplicationName("minha-aplicacao/1.0"),
		asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	customer, _, err := client.Customers.Create(context.Background(), asaas.CustomerCreate{
		Name:                 "Maria Silva",
		CPFCNPJ:              "12345678909",
		Email:                new("maria@example.com"),
		NotificationDisabled: new(false),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(customer.ID, customer.Name)
}
```

Você também pode criar o cliente sem ler variáveis de ambiente:

```go
client, err := asaas.NewClient(
	asaas.WithEnvironment(asaas.Sandbox),
	asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
	asaas.WithApplicationName("minha-aplicacao/1.0"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=asaas-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=asaas-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=asaas-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=asaas-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Cobrança Pix com QR Code

```go
amount, _ := asaas.NewMoney(12990, asaas.BRL) // R$ 129,90
due, _ := asaas.ParseDate("2027-01-15")
ref := "pedido-2027-001"

pay, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:          customerID,
	BillingType:       asaas.BillingTypePix,
	Value:             amount,
	DueDate:           due,
	ExternalReference: &ref,
})
if err != nil {
	return err
}
qr, _, err := client.Payments.PixQRCode(ctx, pay.ID)
```

### Boleto e linha digitável

```go
pay, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:    customerID,
	BillingType: asaas.BillingTypeBoleto,
	Value:       amount,
	DueDate:     due,
})
if err != nil {
	return err
}
field, _, err := client.Payments.IdentificationField(ctx, pay.ID)
```

### Cartão de crédito (com token salvo)

```go
pay, _, err := client.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
	Customer:        customerID,
	BillingType:     asaas.BillingTypeCreditCard,
	Value:           amount,
	DueDate:         due,
	CreditCardToken: new(cardToken),
	RemoteIP:        "203.0.113.10",
})
```

### Assinatura mensal

```go
sub, _, err := client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
	Customer:    customerID,
	BillingType: asaas.BillingTypePix,
	Value:       amount,
	NextDueDate: due,
	Cycle:       asaas.SubscriptionCycleMonthly,
})
```

### Transferência Pix

```go
pixKey := "financeiro@example.com"
keyType := asaas.PixKeyTypeEmail
tr, _, err := client.Transfers.Create(ctx, asaas.TransferCreate{
	Value:             amount,
	PixAddressKey:     &pixKey,
	PixAddressKeyType: &keyType,
})
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

Verifique o header `asaas-access-token` em tempo constante e decodifique o
evento de forma tipada:

```go
verifier, err := asaas.NewWebhookVerifier(asaas.NewSecret(os.Getenv("ASAAS_WEBHOOK_TOKEN")))
if err != nil {
	return err
}
event, _, err := verifier.ParseRequest(r)
if err != nil {
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return
}
if event.Event == asaas.WebhookEventPaymentReceived {
	payment, err := event.Payment()
	_ = payment
	_ = err
}
```

## Erros e novas tentativas

Respostas não `2xx` retornam `*asaas.APIError` e casam com as sentinelas HTTP
(`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`,
`ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de
credenciais ecoadas pelo servidor. O SDK lê o array `errors[]` do Asaas (`code`
e `description`) e expõe `apiErr.Errors` e `apiErr.HasCode`:

```go
var apiErr *asaas.APIError
if errors.As(err, &apiErr) {
	if apiErr.HasCode("invalid_cpfCnpj") {
		// Corrija o CPF ou CNPJ antes de tentar novamente.
	}
	if errors.Is(err, asaas.ErrForbidden) && apiErr.RetryAfter > 0 {
		// Bloqueio temporário com header Retry-After.
	}
}
```

- **Retries apenas em leitura**: operações de leitura repetem em falhas transitórias, respeitando `Retry-After` e os headers `RateLimit-*`.
- **Escritas protegidas**: como a API do Asaas não possui chave de idempotência em escritas, `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. Em caso de queda de conexão, timeout ou `*asaas.ResponseDecodeError` (resposta `2xx` truncada ou inválida), o resultado no servidor é desconhecido: não reenvie a escrita às cegas. Preencha sempre `ExternalReference` na criação e consulte a listagem filtrando por `ExternalReference` antes de tentar novamente.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP, retries e limites](docs/http.md).

## Testes na sua aplicação

Use o pacote `asaastest` para testar sem rede:

```go
srv := asaastest.NewServer(t, asaastest.WithCustomers(asaas.Customer{
	ID:      "cus_000000000001",
	Name:    "Maria Silva",
	CPFCNPJ: "12345678909",
}))
client, err := srv.Client()
```

## Limites

A API do Asaas aplica três limites:

- **Rate limit por endpoint**: retorna `429` com `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset` (em segundos).
- **Cota de 12 horas**: até 25.000 requisições por conta a cada 12 horas (`429` com os mesmos headers `RateLimit-*`).
- **Concorrência de GET**: até 50 requisições `GET` simultâneas por conta (`429` sem headers `RateLimit-*`). Ative `WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs)` para limitar no cliente.

## Servidor MCP para assistentes de IA

Se você quer consultar saldo, cobranças vencidas, recebimentos do mês ou dados
de clientes usando um assistente de IA (como Claude, Cursor ou outro cliente
MCP), use o submódulo independente `github.com/promovaweb/go-sdk/connectors/asaas/mcp`:

```bash
go get github.com/promovaweb/go-sdk/connectors/asaas/mcp
```

Ele já começa protegido:

- **Somente leitura por padrão**: ferramentas `asaas_*` pensadas para responder perguntas financeiras do dia a dia sem alterar nada na conta.
- **Sandbox por padrão**: toda resposta mostra se a conta é `sandbox` ou `production`, e contas de produção só entram com `asaasmcp.WithProduction()`.
- **Confirmação antes de agir**: criar ou alterar cobranças, clientes e assinaturas mostra uma prévia clara antes de executar, com avisos ao cliente desligados por padrão.
- **Saída de dinheiro isolada**: transferências, pagamento de Pix, pagamento de boletos, recargas, antecipações e estornos ficam desligados no grupo `money_out` e exigem `asaasmcp.WithMoneyOut()`, confirmação com valor por extenso em reais, destino completo e saldo atual.

Veja o guia em [mcp/README.md](mcp/README.md), o mapa completo em
[mcp/docs/mcp.md](mcp/docs/mcp.md), a referência de todas as ferramentas em
[mcp/docs/tools.md](mcp/docs/tools.md) e os exemplos prontos em
[mcp/examples/stdio](mcp/examples/stdio/main.go) e
[mcp/examples/http](mcp/examples/http/main.go).

## Documentação

- [Índice da documentação](docs/README.md)
- [Referência de métodos do SDK](docs/methods.md)
- [Servidor MCP (assistentes de IA)](mcp/docs/mcp.md)
- [Referência das ferramentas MCP](mcp/docs/tools.md)
- [Catálogo completo de serviços e métodos](docs/services.md)
- [Primeiros passos](docs/getting-started.md)
- [Cobranças, parcelamentos e cartão](docs/payments.md)
- [Assinaturas, links e checkout](docs/subscriptions.md)
- [Pix, Pix Automático e Pix Recorrente](docs/pix.md)
- [Transferências, contas, antecipações e financeiro](docs/transfers.md)
- [Notas fiscais e informações fiscais](docs/invoices.md)
- [Subcontas, escrow, minha conta e White Label](docs/subaccounts.md)
- [Autenticação](docs/authentication.md)
- [Configuração e ambientes](docs/configuration.md)
- [Transporte HTTP, retries e limites](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes e servidor falso](docs/testing.md)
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
Leia https://raw.githubusercontent.com/promovaweb/asaas-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/asaas-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/asaas/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

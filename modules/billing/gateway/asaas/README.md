# `modules/billing/gateway/asaas`: Gateway Asaas para `modules/billing`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/asaas.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/asaas)

O modulo `modules/billing/gateway/asaas` (pacote `asaasbilling`) implementa o contrato
`billing.Gateway` e um `http.Handler` de webhooks idempotentes sobre o conector oficial
`connectors/asaas`.

Suporta **PIX** (QR Code e copia e cola), **Boleto** (linha digitavel), **Cartao de Credito**,
cobrancas avulsas, assinaturas recorrentes e reembolsos totais ou parciais. Todos os valores
monetarios sao representados em `int64` centavos e convertidos diretamente para `asaas.Money`,
evitando imprecisoes de ponto flutuante (`float64`).

## Instalacao e Dependencias

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/asaas
```

- **Modulo**: `github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`
- **Versao minima do Go**: `go 1.27`
- **Dependencias**: `connectors/asaas`, `core/tenant` e `modules/billing` (zero dependencias externas).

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

## Visao Geral de Seguranca

- **Comparacao em tempo constante**: `WithWebhookToken` valida o cabecalho `asaas-access-token` usando `crypto/subtle`.
- **Multi-tenant fail-closed**: sem tenant resolvido por `WithTenantResolver`, o handler rejeita com HTTP `403`.
- **Idempotencia**: eventos reentregues pelo Asaas nao duplicam pagamentos nem mudancas de status.
- **Sandbox por padrao**: mantenha credenciais de producao isoladas em variaveis de ambiente seguras.
- **Sem vazamento de segredos**: tokens de webhook e chaves de API nunca sao incluidos em respostas HTTP ou erros.

## Exemplo Completo com Gateway e Webhooks

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/modules/billing"
	asaasbilling "github.com/promovaweb/go-sdk/modules/billing/gateway/asaas"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := asaas.NewClient(
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(os.Getenv("ASAAS_API_KEY")))),
	)
	if err != nil {
		log.Fatal(err)
	}

	gw, err := asaasbilling.New(
		client,
		asaasbilling.WithDefaultBillingType("PIX"),
		asaasbilling.WithDefaultDueDays(3),
	)
	if err != nil {
		log.Fatal(err)
	}

	svc := billing.NewService(billing.NewMemoryStore())
	svc.RegisterGateway(gw)

	mux := http.NewServeMux()
	mux.Handle("/webhooks/asaas", asaasbilling.WebhookHandler(
		svc,
		asaasbilling.WithWebhookToken(os.Getenv("ASAAS_WEBHOOK_TOKEN")),
		asaasbilling.WithTenantResolver(func(r *http.Request) (string, error) {
			return r.Header.Get("X-Tenant-ID"), nil
		}),
	))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("Billing Asaas listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
```

## Referencia Completa da API

### `Gateway`

- `New(client *asaas.Client, opts ...Option) (*Gateway, error)`: cria e valida o gateway Asaas.
- `WithDefaultBillingType(string)`: define a forma padrao (`PIX`, `BOLETO`, `CREDIT_CARD`, `UNDEFINED`).
- `WithDefaultDueDays(int)`: define quantos dias apos hoje vence uma cobranca avulsa sem data explicita.
- `WithClock(func() time.Time)`: injeta relogio customizado para testes deterministicos.
- `Name() string`: retorna `"asaas"`.
- `EnsureCustomer(ctx, customer) (string, error)`: localiza ou cria o cliente no Asaas.
- `CreateCheckout(ctx, req) (*billing.CheckoutResult, error)`: gera cobranca avulsa com link/PIX/boleto.
- `CreateSubscription(ctx, req) (*billing.SubscriptionResult, error)`: cria assinatura recorrente.
- `UpdateSubscription(ctx, req) error`: atualiza plano, valor ou ciclo de uma assinatura.
- `CancelSubscription(ctx, id string) error`: cancela a assinatura no Asaas.
- `RefundPayment(ctx, req) error`: executa estorno total ou parcial em centavos.

### `WebhookHandler`

- `WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler`: handler HTTP idempotente.
- `WithWebhookToken(token string)`: valida `asaas-access-token` em tempo constante.
- `WithTenantResolver(TenantResolver)`: resolve o tenant por requisicao (HTTP `403` se ausente/invalido).

### Eventos de Webhook Tratados

- `PAYMENT_CONFIRMED`: pagamento confirmado (cartao ou compensacao).
- `PAYMENT_RECEIVED`: pagamento recebido e liquidado na conta.
- `PAYMENT_OVERDUE`: cobranca vencida sem pagamento.
- `PAYMENT_FAILED`: falha no processamento da cobranca.
- `PAYMENT_CREDIT_CARD_CAPTURE_REFUSED`: captura de cartao recusada.
- `PAYMENT_REFUNDED`: cobranca estornada integralmente.
- `PAYMENT_PARTIALLY_REFUNDED`: cobranca estornada parcialmente.
- `SUBSCRIPTION_DELETED`: assinatura removida.
- `SUBSCRIPTION_INACTIVATED`: assinatura inativada.

## Testes Offline

```bash
cd modules/billing/gateway/asaas
go vet ./...
go test -race -count=1 ./...
```

## Licenca

MIT. Consulte o arquivo `LICENSE` na raiz do repositorio.

---

## Guia de Integração e Boas Práticas

O módulo `modules/billing/gateway/asaas` (`github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Option`, `Gateway`, `TenantResolver`, `WebhookOption`.
- **Opções `With*`:** `WithDefaultBillingType`, `WithDefaultDueDays`, `WithClock`, `WithWebhookToken`, `WithTenantResolver`, `WithMaxBodyBytes`.
- **Construtores e funções:** `New`, `WebhookHandler`.
- **Métodos principais:** `Name`, `EnsureCustomer`, `CreateCheckout`, `CreateSubscription`, `UpdateSubscription`, `CancelSubscription`, `RefundPayment`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd modules/billing/gateway/asaas && GOWORK=off go vet ./...
cd modules/billing/gateway/asaas && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).


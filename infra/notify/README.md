# `infra/notify` — Roteamento Multi-Canal e Persistência In-App de Notificações

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/notify.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify)

O pacote `notify` oferece um roteador de notificações multi-canal desacoplado com persistência in-app pronta para sino de notificações, escrito **exclusivamente com a biblioteca padrão do Go** (zero dependências externas e zero CGO).

Ele padroniza o envio para múltiplos canais (e-mail, WhatsApp/Orkesio, webhooks HTTP ou canais em memória), isola falhas parciais por canal e persiste cada envio em `MemoryStore` ou `SQLStore` (`*sql.DB`) com controle de leitura por tenant e destinatário.

---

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Isolamento de falhas parciais:** uma falha em um canal (ex.: Discord) não impede o envio nos demais canais (ex.: e-mail).
- **Isolamento por tenant e destinatário:** `ListNotifications`, `MarkRead`, `MarkAllRead` e `UnreadCount` filtram sempre por `(tenantID, recipientID)`.
- **Zero CGO:** `SQLStore` opera sobre qualquer `*sql.DB` com `PlaceholderQuestion` (`?`) ou `PlaceholderDollar` (`$1`).
- **Cópias defensivas:** `Recipient.Clone()`, `Notification.Clone()` e `NotificationRecord.Clone()`.

---

## Exemplos de Uso

### 1. Uso Básico com Persistência In-App

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func main() {
	ctx := context.Background()
	email := notify.NewFuncChannel("email", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("[email] para %s: %s - %s\n", r.Email, n.Subject, n.Body)
		return nil
	})

	store := notify.NewMemoryStore()
	router, err := notify.NewRouter(email)
	if err != nil {
		log.Fatal(err)
	}
	router.WithStore(store)

	report, err := router.Dispatch(
		ctx,
		notify.Recipient{ID: "usr_01", TenantID: "acme", Name: "Ana Silva", Email: "ana@acme.com"},
		notify.Notification{ID: "ntf_01", Category: "billing", Subject: "Fatura confirmada", Body: "Recebemos o pagamento.", Severity: notify.SeveritySuccess},
	)
	if err != nil {
		log.Printf("falha parcial: %v", err)
	}
	unread, _ := router.UnreadCount(ctx, "acme", "usr_01")
	fmt.Printf("sucesso=%d falhas=%d nao_lidas=%d\n", report.Succeeded(), report.Failed(), unread)
	_ = router.MarkRead(ctx, "acme", "usr_01", "ntf_01")
}
```

### 2. Persistência SQL com `SQLStore`

```go
store, err := notify.NewSQLStore(db, notify.WithPlaceholderStyle(notify.PlaceholderDollar))
if err != nil {
	return err
}
router.WithStore(store)
items, err := router.ListNotifications(ctx, notify.Filter{
	TenantID: "acme", RecipientID: "usr_01", UnreadOnly: true, Limit: 20,
})
```

---

## Referência Completa da API

- **Severidade:** `SeverityInfo`, `SeveritySuccess`, `SeverityWarning`, `SeverityError` (mais `Level*` para retrocompatibilidade).
- **Modelos:** `Recipient`, `Notification`, `DeliveryResult`, `NotificationRecord`.
- **Canais:** `Channel`, `FuncChannel`, `MemoryChannel`, `WebhookChannel` (`WithHTTPClient`, `WithHeader`, `WithHeaders`).
- **Store & Router:** `Store`, `NewMemoryStore()`, `NewSQLStore(db, opts...)`, `NewRouter(channels...)`, `Register`, `Channels`, `WithStore`, `Dispatch`, `ListNotifications`, `MarkRead`, `MarkAllRead`, `UnreadCount`.
- **Erros sentinela:** `ErrInvalidNotification`, `ErrInvalidChannel`, `ErrDuplicateChannel`, `ErrUnknownChannel`, `ErrNoChannels`, `ErrNotFound`, `ErrStoreNotConfigured`.

---

## Migrations SQL

Este módulo expõe `Migrations() fs.FS` com o schema em `migrations/0001_create_notifications_tables.sql`, compatível com `infra/db.Migrator`.

---

## Testes Offline

```bash
cd infra/notify && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/notify` (`github.com/promovaweb/go-sdk/infra/notify`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `FuncChannel`, `Delivery`, `MemoryChannel`, `WebhookPayload`, `WebhookOption`, `WebhookChannel`, `Severity`, `Level`, `Recipient`, `Notification`, `Channel`, `ChannelResult`, `DispatchReport`, `Router`, `PlaceholderStyle`, `SQLStoreOption`, `SQLStore`, `DeliveryResult`.
- **Opções `With*`:** `WithHTTPClient`, `WithHeader`, `WithHeaders`, `WithTableName`, `WithPlaceholderStyle`.
- **Construtores e funções:** `NewFuncChannel`, `NewMemoryChannel`, `NewWebhookChannel`, `Migrations`, `NewRouter`, `NewSQLStore`, `NewMemoryStore`.
- **Métodos principais:** `Name`, `Send`, `Deliveries`, `Reset`, `SetError`, `Valid`, `Clone`, `Validate`, `Succeeded`, `Failed`, `AllSucceeded`, `WithStore`, `Register`, `Channels`, `Dispatch`, `ListNotifications`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/notify`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Aplique as migrations SQL embutidas via `Migrations()` antes de iniciar os workers.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/notify && GOWORK=off go vet ./...
cd infra/notify && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---


### Notas de Manutenção

- Ao adicionar novas opções `With*` ou métodos exportados, atualize este README no mesmo PR.
- Evite dependências externas desnecessárias para manter o tempo de compilação baixo.
- Prefira interfaces pequenas e doubles em memória para testes rápidos e confiáveis.
- Mantenha mensagens de erro claras, acionáveis e em conformidade com o padrão do SDK.
- Revise periodicamente os limites de timeout, tamanho de payload e concorrência.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

# `notify` — Roteamento Multi-Canal de Notificações

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/notify.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify)

O pacote `notify` oferece um roteador de notificações multi-canal desacoplado, escrito **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele padroniza o envio de mensagens para múltiplos canais (e-mail, WhatsApp/Orkesio, Discord, Slack, webhooks HTTP ou canais em memória para testes) sem acoplar o domínio da aplicação a provedores específicos, isolando falhas parciais por canal e retornando um relatório completo de entrega (`DispatchReport`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func main() {
	email := notify.NewFuncChannel("email", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("[email] para %s: %s - %s\n", r.Email, n.Subject, n.Body)
		return nil
	})

	whatsapp := notify.NewFuncChannel("whatsapp", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		fmt.Printf("[whatsapp] para %s: %s\n", r.Phone, n.Body)
		return nil
	})

	router, err := notify.NewRouter(email, whatsapp)
	if err != nil {
		log.Fatal(err)
	}

	report, err := router.Dispatch(
		context.Background(),
		notify.Recipient{
			ID:       "usr_01",
			TenantID: "acme",
			Name:     "Ana Silva",
			Email:    "ana@acme.com",
			Phone:    "+5511999990000",
		},
		notify.Notification{
			ID:      "ntf_01",
			Subject: "Fatura confirmada",
			Body:    "Recebemos o pagamento da fatura #1042.",
			Level:   notify.LevelSuccess,
		},
	)
	if err != nil {
		log.Printf("falha parcial: %v", err)
	}

	fmt.Printf("sucesso=%d falhas=%d\n", report.Succeeded(), report.Failed())
}
```

---

## Exemplo com `WebhookChannel` e `MemoryChannel` em Testes

```go
package alerts_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func TestAlertDispatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	webhook, err := notify.NewWebhookChannel(
		"ops-webhook",
		srv.URL,
		notify.WithHTTPClient(srv.Client()),
		notify.WithHeader("X-Token", "local-test"),
	)
	if err != nil {
		t.Fatal(err)
	}

	mem := notify.NewMemoryChannel("audit")
	router, err := notify.NewRouter(webhook, mem)
	if err != nil {
		t.Fatal(err)
	}

	report, err := router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "ops", TenantID: "acme"},
		notify.Notification{
			Subject: "Deploy concluído",
			Body:    "Versão v0.8.0 publicada com sucesso.",
			Level:   notify.LevelInfo,
		},
	)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !report.AllSucceeded() || len(mem.Deliveries()) != 1 {
		t.Fatalf("relatório inesperado: %+v", report)
	}
}
```

---

## Referência da API

### Tipos Exportados

- **`Level` (`type Level string`)**
  - `LevelInfo` (`"info"`): notificação informativa (padrão quando omitido).
  - `LevelSuccess` (`"success"`): confirmação de operação concluída.
  - `LevelWarning` (`"warning"`): alerta não crítico.
  - `LevelError` (`"error"`): erro ou incidente crítico.
  - `(l Level) Valid() bool`: valida se o nível pertence aos valores suportados.
- **`Recipient`**
  - Campos: `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Address map[string]string`.
  - `(r Recipient) Clone() Recipient`: retorna cópia defensiva isolando o mapa `Address`.
- **`Notification`**
  - Campos: `ID`, `TenantID`, `Subject`, `Body`, `Level`, `Channels []string`, `Metadata map[string]string`, `CreatedAt time.Time`.
  - `(n Notification) Validate() error`: exige `Subject` ou `Body` preenchido, nível válido (quando informado) e nomes de canais não vazios.
  - `(n Notification) Clone() Notification`: retorna cópia defensiva isolando `Channels` e `Metadata`.
- **`Channel` (interface)**
  - `Name() string`: identificador único do canal.
  - `Send(ctx context.Context, recipient Recipient, n Notification) error`: executa a entrega no transporte.

### Canais Prontos

- **`FuncChannel`**
  - `NewFuncChannel(name string, fn func(ctx context.Context, recipient Recipient, n Notification) error) *FuncChannel`: adaptador funcional para integrar provedores externos sem criar structs adicionais.
- **`MemoryChannel`**
  - `NewMemoryChannel(name string) *MemoryChannel`: canal thread-safe em memória (padrão `"memory"` se `name` vazio).
  - `Deliveries() []Delivery`: retorna cópia defensiva das entregas registradas.
  - `Reset()`: limpa todas as entregas armazenadas.
  - `SetError(err error)`: injeta erro controlado para simular falhas em testes.
- **`WebhookChannel`**
  - `NewWebhookChannel(name, endpoint string, opts ...WebhookOption) (*WebhookChannel, error)`: envia JSON (`WebhookPayload`) via HTTP `POST`.
  - Opções: `WithHTTPClient(*http.Client)`, `WithHeader(key, value string)`, `WithHeaders(map[string]string)`.

### Roteamento (`Router`)

- **`NewRouter(channels ...Channel) (*Router, error)`**: cria o roteador e registra os canais iniciais.
- **`(r *Router) Register(ch Channel) error`**: registra um novo canal; rejeita canal `nil`, nome vazio ou duplicado.
- **`(r *Router) Channels() []string`**: retorna os nomes registrados na ordem de cadastro.
- **`(r *Router) Dispatch(ctx context.Context, recipient Recipient, n Notification) (DispatchReport, error)`**: valida e envia para `n.Channels` (ou todos os canais registrados quando vazio), agrega falhas parciais com `errors.Join` sem abortar os demais canais e devolve `DispatchReport` com `ChannelResult` por canal.
- **Métodos de `DispatchReport`**: `Succeeded() int`, `Failed() int`, `AllSucceeded() bool`.

### Erros Sentinela

- `ErrInvalidNotification`: notificação inválida em `Validate()`.
- `ErrInvalidChannel`: canal `nil`, nome vazio, função `nil` ou endpoint inválido.
- `ErrDuplicateChannel`: tentativa de registrar canal com nome já existente.
- `ErrUnknownChannel`: canal solicitado em `n.Channels` não está registrado no roteador.
- `ErrNoChannels`: `Dispatch` chamado sem canais registrados.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.


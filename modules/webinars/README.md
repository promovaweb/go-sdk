# `webinars`: Webinars, Séries e Eventos Online Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/webinars.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/webinars)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `webinars` oferece gestão multi-tenant fail-closed de webinars, séries
e eventos online ao vivo em Go puro. Inclui controle de capacidade com lista de
espera e promoção automática, redirecionamento HTTP 302 por fase do evento
(`pre`, `live`, `replay`, `expired`), exportação RFC 5545 (`.ics`) e CSV,
lembretes idempotentes via `runtime/events`, confirmação de pagamento,
feedback (1..5), métricas consolidadas e persistência em memória ou `*sql.DB`.

Use este módulo quando sua aplicação precisar de:

- Gestão de transmissões ao vivo, aulas magnas ou séries recorrentes.
- Inscrições com limite de vagas e promoção automática da fila de espera.
- Link único que redireciona conforme o momento do evento (antes, ao vivo, replay).
- Exportação de convites `.ics` para calendários e listas CSV de inscritos.
- Disparos de lembretes idempotentes sem duplicar notificações.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/webinars
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/webinars`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` validam o tenant presente no `context.Context`
via `tenant.Require(ctx)`. Qualquer tentativa de acesso sem tenant falha com
`tenant.ErrMissingTenant`. Slugs e inscrições são isolados por `tenantID`.

### Valores Monetários em Centavos

Quando um webinar ou série é pago, o preço é armazenado exclusivamente em
`int64` centavos (`PriceCents`), eliminando erros de ponto flutuante.

### Redirecionamento por Fase

`ResolveRedirect` e `RedirectHandler` calculam dinamicamente a fase atual do
evento em relação a `StartsAt`, `EndsAt` e janela de replay (`pre`, `live`,
`replay`, `expired`), respondendo com HTTP 302 para a URL correspondente.

### Arquitetura do Pacote

```text
modules/webinars/
  types.go       -> Series, Webinar, Registration, Feedback, Stats, erros
  service.go     -> Service, opções With*, capacidade, fila, lembretes
  redirect.go    -> ResolveRedirect e RedirectHandler (HTTP 302)
  ics.go         -> ExportICS conforme RFC 5545 em stdlib pura
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go  -> Migrations() fs.FS com SQL embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Criar Webinar e Inscrever Participante

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/webinars"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := webinars.NewService(webinars.NewMemoryStore())

	starts := time.Now().UTC().Add(2 * time.Hour)
	w, err := svc.CreateWebinar(ctx, webinars.CreateWebinarInput{
		Slug:            "arquitetura-go",
		Title:           "Arquitetura Go ao Vivo",
		StartsAt:        starts,
		EndsAt:          starts.Add(time.Hour),
		Capacity:        100,
		RegistrationURL: "https://example.com/inscricao",
		LiveURL:         "https://example.com/ao-vivo",
		ReplayURL:       "https://example.com/replay",
	})
	if err != nil {
		log.Fatal(err)
	}

	reg, err := svc.Register(ctx, w.ID, webinars.RegisterInput{
		Email: "maria@example.com",
		Name:  "Maria Silva",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Inscrição %s | Status: %s\n", reg.ID, reg.Status)
}
```

### 2. Fluxo de Capacidade, Lista de Espera e Promoção Automática

```go
func gerenciarFila(ctx context.Context, svc *webinars.Service, webinarID string) error {
	// Quando a capacidade é atingida, o inscrito entra como waitlisted
	reg1, err := svc.Register(ctx, webinarID, webinars.RegisterInput{
		Email: "ana@example.com",
		Name:  "Ana Souza",
	})
	if err != nil {
		return err
	}
	// Cancelar uma vaga confirmada promove automaticamente o próximo da fila
	if err := svc.CancelRegistration(ctx, webinarID, reg1.ID); err != nil {
		return err
	}
	// Check-in durante a transmissão e feedback após o evento
	if _, err := svc.CheckIn(ctx, webinarID, reg1.ID); err != nil {
		return err
	}
	_, err = svc.SubmitFeedback(ctx, webinarID, reg1.ID, 5, "Excelente conteúdo!")
	return err
}
```

### 3. Redirecionamento HTTP 302 e Exportação `.ics` / CSV

```go
// Handler HTTP que redireciona para pré-evento, live, replay ou expirado
http.Handle("/go/", svc.RedirectHandler())

// Exportação de convite para calendário (RFC 5545)
icsData, err := svc.ExportICS(ctx, webinarID)
if err != nil {
	return err
}
_ = icsData

// Exportação CSV dos inscritos confirmados
csvBytes, err := svc.ExportRegistrationsCSV(ctx, webinarID, webinars.RegistrationConfirmed)
_, _ = csvBytes, err
```

### 4. Lembretes Idempotentes com `runtime/events`

```go
bus := events.NewBus()
defer bus.Close()

svc := webinars.NewService(
	webinars.NewMemoryStore(),
	webinars.WithEventBus(bus),
)

// Execução periódica (ex.: a cada minuto) sem duplicar lembretes já enviados
sent, err := svc.ProcessDueReminders(ctx)
fmt.Printf("Lembretes disparados: %d (err=%v)\n", sent, err)
```

---

## Persistência SQL, Migrations e Laravel

Aplique as migrations embarcadas com `infra/db.Migrator` e inicialize o
`SQLStore`:

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(webinars.Migrations()); err != nil {
	return err
}
store, err := webinars.NewSQLStore(
	database,
	webinars.WithPostgresPlaceholders(true),
)
if err != nil {
	return err
}
svc := webinars.NewService(store)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules webinars --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio no barramento. |
| `WithClock(fn func() time.Time)` | Substitui o relógio do sistema em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Métodos Principais de `Service`

| Método | Descrição |
| --- | --- |
| `CreateSeries(ctx, input)` | Cria uma série recorrente de webinars. |
| `CreateWebinar(ctx, input)` | Cria um webinar com slug único por tenant. |
| `GetBySlug(ctx, slug)` | Busca webinar pelo slug dentro do tenant. |
| `UpdateWebinar(ctx, id, input)` | Atualiza dados e horários do webinar. |
| `ListWebinars(ctx, filter)` | Lista webinars filtrados. |
| `Register(ctx, webinarID, input)` | Inscreve participante ou coloca em lista de espera. |
| `RegisterSeries(ctx, seriesID, input)` | Inscreve participante em toda a série. |
| `CancelRegistration(ctx, webinarID, regID)` | Cancela inscrição e promove fila de espera. |
| `ConfirmPayment(ctx, webinarID, regID)` | Confirma pagamento de webinar pago. |
| `CheckIn(ctx, webinarID, regID)` | Registra presença no evento ao vivo. |
| `RecordReplayView(ctx, webinarID, regID)` | Registra visualização do replay. |
| `MarkNoShow(ctx, webinarID, regID)` | Marca ausência de inscrito confirmado. |
| `SubmitFeedback(ctx, webinarID, regID, rating, comment)` | Registra avaliação (1..5). |
| `GetStats(ctx, webinarID)` | Retorna métricas consolidadas do evento. |
| `ResolveRedirect(ctx, slug, regID)` | Calcula URL de destino pela fase do evento. |
| `RedirectHandler()` | Retorna `http.Handler` respondendo HTTP 302. |
| `ExportICS(ctx, webinarID)` | Gera arquivo `.ics` (RFC 5545). |
| `ExportRegistrationsCSV(ctx, webinarID, status)` | Exporta inscritos em CSV via `infra/csv`. |
| `ProcessDueReminders(ctx)` | Dispara `webinar.reminder.due` de forma idempotente. |

### Eventos Publicados (`runtime/events`)

| Tópico | Quando é publicado |
| --- | --- |
| `webinar.reminder.due` | Lembrete vencido processado em `ProcessDueReminders`. |

### Erros Sentinela

Consulte `modules/webinars/types.go` para validação de capacidade, slug
duplicado, inscrição não encontrada e avaliação fora da faixa 1..5.

---

## Testes Offline

```bash
cd modules/webinars && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.

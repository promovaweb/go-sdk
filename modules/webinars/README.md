# `webinars`: Webinars, Séries e Eventos Online Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/webinars.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/webinars)

O pacote `webinars` oferece gestão multi-tenant fail-closed de webinars, séries e eventos online ao vivo em Go puro, com controle de capacidade e lista de espera com promoção automática, redirecionamento HTTP 302 por fase (`pre`, `live`, `replay`, `expired`), exportação RFC 5545 (`.ics`) e CSV, lembretes idempotentes via `runtime/events`, feedback e métricas consolidadas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/webinars
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/webinars`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`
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

## Recursos Principais

- **Isolamento multi-tenant fail-closed:** todas as operações exigem um tenant válido em `context.Context` via `tenant.Require(ctx)`.
- **Séries e webinars:** `CreateSeries`, `CreateWebinar`, `GetBySlug`, `UpdateWebinar`, `ListWebinars` e `RegisterSeries`, com preços em `int64` centavos.
- **Capacidade e lista de espera:** `Register` respeita `Capacity` (alocando excedentes como `waitlisted`) e `CancelRegistration` promove automaticamente o primeiro da fila.
- **Redirecionamento inteligente (`ResolveRedirect` e `RedirectHandler`):** resolve as fases `pre`, `live`, `replay` e `expired` respondendo HTTP 302, com tracking opcional de check-in e replay.
- **Presença, replay e no-show:** `CheckIn`, `RecordReplayView`, `MarkNoShow`, `ConfirmPayment`, `SubmitFeedback` (nota 1..5) e `GetStats`.
- **Exportação CSV e `.ics`:** `ExportRegistrationsCSV` via `infra/csv` com filtro por status e `ExportICS` conforme RFC 5545 em stdlib pura.
- **Lembretes idempotentes:** `ProcessDueReminders` publica `webinar.reminder.due` no `runtime/events.Bus` sem duplicar envios.
- **Persistência e migrações:** `MemoryStore` thread-safe, `SQLStore` sobre `*sql.DB` (zero CGO) e `Migrations() fs.FS`.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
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
		panic(err)
	}

	reg, err := svc.Register(ctx, w.ID, webinars.RegisterInput{
		Email: "maria@example.com",
		Name:  "Maria Silva",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(reg.ID, reg.Status)
}
```

---

## Licença

MIT.

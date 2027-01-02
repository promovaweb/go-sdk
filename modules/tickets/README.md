# `tickets`: Sistema de Tickets de Suporte e Helpdesk Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/tickets.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/tickets)

O pacote `tickets` fornece um sistema completo de tickets de suporte e helpdesk multi-tenant fail-closed, com numeração sequencial por tenant (`TKT-00001`), SLA dinâmico por plano, pausa automática de relógio SLA em `waiting_customer`, thread com respostas públicas e notas internas, anexos, metadados internos ocultos em `PublicView`, integração opcional com `AIResponder`, CSAT, métricas operacionais e persistência em memória ou `*sql.DB` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tickets
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`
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
- **Numeração sequencial por tenant:** cada ticket recebe um número legível (`TKT-00001`, `TKT-00002`, ...) isolado por tenant.
- **SLA dinâmico por plano (`SLAResolverFunc`):** permite conectar políticas de primeira resposta e resolução a planos de assinatura (como `modules/billing`).
- **Pausa de relógio SLA:** ao entrar em `waiting_customer`, o relógio pausa e, ao sair, os prazos (`FirstResponseDueAt` e `ResolutionDueAt`) são estendidos automaticamente pela duração pausada.
- **Monitoramento e escalonamento (`CheckSLAs`, `Escalate`):** detecta `warning` (padrão 80%) e `breached`, publicando `ticket.sla.warning` e `ticket.sla.breached`.
- **Visão pública segura (`PublicView`, `GetPublicView`):** omite `InternalMetadata` (`Urgency`, `Impact`, `Severity`, `RootCause`) e todas as notas internas (`AddInternalNote`).
- **AIResponder opcional (`AIResponderFunc`):** gera resposta pública direta (marcando `FirstRespondedAt`) ou rascunho interno na abertura do ticket.
- **CSAT e Métricas (`SubmitCSAT`, `GetMetrics`):** dispara `ticket.csat.requested` ao resolver, valida notas de 1 a 5 e calcula tempo médio de primeira resposta, resolução, interações, conformidade de SLA e CSAT médio.
- **Persistência flexível e migrações embarcadas:** `MemoryStore` thread-safe, `SQLStore` sobre `*sql.DB` (zero CGO) e `Migrations() fs.FS`.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/tickets"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := tickets.NewService(
		tickets.NewMemoryStore(),
		tickets.WithSLAResolver(func(_ context.Context, _, accountID string, p tickets.Priority) (tickets.SLAPolicy, error) {
			if accountID == "acc-enterprise" {
				return tickets.SLAPolicy{FirstResponseMinutes: 15, ResolutionMinutes: 120}, nil
			}
			return tickets.SLAPolicy{FirstResponseMinutes: 240, ResolutionMinutes: 1440}, nil
		}),
	)

	tk, _ := svc.Create(ctx, tickets.CreateInput{
		Subject:     "Erro ao exportar relatório",
		Priority:    tickets.PriorityHigh,
		RequesterID: "user-42",
		AccountID:   "acc-enterprise",
	})
	fmt.Println(tk.Number, tk.SLAState)
}
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.

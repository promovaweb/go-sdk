# Módulo `modules/shortlinks`

O módulo `github.com/promovaweb/go-sdk/modules/shortlinks` entrega gestão multi-tenant *fail-closed* de links curtos, parâmetros de campanha UTM, redirecionamento inteligente (testes A/B por peso, segmentação por dispositivo e regras customizáveis), expiração, agendamento, limite atômico de cliques, proteção por senha, link tracking individualizado por contato ou anônimo, analytics consolidados e geração nativa de QR Code em SVG vetorial e PNG usando apenas a biblioteca padrão do Go.

## Visão Geral e Casos de Uso

Escolha `modules/shortlinks` quando sua aplicação precisar de:

- **Campanhas de marketing e atribuição UTM**: gere links curtos com domínios customizados por tenant e anexe UTMs automaticamente sem perder parâmetros externos (`PreserveQueryParams`).
- **Rastreamento comercial 1:1 no WhatsApp (Orkesio), E-mail e SMS**: emita URLs exclusivas por contato com `IssueContactLink` (`?tk=<token>`), alimentando a Timeline 360° de `modules/crm` e agentes via `shortlinks.contact.clicked`.
- **Redirects inteligentes e ciclo de vida**: distribua tráfego em testes A/B (`Variants`), direcione usuários iOS/Android/Desktop para lojas diferentes (`DeviceTargets`) e controle validade (`StartsAt`, `ExpiresAt`, `ExpiredURL`, `MaxClicks`), retornando HTTP `410 Gone` quando encerrado sem URL substituta.
- **QR Codes dinâmicos sem dependências externas**: gere SVG vetorial (`RenderQRCodeSVG`) ou PNG (`RenderQRCodePNG`) em stdlib pura (ISO/IEC 18004, níveis `L`, `M`, `Q`, `H`) para materiais impressos, eventos, faturas e embalagens.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/shortlinks
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/shortlinks`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/slug`, `core/tenant` e `runtime/events` (zero libs de terceiros e zero CGO).

## Arquitetura e Segurança

- **Multi-tenant *fail-closed***: todas as operações exigem tenant válido em `context.Context` via `tenant.Require(ctx)`.
- **Validação estrita de destino**: aceita apenas URLs absolutas `http` ou `https` (`ValidateHTTPURL`), bloqueando esquemas inseguros como `javascript:` ou `data:`.
- **Privacidade LGPD por padrão**: endereços IP jamais são salvos em texto puro; `ClickEvent.IPHash` armazena apenas um hash SHA-256 irreversível e o token `?tk=` nunca vaza para a URL final de destino.
- **Senhas em tempo constante**: `HashPassword` usa salt aleatório de 16 bytes e `VerifyPassword` compara hashes com `crypto/subtle.ConstantTimeCompare`.

## Exemplos Completos de Código

### 1. Criar Link Curto, Emitir Link por Contato e Consultar Analytics

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithEventBus(bus),
		shortlinks.WithBaseURL("https://go.acme.com.br"),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "proposta-anual",
		DestinationURL: "https://acme.com.br/planos/anual",
		UTMs: shortlinks.UTMParams{
			Source:   "orkesio",
			Medium:   "whatsapp",
			Campaign: "fechamento-q1",
		},
		PreserveQueryParams: true,
	})
	if err != nil {
		panic(err)
	}

	cl, trackedURL, err := svc.IssueContactLink(ctx, link.ID, shortlinks.ContactLinkInput{
		ContactID:  "cnt_1024",
		Channel:    "whatsapp",
		CampaignID: "cmp_q1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Link rastreável:", trackedURL)

	res, err := svc.Resolve(ctx, "", link.Slug, shortlinks.ResolveRequest{
		TrackingToken: cl.Token,
		IP:            "203.0.113.9",
		UserAgent:     "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) Safari/604.1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Redirecionar para:", res.TargetURL)

	stats, _ := svc.GetLinkStats(ctx, link.ID, nil, nil)
	fmt.Printf("Total=%d Identificados=%d\n", stats.TotalClicks, stats.IdentifiedClicks)
}
```

### 2. Handlers HTTP e QR Code Nativo (SVG e PNG)

```go
svg, err := shortlinks.RenderQRCodeSVG("https://go.acme.com.br/proposta-anual", shortlinks.QROptions{
	Size:    300,
	Margin:  4,
	Level:   shortlinks.QRLevelQ,
	FgColor: "#111827",
	BgColor: "#FFFFFF",
})
_ = svg

pngBytes, err := shortlinks.RenderQRCodePNG("https://go.acme.com.br/proposta-anual", shortlinks.QROptions{
	Size:  512,
	Level: shortlinks.QRLevelH,
})
_, _ = pngBytes, err

// Rotas HTTP prontas (301/302/307/308, 410 Gone em expirados e ?format=svg|png no QRCodeHandler):
mux.Handle("GET /r/{slug}", svc.RedirectHandler())
mux.Handle("GET /qr/{slug}", svc.QRCodeHandler())
```

## Persistência SQL e Migrations

```go
sqlStore, err := shortlinks.NewSQLStore(sqlDB, shortlinks.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := shortlinks.NewService(sqlStore)
```

As migrations embarcadas em `shortlinks.Migrations()` criam as tabelas `shortlinks`, `shortlink_contact_links` e `shortlink_clicks` com `tenant_id NOT NULL` e índices compostos otimizados. Para exportar em projetos Laravel:

```bash
gosdk migrations export --modules shortlinks --format laravel
```

## Referência Rápida da API

- **Tipos principais:** `ShortLink`, `UTMParams`, `DestinationVariant`, `DeviceTargets`, `ContactLink`, `ContactLinkInput`, `ClickEvent`, `LinkStats`, `ResolveRequest`, `ResolveResult`, `RedirectRuleFunc`, `QRLevel`, `QROptions`, `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções de `Service`:** `WithEventBus`, `WithClock`, `WithRedirectRule`, `WithBaseURL`.
- **Opções de `SQLStore` e Handlers:** `WithPostgresPlaceholders`, `WithSlugExtractor`, `WithDomainExtractor`.
- **Métodos de `Service`:** `Create`, `Get`, `GetBySlug`, `Update`, `Delete`, `List`, `FormatURL`, `IssueContactLink`, `Resolve`, `GetLinkStats`, `ListContactClicks`, `RedirectHandler`, `QRCodeHandler`.
- **Funções de QR Code e Utilitários:** `RenderQRCodeSVG`, `RenderQRCodePNG`, `Migrations`, `ParseUserAgent`, `HashIP`, `HashPassword`, `VerifyPassword`, `ValidateHTTPURL`.
- **Eventos no `runtime/events.Bus`:** `shortlinks.clicked` e `shortlinks.contact.clicked`.
- **Erros sentinela:** `ErrNotFound`, `ErrSlugExists`, `ErrInvalidURL`, `ErrInvalidInput`, `ErrExpired`, `ErrNotStarted`, `ErrMaxClicksReached`, `ErrPasswordRequired`, `ErrInvalidPassword`, `ErrInactive`, `ErrNilDB`.

## Links Úteis

- [README do módulo](../../modules/shortlinks/README.md)
- [Código-fonte](../../modules/shortlinks/)

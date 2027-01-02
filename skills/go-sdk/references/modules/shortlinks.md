# Referência: `modules/shortlinks`

Gestor multi-tenant *fail-closed* de links curtos, tags UTM, redirects inteligentes (A/B testing, device targeting e regras dinâmicas), expiração (`410 Gone` ou `ExpiredURL`), limite de cliques, proteção por senha, link tracking por contato ou anônimo, analytics e geração nativa de QR Code (SVG e PNG) em stdlib pura.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/shortlinks
```

- **Pacote:** `shortlinks`
- **Dependências:** `core/identity`, `core/slug`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para links curtos de campanhas, atribuição UTM, QR Codes impressos/digitais e rastreamento individual de abertura de propostas ou mensagens enviadas por WhatsApp (Orkesio), E-mail e SMS.

- **`core/slug`**: gera códigos curtos aleatórios sem caracteres ambíguos quando `Slug` é omitido.
- **`runtime/events`**: publica `shortlinks.clicked` (todo clique) e `shortlinks.contact.clicked` (quando identificado por `?tk=<token>`), alimentando Timeline 360° do `modules/crm` e agentes de IA.
- **Diferença para `core/sharelinks`**: `core/sharelinks` protege acesso autenticado por token opaco a um recurso interno (`ScopeRead`/`ScopeAccept`), enquanto `modules/shortlinks` gerencia URLs curtas de redirecionamento HTTP (`301`/`302`/`307`/`308`), UTMs, testes A/B, QR Codes e analytics de cliques.

## Exemplo rápido

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithBaseURL("https://go.acme.com"),
	)

	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "oferta-vip",
		DestinationURL: "https://acme.com/vip",
		UTMs:           shortlinks.UTMParams{Source: "whatsapp", Medium: "msg", Campaign: "q1"},
		DeviceTargets:  shortlinks.DeviceTargets{IOS: "https://apps.apple.com/app/acme"},
	})
	if err != nil {
		panic(err)
	}

	// Emite URL individual para um contato específico (?tk=<token>)
	_, trackedURL, _ := svc.IssueContactLink(ctx, link.ID, shortlinks.ContactLinkInput{
		ContactID: "cnt_42",
		Channel:   "whatsapp",
	})
	fmt.Println("Enviar:", trackedURL)

	// Gera QR Code SVG vetorial ou PNG em stdlib pura
	svg, _ := shortlinks.RenderQRCodeSVG(svc.FormatURL(link), shortlinks.QROptions{
		Size: 256, Level: shortlinks.QRLevelM,
	})
	_ = svg

	mux := http.NewServeMux()
	mux.Handle("GET /r/{slug}", svc.RedirectHandler())
	mux.Handle("GET /qr/{slug}", svc.QRCodeHandler())
}
```

## Principais tipos, opções e métodos

- **Domínio:** `ShortLink`, `UTMParams`, `DestinationVariant`, `DeviceTargets`, `ContactLink`, `ContactLinkInput`, `ClickEvent`, `LinkStats`, `ResolveRequest`, `ResolveResult`, `RedirectRuleFunc`.
- **QR Code (ISO/IEC 18004 v1..10):** `QRLevel` (`QRLevelL`, `QRLevelM`, `QRLevelQ`, `QRLevelH`), `QROptions`, `RenderQRCodeSVG(content, opts)`, `RenderQRCodePNG(content, opts)`.
- **Opções `Service`:** `WithEventBus(bus)`, `WithClock(fn)`, `WithRedirectRule(fn)`, `WithBaseURL(url)`.
- **Persistência:** `Store`, `NewMemoryStore()`, `NewSQLStore(db, WithPostgresPlaceholders())`, `Migrations() fs.FS`.
- **Métodos de `Service` (fail-closed via `tenant.Require`):**
  - CRUD: `Create`, `Get`, `GetBySlug`, `Update`, `Delete`, `List`, `FormatURL`.
  - Tracking & Redirect: `IssueContactLink`, `Resolve` (precedência: `RedirectRuleFunc` > `DeviceTargets` > `Variants` A/B > `DestinationURL`).
  - Analytics & HTTP: `GetLinkStats(ctx, linkID, from, to)`, `ListContactClicks(ctx, contactID, limit)`, `RedirectHandler(opts...)`, `QRCodeHandler(opts...)`.

## Eventos e Erros Sentinela

- **Eventos:** `shortlinks.clicked` (`TopicClicked`) e `shortlinks.contact.clicked` (`TopicContactClicked`).
- **Erros:** `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrSlugExists`, `ErrInvalidURL`, `ErrInvalidInput`, `ErrExpired`, `ErrNotStarted`, `ErrMaxClicksReached`, `ErrPasswordRequired`, `ErrInvalidPassword`, `ErrInactive`, `ErrNilDB`.

## Persistência SQL & Migrations

```go
migrator := db.NewMigrator(sqlDB, shortlinks.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := shortlinks.NewSQLStore(sqlDB, shortlinks.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := shortlinks.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules shortlinks --format laravel
```

## Links diretos

- README: `modules/shortlinks/README.md`
- Guia completo: `docs/modules/shortlinks.md`

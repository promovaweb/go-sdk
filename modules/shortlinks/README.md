# `modules/shortlinks`: Links Curtos, UTMs, Redirects Inteligentes, Analytics e QR Code em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/shortlinks.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/shortlinks)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `shortlinks` (`github.com/promovaweb/go-sdk/modules/shortlinks`) fornece um gestor completo e multi-tenant *fail-closed* de links curtos, parâmetros de campanha UTM, redirecionamento inteligente (testes A/B com peso, segmentação por dispositivo e regras dinâmicas), controle de ciclo de vida (agendamento `StartsAt`, expiração `ExpiresAt`, `ExpiredURL`, `MaxClicks` e senha), rastreamento de cliques por contato identificado ou visitante anônimo, analytics consolidados e geração nativa de QR Code em SVG vetorial e PNG usando exclusivamente a biblioteca padrão do Go.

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

Requer Go `1.27` ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/shortlinks
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/shortlinks`
- **Pacote Go:** `shortlinks`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk`:
  - `github.com/promovaweb/go-sdk/core/identity`
  - `github.com/promovaweb/go-sdk/core/slug`
  - `github.com/promovaweb/go-sdk/core/tenant`
  - `github.com/promovaweb/go-sdk/runtime/events`
- **Dependências externas:** zero dependências de terceiros e zero CGO.

---

## Visão Geral e Arquitetura

```text
modules/shortlinks/
  doc.go         -> documentação geral do pacote shortlinks
  types.go       -> ShortLink, UTMParams, ContactLink, ClickEvent, LinkStats, erros e helpers
  qrcode.go      -> encoder ISO/IEC 18004 (Byte mode, v1..10, Reed-Solomon GF(256), SVG e PNG)
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (SQLite, MySQL e PostgreSQL via ? ou $1)
  migrations.go  -> Migrations() fs.FS embarcando migrations/*.sql
  service.go     -> Service multi-tenant fail-closed, Resolve, IssueContactLink e Analytics
  http.go        -> RedirectHandler (301/302/307/308/410/401/403) e QRCodeHandler (SVG/PNG)
```

### Principais Capacidades

1. **Isolamento Multi-Tenant *Fail-Closed* (`core/tenant`):**
   - Todas as operações de `Service` validam o tenant via `tenant.Require(ctx)`.
   - Slugs são únicos por `(tenant_id, domain, slug)`, permitindo múltiplos domínios customizados por tenant e slugs idênticos em tenants distintos.
2. **Slugs Automáticos ou Personalizados (`core/slug`):**
   - Quando `CreateInput.Slug` não é informado, o serviço gera automaticamente um código curto criptograficamente seguro e sem caracteres ambíguos via `core/slug`.
3. **Composição Automática de UTMs e Query Params:**
   - Anexa `utm_source`, `utm_medium`, `utm_campaign`, `utm_term` e `utm_content` na URL final.
   - Com `PreserveQueryParams: true`, preserva parâmetros recebidos no clique sem sobrescrever parâmetros fixos da URL de destino e sem jamais vazar tokens internos (`tk`, `password`, `pwd`).
4. **Ciclo de Vida, Limite de Cliques e Senha:**
   - `StartsAt`: impede o redirecionamento antes do horário agendado (`ErrNotStarted`).
   - `ExpiresAt`: redireciona para `ExpiredURL` quando configurada ou retorna `ErrExpired` (HTTP `410 Gone` no `RedirectHandler`).
   - `MaxClicks`: contador atômico thread-safe que bloqueia acessos excedentes com `ErrMaxClicksReached` (ou encaminha para `ExpiredURL`).
   - `Password`: hash SHA-256 com salt aleatório validado em tempo constante (`crypto/subtle.ConstantTimeCompare`).
5. **Redirects Inteligentes com Precedência Determinística:**
   - Ordem de avaliação: `RedirectRuleFunc` customizada > `DeviceTargets` (`IOS`, `Android`, `Desktop`) > `Variants` A/B distribuídas por peso > `DestinationURL`.
6. **Link Tracking por Contato vs Visitante Anônimo (LGPD):**
   - **Anônimo:** nunca persiste o IP bruto; calcula `IPHash` irreversível (SHA-256) e `VisitorID` anônimo determinístico, além de extrair `Device`, `OS` e `Browser` do `User-Agent`.
   - **Identificado por contato (`IssueContactLink`):** emite uma URL exclusiva `?tk=<token>` vinculada a `ContactID`, `Channel` (ex.: `whatsapp`, `email`, `sms`), `CampaignID` e `CustomMetadata`. Ao clicar, grava o `ClickEvent` enriquecido e publica `shortlinks.contact.clicked` no `runtime/events` para alimentar a Timeline 360° do CRM ou assistentes de IA.
7. **QR Code Nativo em Stdlib Pura (`RenderQRCodeSVG` e `RenderQRCodePNG`):**
   - Implementação real da norma ISO/IEC 18004 (Byte mode, seleção automática de versão 1..10, aritmética de corpo finito GF(256), blocos Reed-Solomon intercalados, avaliação das 8 máscaras por penalidade N1..N4, Format Info BCH e Version Info 18-bit).

---

## Exemplos de Uso

### 1. Criar Link Curto com UTMs, Expiração e Resolver Redirecionamento

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
)

func main() {
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithBaseURL("https://go.promovaweb.com"),
	)

	ctx := tenant.MustWithTenant(context.Background(), "promovaweb")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_admin"})

	expires := time.Now().UTC().Add(7 * 24 * time.Hour)
	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "imersao-go",
		DestinationURL: "https://promovaweb.com/imersoes/go",
		StatusCode:     http.StatusFound,
		Title:          "Imersão Go SDK",
		Tags:           []string{"lancamento", "go-sdk"},
		UTMs: shortlinks.UTMParams{
			Source:   "instagram",
			Medium:   "bio",
			Campaign: "imersao-2027",
		},
		PreserveQueryParams: true,
		ExpiresAt:           &expires,
		ExpiredURL:          "https://promovaweb.com/lista-de-espera",
		MaxClicks:           5000,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("URL curta:", svc.FormatURL(link))

	res, err := svc.Resolve(ctx, "", "imersao-go", shortlinks.ResolveRequest{
		IP:          "203.0.113.42",
		UserAgent:   "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) Safari/604.1",
		Referrer:    "https://instagram.com/",
		QueryParams: url.Values{"cupom": []string{"VIP10"}},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Status %d -> %s (device=%s)\n", res.StatusCode, res.TargetURL, res.Click.Device)
}
```

### 2. Link Tracking Individualizado por Contato (WhatsApp / Orkesio e E-mail) + Eventos

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func rastrearPropostaPorContato() {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	sub, _ := bus.Subscribe(ctx, shortlinks.TopicContactClicked)
	defer sub.Close()

	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithEventBus(bus),
		shortlinks.WithBaseURL("https://s.acme.com.br"),
	)

	link, _ := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "proposta-enterprise",
		DestinationURL: "https://acme.com.br/propostas/enterprise-2027",
		UTMs:           shortlinks.UTMParams{Source: "orkesio", Medium: "whatsapp"},
	})

	// Emite URL individual para enviar à Maria pelo WhatsApp (Orkesio)
	cl, trackedURL, err := svc.IssueContactLink(ctx, link.ID, shortlinks.ContactLinkInput{
		ContactID:  "cnt_maria_901",
		Channel:    "whatsapp",
		CampaignID: "followup-comercial",
		CustomMetadata: map[string]string{
			"deal_id": "deal_408",
			"seller":  "usr_lucas",
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Enviar no WhatsApp:", trackedURL)

	// Quando Maria abre o link, o token ?tk= identifica automaticamente o contato
	_, _ = svc.Resolve(ctx, "", link.Slug, shortlinks.ResolveRequest{
		TrackingToken: cl.Token,
		IP:            "198.51.100.25",
		UserAgent:     "Mozilla/5.0 (Linux; Android 14) Chrome/130.0 Mobile Safari/537.36",
	})

	// Consulta o histórico completo de cliques da Maria e métricas do link
	historico, _ := svc.ListContactClicks(ctx, "cnt_maria_901", 20)
	stats, _ := svc.GetLinkStats(ctx, link.ID, nil, nil)
	fmt.Printf("Cliques da Maria: %d | Identificados: %d | Anônimos: %d\n",
		len(historico), stats.IdentifiedClicks, stats.AnonymousClicks)
}
```

### 3. Testes A/B, Device Targeting, Handlers HTTP e Geração de QR Code (SVG e PNG)

```go
package main

import (
	"context"
	"net/http"
	"os"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
)

func configurarRotasEQRCode() error {
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithBaseURL("https://go.acme.com"),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "app",
		DestinationURL: "https://acme.com/download",
		DeviceTargets: shortlinks.DeviceTargets{
			IOS:     "https://apps.apple.com/app/acme",
			Android: "https://play.google.com/store/apps/details?id=com.acme",
		},
		Variants: []shortlinks.DestinationVariant{
			{Key: "hero-a", URL: "https://acme.com/lp-a", Weight: 70},
			{Key: "hero-b", URL: "https://acme.com/lp-b", Weight: 30},
		},
	})
	if err != nil {
		return err
	}

	// Gera QR Code vetorial SVG e imagem PNG em stdlib pura (zero libs externas)
	svgStr, err := shortlinks.RenderQRCodeSVG(svc.FormatURL(link), shortlinks.QROptions{
		Size:    320,
		Margin:  4,
		Level:   shortlinks.QRLevelQ,
		FgColor: "#0F172A",
		BgColor: "#FFFFFF",
	})
	if err != nil {
		return err
	}
	_ = svgStr

	pngBytes, err := shortlinks.RenderQRCodePNG(svc.FormatURL(link), shortlinks.QROptions{
		Size:  512,
		Level: shortlinks.QRLevelH,
	})
	if err != nil {
		return err
	}
	_ = os.WriteFile("/tmp/qr-app.png", pngBytes, 0o600)

	// Monta handlers HTTP prontos com middleware multi-tenant
	tenantMW := tenant.Middleware(tenant.HeaderExtractor("X-Tenant-ID"))
	mux := http.NewServeMux()
	mux.Handle("GET /r/{slug}", tenantMW(svc.RedirectHandler()))
	mux.Handle("GET /qr/{slug}", tenantMW(svc.QRCodeHandler()))
	return nil
}
```

---

## Link Tracking: Identificado por Contato vs Visitante Anônimo

| Aspecto | Visitante Anônimo (link público) | Contato Identificado (`IssueContactLink`) |
| --- | --- | --- |
| **URL distribuída** | `https://go.empresa.com/oferta` | `https://go.empresa.com/oferta?tk=<token>` |
| **Privacidade de IP (LGPD)** | Salva apenas `IPHash` (SHA-256 irreversível). | Salva apenas `IPHash` (SHA-256 irreversível). |
| **Identificador único** | `VisitorID` derivado de `IPHash + UserAgent` (ou cookie `sl_vid`). | `ContactID` real + `VisitorID` (`contact:<id>`). |
| **Vazamento do token** | Não aplicável. | Parâmetro `tk` é removido antes de redirecionar ao destino. |
| **Eventos publicados** | `shortlinks.clicked` | `shortlinks.clicked` **e** `shortlinks.contact.clicked` |
| **Consulta dedicada** | Contabilizado em `LinkStats.AnonymousClicks`. | `ListContactClicks(ctx, contactID, limit)` + `IdentifiedClicks`. |

---

## Persistência Multi-Banco (`SQLStore`) e Migrations SQL

A função `shortlinks.Migrations() fs.FS` expõe `0001_create_shortlinks_tables.sql` via `//go:embed`, compatível com `infra/db.Migrator` e com exportação para projetos Laravel (`gosdk migrations export --modules shortlinks --format laravel`).

Tabelas criadas pela migration:

- `shortlinks`: cadastro principal com `tenant_id NOT NULL`, restrição `UNIQUE (tenant_id, domain, slug)`, contadores `max_clicks` e `click_count`, janelas `starts_at`/`expires_at`, `password_hash`, `utms_json`, `variants_json`, `device_targets_json` e `metadata_json`.
- `shortlink_contact_links`: tokens únicos de rastreamento por contato (`tenant_id NOT NULL`, `short_link_id`, `token`, `contact_id`, `channel`, `campaign_id`, `custom_metadata_json`) e índices por `(tenant_id, short_link_id, token)` e `(tenant_id, contact_id, created_at)`.
- `shortlink_clicks`: trilha analítica de cliques com `tenant_id NOT NULL`, `ip_hash`, `device`, `os`, `browser`, `referrer`, `variant_key`, `utms_json` e índices compostos por `(tenant_id, short_link_id, clicked_at)` e `(tenant_id, contact_id, clicked_at)`.

Inicialização com PostgreSQL (`$1, $2, ...`) ou SQLite/MySQL (`?`):

```go
// PostgreSQL:
pgStore, err := shortlinks.NewSQLStore(sqlDB, shortlinks.WithPostgresPlaceholders())

// SQLite ou MySQL:
sqliteStore, err := shortlinks.NewSQLStore(sqlDB)
```

---

## Comportamento HTTP (`RedirectHandler` e `QRCodeHandler`)

### `RedirectHandler`

| Condição | Status HTTP | Cabeçalhos / Destino |
| --- | --- | --- |
| Link válido e ativo | `301`, `302`, `307` ou `308` | `Location: <TargetURL>` (+ `Cache-Control: no-store` em 302/307) |
| Expirado ou `MaxClicks` atingido **com** `ExpiredURL` | `302 Found` | `Location: <ExpiredURL>` |
| Expirado, inativo ou `MaxClicks` atingido **sem** `ExpiredURL` | `410 Gone` | Corpo com mensagem do erro sentinela |
| Protegido por senha, sem senha na requisição | `401 Unauthorized` | `WWW-Authenticate: Shortlink realm="Protected ShortLink"` |
| Protegido por senha, senha incorreta | `403 Forbidden` | Corpo com `ErrInvalidPassword` |
| Slug inexistente ou antes de `StartsAt` | `404 Not Found` | Corpo com `ErrNotFound` ou `ErrNotStarted` |
| Sem tenant válido no `context.Context` | `400 Bad Request` | `tenant.ErrMissingTenant` |

### `QRCodeHandler`

Aceita query params `?format=svg|png` (padrão `svg`), `?size=256`, `?margin=4`, `?level=L|M|Q|H`, `?fg=#000000`, `?bg=#FFFFFF` e `?tk=<token>`, respondendo com `image/svg+xml; charset=utf-8` ou `image/png`.

---

## Erros Sentinela

| Erro | Quando ocorre |
| --- | --- |
| `ErrNotFound` | Link ou token não encontrado no tenant atual. |
| `ErrSlugExists` | Par `(tenant_id, domain, slug)` já está em uso. |
| `ErrInvalidURL` | URL vazia, sem host ou com esquema diferente de `http`/`https`. |
| `ErrInvalidInput` | Parâmetros obrigatórios ausentes, `StatusCode` inválido, pesos A/B `<= 0` ou janela `StartsAt >= ExpiresAt`. |
| `ErrExpired` | Data atual atingiu ou ultrapassou `ExpiresAt` e não há `ExpiredURL`. |
| `ErrNotStarted` | Data atual é anterior a `StartsAt`. |
| `ErrMaxClicksReached` | `MaxClicks > 0` e `ClickCount >= MaxClicks` sem `ExpiredURL`. |
| `ErrPasswordRequired` | Link exige senha, mas nenhuma senha foi enviada. |
| `ErrInvalidPassword` | Senha informada não confere com `PasswordHash`. |
| `ErrInactive` | Link está marcado com `Active: false`. |
| `ErrNilDB` | `NewSQLStore` foi chamado com `*sql.DB` nulo. |

---

## Testes Offline

O módulo é testado 100% offline (sem rede externa e sem CGO) com detector de condições de corrida (`-race`):

```bash
cd modules/shortlinks && go vet ./... && go test -race -v ./...
```

A suíte valida geração automática de slugs, unicidade por domínio e tenant, composição de UTMs + `PreserveQueryParams` sem vazamento de `tk`, janelas `StartsAt`/`ExpiresAt` (`410 Gone` e fallback `ExpiredURL`), `MaxClicks` sob alta concorrência, proteção por senha, device targeting, distribuição A/B, `RedirectRuleFunc`, `IssueContactLink`, `ListContactClicks`, `GetLinkStats`, emissão de eventos no `runtime/events`, decodificação real de `RenderQRCodePNG` via `image/png.Decode`, `RenderQRCodeSVG`, `RedirectHandler`, `QRCodeHandler`, `Migrations() fs.FS` e `SQLStore` nos modos `?` e `$1`.

---

## Licença

Distribuído sob a licença [MIT](../../LICENSE).

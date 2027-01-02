package shortlinks_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/shortlinks"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			TenantID: tenantID,
		})
	}
	return ctx
}

func TestCreateAutoSlugAndCRUD(t *testing.T) {
	t.Parallel()

	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithBaseURL("https://go.acme.com"),
	)
	ctx := testCtx("acme", "usr_42")

	// URL inválida deve falhar
	if _, err := svc.Create(ctx, shortlinks.CreateInput{
		DestinationURL: "javascript:alert(1)",
	}); !errors.Is(err, shortlinks.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}

	// Slug automático via core/slug
	autoLink, err := svc.Create(ctx, shortlinks.CreateInput{
		DestinationURL: "https://acme.com/oferta",
		Title:          "Oferta Principal",
		Tags:           []string{"lancamento", "q1"},
	})
	if err != nil {
		t.Fatalf("Create auto slug failed: %v", err)
	}
	if len(autoLink.Slug) < 6 {
		t.Fatalf("expected random slug >= 6 chars, got %q", autoLink.Slug)
	}
	if autoLink.CreatedBy != "usr_42" || autoLink.StatusCode != http.StatusFound || !autoLink.Active {
		t.Fatalf("unexpected defaults: %+v", autoLink)
	}
	if gotURL := svc.FormatURL(autoLink); gotURL != "https://go.acme.com/"+autoLink.Slug {
		t.Fatalf("unexpected FormatURL: %s", gotURL)
	}

	// Slug customizado e colisão no mesmo (tenant, domain)
	customLink, err := svc.Create(ctx, shortlinks.CreateInput{
		Domain:         "link.acme.com",
		Slug:           "black-friday",
		DestinationURL: "https://acme.com/bf",
		StatusCode:     http.StatusMovedPermanently,
	})
	if err != nil {
		t.Fatalf("Create custom slug failed: %v", err)
	}
	if _, err := svc.Create(ctx, shortlinks.CreateInput{
		Domain:         "link.acme.com",
		Slug:           "black-friday",
		DestinationURL: "https://acme.com/bf2",
	}); !errors.Is(err, shortlinks.ErrSlugExists) {
		t.Fatalf("expected ErrSlugExists, got %v", err)
	}

	// Mesmo slug em outro domínio do mesmo tenant é permitido
	if _, err := svc.Create(ctx, shortlinks.CreateInput{
		Domain:         "outro.acme.com",
		Slug:           "black-friday",
		DestinationURL: "https://acme.com/bf-outro",
	}); err != nil {
		t.Fatalf("expected same slug on distinct domain to succeed: %v", err)
	}

	// Get e GetBySlug
	fetched, err := svc.Get(ctx, customLink.ID)
	if err != nil || fetched.Slug != "black-friday" {
		t.Fatalf("Get failed: %+v err=%v", fetched, err)
	}
	bySlug, err := svc.GetBySlug(ctx, "link.acme.com", "black-friday")
	if err != nil || bySlug.ID != customLink.ID {
		t.Fatalf("GetBySlug failed: %+v err=%v", bySlug, err)
	}

	// Update
	newTitle := "Black Friday Oficial"
	newStatus := http.StatusPermanentRedirect
	updated, err := svc.Update(ctx, customLink.ID, shortlinks.UpdateInput{
		Title:      &newTitle,
		StatusCode: &newStatus,
	})
	if err != nil || updated.Title != newTitle || updated.StatusCode != http.StatusPermanentRedirect {
		t.Fatalf("Update failed: %+v err=%v", updated, err)
	}

	// List com filtro por tag e busca
	tagged, err := svc.List(ctx, shortlinks.ListFilter{Tag: "Q1"})
	if err != nil || len(tagged) != 1 || tagged[0].ID != autoLink.ID {
		t.Fatalf("List by tag failed: %+v err=%v", tagged, err)
	}

	// Delete
	if err := svc.Delete(ctx, autoLink.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := svc.Get(ctx, autoLink.ID); !errors.Is(err, shortlinks.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestUTMsAndPreserveQueryParams(t *testing.T) {
	t.Parallel()

	svc := shortlinks.NewService(shortlinks.NewMemoryStore())
	ctx := testCtx("acme", "usr_1")

	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "campanha-utm",
		DestinationURL: "https://acme.com/landing?existing=1",
		UTMs: shortlinks.UTMParams{
			Source:   "whatsapp",
			Medium:   "cpc",
			Campaign: "verao-2027",
			Term:     "go-sdk",
			Content:  "botao-topo",
		},
		PreserveQueryParams: true,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	incoming := url.Values{
		"ref":      []string{"afiliado_99"},
		"existing": []string{"override-attempt"}, // não deve sobrescrever query fixa do destino
		"tk":       []string{"secret_track"},     // não deve vazar para o destino
	}
	res, err := svc.Resolve(ctx, "", link.Slug, shortlinks.ResolveRequest{
		IP:          "203.0.113.5",
		UserAgent:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/130.0.0.0 Safari/537.36",
		QueryParams: incoming,
	})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	parsed, err := url.Parse(res.TargetURL)
	if err != nil {
		t.Fatalf("invalid TargetURL %q: %v", res.TargetURL, err)
	}
	q := parsed.Query()
	if q.Get("utm_source") != "whatsapp" || q.Get("utm_medium") != "cpc" ||
		q.Get("utm_campaign") != "verao-2027" || q.Get("utm_term") != "go-sdk" ||
		q.Get("utm_content") != "botao-topo" {
		t.Fatalf("UTMs not composed properly: %s", res.TargetURL)
	}
	if q.Get("ref") != "afiliado_99" {
		t.Fatalf("expected incoming query param ref=afiliado_99 to be preserved: %s", res.TargetURL)
	}
	if q.Get("existing") != "1" {
		t.Fatalf("expected destination query param existing=1 not to be overwritten: %s", res.TargetURL)
	}
	if q.Get("tk") != "" {
		t.Fatalf("tracking token tk must never leak to TargetURL: %s", res.TargetURL)
	}
	if res.Click.IPHash == "" || res.Click.IPHash == "203.0.113.5" {
		t.Fatalf("expected irreversibly hashed IP, got %q", res.Click.IPHash)
	}
	if res.Click.Device != "desktop" || res.Click.OS != "macOS" || res.Click.Browser != "Chrome" {
		t.Fatalf("unexpected UA parsing: device=%s os=%s browser=%s", res.Click.Device, res.Click.OS, res.Click.Browser)
	}
}

func TestLifecycleStartsAtExpiresAtMaxClicksAndPassword(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 15, 14, 0, 0, 0, time.UTC)
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithClock(func() time.Time { return now }),
	)
	ctx := testCtx("acme", "usr_1")

	starts := now.Add(30 * time.Minute)
	expires := now.Add(2 * time.Hour)

	// 1. Link sem ExpiredURL -> ErrNotStarted antes, sucesso durante, ErrExpired depois
	l1, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "janela-1",
		DestinationURL: "https://acme.com/live",
		StartsAt:       &starts,
		ExpiresAt:      &expires,
		MaxClicks:      2,
		Password:       "vip-2027",
	})
	if err != nil {
		t.Fatalf("Create l1 failed: %v", err)
	}

	if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{Password: "vip-2027"}); !errors.Is(err, shortlinks.ErrNotStarted) {
		t.Fatalf("expected ErrNotStarted, got %v", err)
	}

	// Avança para dentro da janela
	now = starts.Add(10 * time.Minute)

	// Senha ausente e senha errada
	if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{}); !errors.Is(err, shortlinks.ErrPasswordRequired) {
		t.Fatalf("expected ErrPasswordRequired, got %v", err)
	}
	if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{Password: "errada"}); !errors.Is(err, shortlinks.ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}

	// 2 cliques válidos esgotam MaxClicks=2
	for i := 0; i < 2; i++ {
		if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{Password: "vip-2027"}); err != nil {
			t.Fatalf("valid click %d failed: %v", i+1, err)
		}
	}
	if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{Password: "vip-2027"}); !errors.Is(err, shortlinks.ErrMaxClicksReached) {
		t.Fatalf("expected ErrMaxClicksReached, got %v", err)
	}

	// Avança além de ExpiresAt -> ErrExpired
	now = expires.Add(time.Minute)
	if _, err := svc.Resolve(ctx, "", l1.Slug, shortlinks.ResolveRequest{Password: "vip-2027"}); !errors.Is(err, shortlinks.ErrExpired) {
		t.Fatalf("expected ErrExpired, got %v", err)
	}

	// 2. Link com ExpiredURL -> redireciona para ExpiredURL quando expirado
	pastExp := now.Add(-time.Minute)
	l2, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "com-fallback",
		DestinationURL: "https://acme.com/promo",
		ExpiresAt:      &pastExp,
		ExpiredURL:     "https://acme.com/encerrado",
	})
	if err != nil {
		t.Fatalf("Create l2 failed: %v", err)
	}
	resExp, err := svc.Resolve(ctx, "", l2.Slug, shortlinks.ResolveRequest{})
	if err != nil {
		t.Fatalf("expected fallback redirect to ExpiredURL, got err=%v", err)
	}
	if !resExp.Expired || resExp.TargetURL != "https://acme.com/encerrado" {
		t.Fatalf("unexpected expired fallback result: %+v", resExp)
	}

	// 3. Link inativo -> ErrInactive
	inactive := false
	l3, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "pausado",
		DestinationURL: "https://acme.com/pausado",
		Active:         &inactive,
	})
	if err != nil {
		t.Fatalf("Create l3 failed: %v", err)
	}
	if _, err := svc.Resolve(ctx, "", l3.Slug, shortlinks.ResolveRequest{}); !errors.Is(err, shortlinks.ErrInactive) {
		t.Fatalf("expected ErrInactive, got %v", err)
	}
}

func TestSmartRedirectsABVariantsDeviceTargetsAndCustomRule(t *testing.T) {
	t.Parallel()

	ctx := testCtx("acme", "usr_1")

	// 1. DeviceTargets
	svc := shortlinks.NewService(shortlinks.NewMemoryStore())
	appLink, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "baixar-app",
		DestinationURL: "https://acme.com/app",
		DeviceTargets: shortlinks.DeviceTargets{
			IOS:     "https://apps.apple.com/app/acme",
			Android: "https://play.google.com/store/apps/details?id=com.acme",
			Desktop: "https://acme.com/web-app",
		},
	})
	if err != nil {
		t.Fatalf("Create appLink failed: %v", err)
	}

	iosRes, err := svc.Resolve(ctx, "", appLink.Slug, shortlinks.ResolveRequest{
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) Mobile/15E148 Safari/604.1",
	})
	if err != nil || iosRes.TargetURL != "https://apps.apple.com/app/acme" {
		t.Fatalf("iOS device target failed: %+v err=%v", iosRes, err)
	}

	andRes, err := svc.Resolve(ctx, "", appLink.Slug, shortlinks.ResolveRequest{
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8) Chrome/130.0.0.0 Mobile Safari/537.36",
	})
	if err != nil || andRes.TargetURL != "https://play.google.com/store/apps/details?id=com.acme" {
		t.Fatalf("Android device target failed: %+v err=%v", andRes, err)
	}

	deskRes, err := svc.Resolve(ctx, "", appLink.Slug, shortlinks.ResolveRequest{
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Edge/130.0",
	})
	if err != nil || deskRes.TargetURL != "https://acme.com/web-app" {
		t.Fatalf("Desktop device target failed: %+v err=%v", deskRes, err)
	}

	// 2. A/B Testing Variants
	abLink, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "teste-ab",
		DestinationURL: "https://acme.com/default",
		Variants: []shortlinks.DestinationVariant{
			{Key: "A", URL: "https://acme.com/lp-a", Weight: 50},
			{Key: "B", URL: "https://acme.com/lp-b", Weight: 50},
		},
	})
	if err != nil {
		t.Fatalf("Create abLink failed: %v", err)
	}

	seen := map[string]int{}
	for i := 0; i < 60; i++ {
		res, err := svc.Resolve(ctx, "", abLink.Slug, shortlinks.ResolveRequest{
			UserAgent: "Mozilla/5.0 (X11; Linux x86_64)",
		})
		if err != nil {
			t.Fatalf("Resolve AB failed: %v", err)
		}
		seen[res.Click.VariantKey]++
	}
	if seen["A"] == 0 || seen["B"] == 0 {
		t.Fatalf("expected both A and B variants to receive traffic across 60 clicks: %+v", seen)
	}

	// 3. RedirectRuleFunc com precedência máxima
	svcRule := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithRedirectRule(func(_ context.Context, _ shortlinks.ShortLink, req shortlinks.ResolveRequest) (string, int, bool) {
			if req.Headers["X-Country"] == "PT" {
				return "https://acme.pt/oferta", http.StatusTemporaryRedirect, true
			}
			return "", 0, false
		}),
	)
	ptLink, err := svcRule.Create(ctx, shortlinks.CreateInput{
		Slug:           "global",
		DestinationURL: "https://acme.com.br/oferta",
		DeviceTargets:  shortlinks.DeviceTargets{Desktop: "https://acme.com.br/desktop"},
	})
	if err != nil {
		t.Fatalf("Create ptLink failed: %v", err)
	}
	ruleRes, err := svcRule.Resolve(ctx, "", ptLink.Slug, shortlinks.ResolveRequest{
		Headers: map[string]string{"X-Country": "PT"},
	})
	if err != nil || ruleRes.TargetURL != "https://acme.pt/oferta" || ruleRes.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("custom RedirectRuleFunc failed: %+v err=%v", ruleRes, err)
	}
}

func TestContactTrackingStatsAndRuntimeEvents(t *testing.T) {
	t.Parallel()

	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme", "usr_1")
	subAll, err := bus.Subscribe(ctx, shortlinks.TopicClicked)
	if err != nil {
		t.Fatalf("Subscribe TopicClicked: %v", err)
	}
	defer subAll.Close()

	subContact, err := bus.Subscribe(ctx, shortlinks.TopicContactClicked)
	if err != nil {
		t.Fatalf("Subscribe TopicContactClicked: %v", err)
	}
	defer subContact.Close()

	now := time.Date(2027, 2, 10, 10, 0, 0, 0, time.UTC)
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithEventBus(bus),
		shortlinks.WithBaseURL("https://s.acme.com"),
		shortlinks.WithClock(func() time.Time { return now }),
	)

	link, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "proposta-q1",
		DestinationURL: "https://acme.com/propostas/q1",
		UTMs:           shortlinks.UTMParams{Source: "orkesio", Medium: "whatsapp"},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	cl, trackedURL, err := svc.IssueContactLink(ctx, link.ID, shortlinks.ContactLinkInput{
		ContactID:      "cnt_maria",
		Channel:        "whatsapp",
		CampaignID:     "cmp_fechamento",
		CustomMetadata: map[string]string{"deal_id": "deal_77"},
	})
	if err != nil {
		t.Fatalf("IssueContactLink failed: %v", err)
	}
	if !strings.HasPrefix(trackedURL, "https://s.acme.com/proposta-q1?tk=") {
		t.Fatalf("unexpected trackedURL: %s", trackedURL)
	}

	// Clique 1: Contato identificado via token ?tk=
	_, err = svc.Resolve(ctx, "", link.Slug, shortlinks.ResolveRequest{
		TrackingToken: cl.Token,
		IP:            "198.51.100.10",
		UserAgent:     "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Safari/604.1",
		Referrer:      "https://web.whatsapp.com/send",
	})
	if err != nil {
		t.Fatalf("Resolve identified click failed: %v", err)
	}

	// Clique 2: Visitante anônimo no dia seguinte
	now = now.Add(24 * time.Hour)
	_, err = svc.Resolve(ctx, "", link.Slug, shortlinks.ResolveRequest{
		IP:        "198.51.100.99",
		UserAgent: "Mozilla/5.0 (X11; Linux x86_64) Firefox/131.0",
		Referrer:  "https://linkedin.com/feed",
		Channel:   "social",
	})
	if err != nil {
		t.Fatalf("Resolve anonymous click failed: %v", err)
	}

	// Verifica eventos publicados no runtime/events
	var clickedCount, contactClickedCount int
	for i := 0; i < 2; i++ {
		select {
		case ev := <-subAll.Events():
			if ev.Topic == shortlinks.TopicClicked {
				clickedCount++
			}
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for shortlinks.clicked")
		}
	}
	select {
	case ev := <-subContact.Events():
		if ev.Topic == shortlinks.TopicContactClicked {
			contactClickedCount++
		}
		var payload shortlinks.ClickEvent
		if err := json.Unmarshal(ev.Payload, &payload); err != nil || payload.ContactID != "cnt_maria" {
			t.Fatalf("unexpected contact click event payload: %+v err=%v", payload, err)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for shortlinks.contact.clicked")
	}
	if clickedCount != 2 || contactClickedCount != 1 {
		t.Fatalf("unexpected event counts: clicked=%d contactClicked=%d", clickedCount, contactClickedCount)
	}

	// Verifica ListContactClicks
	contactClicks, err := svc.ListContactClicks(ctx, "cnt_maria", 10)
	if err != nil || len(contactClicks) != 1 {
		t.Fatalf("ListContactClicks failed: len=%d err=%v", len(contactClicks), err)
	}
	if contactClicks[0].CampaignID != "cmp_fechamento" || contactClicks[0].CustomMetadata["deal_id"] != "deal_77" {
		t.Fatalf("unexpected contact click metadata: %+v", contactClicks[0])
	}

	// Verifica GetLinkStats consolidado
	stats, err := svc.GetLinkStats(ctx, link.ID, nil, nil)
	if err != nil {
		t.Fatalf("GetLinkStats failed: %v", err)
	}
	if stats.TotalClicks != 2 || stats.UniqueVisitors != 2 || stats.IdentifiedClicks != 1 || stats.AnonymousClicks != 1 {
		t.Fatalf("unexpected top-level stats: %+v", stats)
	}
	if stats.ByDay["2027-02-10"] != 1 || stats.ByDay["2027-02-11"] != 1 {
		t.Fatalf("unexpected ByDay: %+v", stats.ByDay)
	}
	if stats.ByDevice["ios"] != 1 || stats.ByDevice["desktop"] != 1 {
		t.Fatalf("unexpected ByDevice: %+v", stats.ByDevice)
	}
	if stats.ByReferrer["web.whatsapp.com"] != 1 || stats.ByReferrer["linkedin.com"] != 1 {
		t.Fatalf("unexpected ByReferrer: %+v", stats.ByReferrer)
	}
	if stats.ByChannel["whatsapp"] != 1 || stats.ByChannel["social"] != 1 {
		t.Fatalf("unexpected ByChannel: %+v", stats.ByChannel)
	}
}

func TestQRCodeStdlibSVGAndPNG(t *testing.T) {
	t.Parallel()

	levels := []shortlinks.QRLevel{
		shortlinks.QRLevelL,
		shortlinks.QRLevelM,
		shortlinks.QRLevelQ,
		shortlinks.QRLevelH,
	}

	for _, lvl := range levels {
		svg, err := shortlinks.RenderQRCodeSVG("https://go.promovaweb.com/lancamento-2027?tk=abc123XYZ", shortlinks.QROptions{
			Size:    320,
			Margin:  4,
			Level:   lvl,
			FgColor: "#112233",
			BgColor: "#FAFAFA",
		})
		if err != nil {
			t.Fatalf("RenderQRCodeSVG level=%v failed: %v", lvl, err)
		}
		if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(svg, "</svg>") ||
			!strings.Contains(svg, `fill="#112233"`) || !strings.Contains(svg, `fill="#FAFAFA"`) {
			t.Fatalf("unexpected SVG output for level=%v", lvl)
		}

		pngBytes, err := shortlinks.RenderQRCodePNG("https://go.promovaweb.com/lancamento-2027?tk=abc123XYZ", shortlinks.QROptions{
			Size:    300,
			Margin:  4,
			Level:   lvl,
			FgColor: "#000000",
			BgColor: "#FFFFFF",
		})
		if err != nil {
			t.Fatalf("RenderQRCodePNG level=%v failed: %v", lvl, err)
		}
		// Verifica assinatura binária oficial do PNG (\x89PNG\r\n\x1a\n)
		pngHeader := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
		if len(pngBytes) < 8 || !bytes.Equal(pngBytes[:8], pngHeader) {
			t.Fatalf("invalid PNG signature for level=%v", lvl)
		}
		img, err := png.Decode(bytes.NewReader(pngBytes))
		if err != nil {
			t.Fatalf("png.Decode failed for level=%v: %v", lvl, err)
		}
		if img.Bounds().Dx() != 300 || img.Bounds().Dy() != 300 {
			t.Fatalf("expected 300x300 PNG, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
		}
	}

	// Testa payload maior que exige versão >= 7 (Version Info 18-bit)
	longURL := "https://promovaweb.com/campanha/super-longa/" + strings.Repeat("segmento-", 14)
	pngLong, err := shortlinks.RenderQRCodePNG(longURL, shortlinks.QROptions{Level: shortlinks.QRLevelM, Size: 400})
	if err != nil {
		t.Fatalf("RenderQRCodePNG version>=7 failed: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(pngLong)); err != nil {
		t.Fatalf("png.Decode version>=7 failed: %v", err)
	}

	// Erros esperados
	if _, err := shortlinks.RenderQRCodeSVG("", shortlinks.QROptions{}); !errors.Is(err, shortlinks.ErrQRContentEmpty) {
		t.Fatalf("expected ErrQRContentEmpty, got %v", err)
	}
	if _, err := shortlinks.RenderQRCodeSVG("https://a.co", shortlinks.QROptions{FgColor: "zzzzzz"}); !errors.Is(err, shortlinks.ErrQRInvalidColor) {
		t.Fatalf("expected ErrQRInvalidColor, got %v", err)
	}
	if _, err := shortlinks.RenderQRCodePNG(strings.Repeat("x", 500), shortlinks.QROptions{Level: shortlinks.QRLevelH}); !errors.Is(err, shortlinks.ErrQRContentTooLong) {
		t.Fatalf("expected ErrQRContentTooLong, got %v", err)
	}
}

func TestHTTPRedirectHandlerAndQRCodeHandler(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	svc := shortlinks.NewService(
		shortlinks.NewMemoryStore(),
		shortlinks.WithBaseURL("https://s.acme.com"),
		shortlinks.WithClock(func() time.Time { return now }),
	)
	ctx := testCtx("acme", "usr_1")

	_, err := svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "doc-go",
		DestinationURL: "https://acme.com/docs",
		StatusCode:     http.StatusMovedPermanently,
	})
	if err != nil {
		t.Fatalf("Create doc-go: %v", err)
	}

	past := now.Add(-time.Hour)
	_, err = svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "expirado-410",
		DestinationURL: "https://acme.com/antigo",
		ExpiresAt:      &past,
	})
	if err != nil {
		t.Fatalf("Create expirado-410: %v", err)
	}

	_, err = svc.Create(ctx, shortlinks.CreateInput{
		Slug:           "protegido",
		DestinationURL: "https://acme.com/secreto",
		Password:       "senha-forte",
	})
	if err != nil {
		t.Fatalf("Create protegido: %v", err)
	}

	redirHandler := svc.RedirectHandler()

	// 1. Redirect 301
	req1 := httptest.NewRequest(http.MethodGet, "/r/doc-go", nil).WithContext(ctx)
	rec1 := httptest.NewRecorder()
	redirHandler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusMovedPermanently || rec1.Header().Get("Location") != "https://acme.com/docs" {
		t.Fatalf("expected 301 to https://acme.com/docs, got code=%d loc=%q", rec1.Code, rec1.Header().Get("Location"))
	}

	// 2. Expirado sem ExpiredURL -> 410 Gone
	req2 := httptest.NewRequest(http.MethodGet, "/r/expirado-410", nil).WithContext(ctx)
	rec2 := httptest.NewRecorder()
	redirHandler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone, got %d", rec2.Code)
	}

	// 3. Protegido por senha -> 401 sem senha, 403 com senha inválida, 302 com senha correta
	req3 := httptest.NewRequest(http.MethodGet, "/r/protegido", nil).WithContext(ctx)
	rec3 := httptest.NewRecorder()
	redirHandler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rec3.Code)
	}

	req4 := httptest.NewRequest(http.MethodGet, "/r/protegido", nil).WithContext(ctx)
	req4.Header.Set("X-Shortlink-Password", "errada")
	rec4 := httptest.NewRecorder()
	redirHandler.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d", rec4.Code)
	}

	req5 := httptest.NewRequest(http.MethodGet, "/r/protegido", nil).WithContext(ctx)
	req5.Header.Set("X-Shortlink-Password", "senha-forte")
	rec5 := httptest.NewRecorder()
	redirHandler.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusFound || rec5.Header().Get("Location") != "https://acme.com/secreto" {
		t.Fatalf("expected 302 with valid password, got %d loc=%q", rec5.Code, rec5.Header().Get("Location"))
	}

	// 4. QRCodeHandler (?format=svg e ?format=png)
	qrHandler := svc.QRCodeHandler()

	reqSVG := httptest.NewRequest(http.MethodGet, "/qr/doc-go?format=svg&size=240&level=Q", nil).WithContext(ctx)
	recSVG := httptest.NewRecorder()
	qrHandler.ServeHTTP(recSVG, reqSVG)
	if recSVG.Code != http.StatusOK || !strings.Contains(recSVG.Header().Get("Content-Type"), "image/svg+xml") ||
		!strings.HasPrefix(recSVG.Body.String(), "<svg ") {
		t.Fatalf("QRCodeHandler SVG failed: code=%d ct=%s", recSVG.Code, recSVG.Header().Get("Content-Type"))
	}

	reqPNG := httptest.NewRequest(http.MethodGet, "/qr/doc-go?format=png&size=240", nil).WithContext(ctx)
	recPNG := httptest.NewRecorder()
	qrHandler.ServeHTTP(recPNG, reqPNG)
	if recPNG.Code != http.StatusOK || recPNG.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("QRCodeHandler PNG failed: code=%d ct=%s", recPNG.Code, recPNG.Header().Get("Content-Type"))
	}
	if _, err := png.Decode(bytes.NewReader(recPNG.Body.Bytes())); err != nil {
		t.Fatalf("QRCodeHandler returned invalid PNG: %v", err)
	}
}

func TestMultiTenantFailClosedAndConcurrencyRace(t *testing.T) {
	t.Parallel()

	svc := shortlinks.NewService(shortlinks.NewMemoryStore())

	// Sem tenant no contexto: todas as operações falham fechadas
	bg := context.Background()
	if _, err := svc.Create(bg, shortlinks.CreateInput{DestinationURL: "https://a.com"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Create, got %v", err)
	}
	if _, err := svc.List(bg, shortlinks.ListFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on List, got %v", err)
	}
	if _, err := svc.Resolve(bg, "", "x", shortlinks.ResolveRequest{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Resolve, got %v", err)
	}

	ctxA := testCtx("tenant_a", "usr_a")
	ctxB := testCtx("tenant_b", "usr_b")

	linkA, err := svc.Create(ctxA, shortlinks.CreateInput{
		Slug:           "concorrente",
		DestinationURL: "https://a.example.com/promo",
		MaxClicks:      15,
	})
	if err != nil {
		t.Fatalf("Create tenant_a: %v", err)
	}

	// Tenant B não enxerga nem altera link do Tenant A, e pode usar o mesmo slug
	if _, err := svc.Get(ctxB, linkA.ID); !errors.Is(err, shortlinks.ErrNotFound) {
		t.Fatalf("expected ErrNotFound across tenants, got %v", err)
	}
	if _, err := svc.Create(ctxB, shortlinks.CreateInput{
		Slug:           "concorrente",
		DestinationURL: "https://b.example.com/promo",
	}); err != nil {
		t.Fatalf("tenant_b should be allowed same slug: %v", err)
	}

	// Dispara 40 goroutines concorrentes contra MaxClicks=15
	const workers = 40
	var wg sync.WaitGroup
	var mu sync.Mutex
	var okCount, maxReachedCount int

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := svc.Resolve(ctxA, "", "concorrente", shortlinks.ResolveRequest{
				IP:        "10.0.0.1",
				UserAgent: "GoRaceTest/1.0",
			})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				okCount++
			} else if errors.Is(err, shortlinks.ErrMaxClicksReached) {
				maxReachedCount++
			}
		}(i)
	}
	wg.Wait()

	if okCount != 15 || maxReachedCount != 25 {
		t.Fatalf("expected exact atomic MaxClicks enforcement (15 ok, 25 blocked), got ok=%d blocked=%d", okCount, maxReachedCount)
	}

	stats, err := svc.GetLinkStats(ctxA, linkA.ID, nil, nil)
	if err != nil || stats.TotalClicks != 15 {
		t.Fatalf("expected 15 recorded clicks, got stats=%+v err=%v", stats, err)
	}
}

// --- Driver SQL fake em memória (zero CGO) para validar SQLStore com '?' e '$1' ---

type fakeDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *fakeDriver) Open(string) (driver.Conn, error) {
	return &fakeConn{d: d}, nil
}

type fakeConn struct {
	d *fakeDriver
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *fakeConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (c *fakeConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	switch {
	case strings.Contains(query, "SELECT COUNT(1) FROM shortlinks"):
		return &fakeRows{
			cols: []string{"count"},
			rows: [][]driver.Value{{int64(0)}},
		}, nil
	case strings.Contains(query, "FROM shortlinks"):
		return &fakeRows{
			cols: []string{
				"id", "tenant_id", "domain", "slug", "destination_url", "status_code",
				"title", "tags_json", "active", "utms_json", "preserve_query_params",
				"starts_at", "expires_at", "expired_url", "max_clicks", "click_count",
				"password_hash", "variants_json", "device_targets_json", "metadata_json",
				"created_by", "created_at", "updated_at",
			},
			rows: [][]driver.Value{{
				"slk_1", "t1", "", "promo", "https://acme.com", int64(302),
				"Promo", `["tag1"]`, true, `{"source":"email"}`, true,
				nil, nil, "", int64(100), int64(1),
				"", `[]`, `{}`, `{"k":"v"}`,
				"usr_1", now, now,
			}},
		}, nil
	case strings.Contains(query, "FROM shortlink_contact_links"):
		return &fakeRows{
			cols: []string{"id", "tenant_id", "short_link_id", "token", "contact_id", "channel", "campaign_id", "custom_metadata_json", "created_at"},
			rows: [][]driver.Value{{
				"clk_1", "t1", "slk_1", "tok_123", "cnt_1", "whatsapp", "cmp_1", `{"step":"1"}`, now,
			}},
		}, nil
	case strings.Contains(query, "FROM shortlink_clicks"):
		return &fakeRows{
			cols: []string{
				"id", "tenant_id", "short_link_id", "contact_link_id", "contact_id",
				"visitor_id", "channel", "campaign_id", "clicked_at", "ip_hash",
				"user_agent", "device", "os", "browser", "referrer",
				"variant_key", "utms_json", "custom_metadata_json",
			},
			rows: [][]driver.Value{{
				"cev_1", "t1", "slk_1", "clk_1", "cnt_1",
				"contact:cnt_1", "whatsapp", "cmp_1", now, "hash123",
				"Mozilla/5.0", "ios", "iOS", "Safari", "https://orkesio.com",
				"A", `{"source":"email"}`, `{"step":"1"}`,
			}},
		}, nil
	default:
		return &fakeRows{cols: []string{"id"}}, nil
	}
}

type fakeRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestMigrationsAndSQLStoreBothPlaceholders(t *testing.T) {
	// 1. Migrations() fs.FS
	mfs := shortlinks.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_shortlinks_tables.sql" {
		t.Fatalf("unexpected migration files: %+v", entries)
	}
	ddlBytes, err := fs.ReadFile(mfs, "0001_create_shortlinks_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	ddl := string(ddlBytes)
	for _, table := range []string{"CREATE TABLE IF NOT EXISTS shortlinks", "CREATE TABLE IF NOT EXISTS shortlink_contact_links", "CREATE TABLE IF NOT EXISTS shortlink_clicks"} {
		if !strings.Contains(ddl, table) {
			t.Fatalf("DDL missing %q", table)
		}
	}

	// 2. Nil DB check
	if _, err := shortlinks.NewSQLStore(nil); !errors.Is(err, shortlinks.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	// 3. Testa SQLStore com '?' (SQLite/MySQL) e '$1' (PostgreSQL)
	drvQ := &fakeDriver{}
	sql.Register("shortlinks_fake_q", drvQ)
	dbQ, err := sql.Open("shortlinks_fake_q", "")
	if err != nil {
		t.Fatalf("sql.Open q: %v", err)
	}
	defer dbQ.Close()

	drvPG := &fakeDriver{}
	sql.Register("shortlinks_fake_pg", drvPG)
	dbPG, err := sql.Open("shortlinks_fake_pg", "")
	if err != nil {
		t.Fatalf("sql.Open pg: %v", err)
	}
	defer dbPG.Close()

	storeQ, err := shortlinks.NewSQLStore(dbQ)
	if err != nil {
		t.Fatalf("NewSQLStore q: %v", err)
	}
	storePG, err := shortlinks.NewSQLStore(dbPG, shortlinks.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC()

	for _, st := range []*shortlinks.SQLStore{storeQ, storePG} {
		if err := st.CreateLink(ctx, shortlinks.ShortLink{
			ID: "slk_1", TenantID: "t1", Slug: "promo", DestinationURL: "https://acme.com",
			StatusCode: 302, Active: true, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatalf("CreateLink: %v", err)
		}
		if _, err := st.SlugExists(ctx, "t1", "", "promo", ""); err != nil {
			t.Fatalf("SlugExists: %v", err)
		}
		if _, err := st.GetLink(ctx, "t1", "slk_1"); err != nil {
			t.Fatalf("GetLink: %v", err)
		}
		if _, err := st.GetLinkBySlug(ctx, "t1", "", "promo"); err != nil {
			t.Fatalf("GetLinkBySlug: %v", err)
		}
		if err := st.UpdateLink(ctx, shortlinks.ShortLink{
			ID: "slk_1", TenantID: "t1", Slug: "promo", DestinationURL: "https://acme.com/v2",
			StatusCode: 302, Active: true, UpdatedAt: now,
		}); err != nil {
			t.Fatalf("UpdateLink: %v", err)
		}
		if _, err := st.ListLinks(ctx, "t1", shortlinks.ListFilter{Query: "promo", Tag: "tag1"}); err != nil {
			t.Fatalf("ListLinks: %v", err)
		}
		if _, err := st.IncrementClickCount(ctx, "t1", "slk_1", 100); err != nil {
			t.Fatalf("IncrementClickCount: %v", err)
		}
		if err := st.CreateContactLink(ctx, shortlinks.ContactLink{
			ID: "clk_1", TenantID: "t1", ShortLinkID: "slk_1", Token: "tok_123", ContactID: "cnt_1", CreatedAt: now,
		}); err != nil {
			t.Fatalf("CreateContactLink: %v", err)
		}
		if _, err := st.GetContactLinkByToken(ctx, "t1", "slk_1", "tok_123"); err != nil {
			t.Fatalf("GetContactLinkByToken: %v", err)
		}
		if err := st.RecordClick(ctx, shortlinks.ClickEvent{
			ID: "cev_1", TenantID: "t1", ShortLinkID: "slk_1", ClickedAt: now,
		}); err != nil {
			t.Fatalf("RecordClick: %v", err)
		}
		if _, err := st.ListLinkClicks(ctx, "t1", "slk_1", &now, &now); err != nil {
			t.Fatalf("ListLinkClicks: %v", err)
		}
		if _, err := st.ListContactClicks(ctx, "t1", "cnt_1", 10); err != nil {
			t.Fatalf("ListContactClicks: %v", err)
		}
		if err := st.DeleteLink(ctx, "t1", "slk_1"); err != nil {
			t.Fatalf("DeleteLink: %v", err)
		}
	}

	drvQ.mu.Lock()
	defer drvQ.mu.Unlock()
	if len(drvQ.queries) == 0 || !strings.Contains(drvQ.queries[0], "?") || strings.Contains(drvQ.queries[0], "$1") {
		t.Fatalf("expected '?' placeholders in default SQLStore: %v", drvQ.queries)
	}

	drvPG.mu.Lock()
	defer drvPG.mu.Unlock()
	if len(drvPG.queries) == 0 || !strings.Contains(drvPG.queries[0], "$1") || strings.Contains(drvPG.queries[0], "?") {
		t.Fatalf("expected '$1' placeholders in Postgres SQLStore: %v", drvPG.queries)
	}
}

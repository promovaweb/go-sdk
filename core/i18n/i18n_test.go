package i18n_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/promovaweb/go-sdk/core/i18n"
)

func newTestFS() fstest.MapFS {
	return fstest.MapFS{
		"pt-BR.json": &fstest.MapFile{
			Data: []byte(`{
				"greeting": "Olá, {{name}}!",
				"nav": {
					"home": "Início"
				},
				"items": {
					"zero": "Nenhum item",
					"one": "{{count}} item",
					"other": "{{count}} itens"
				}
			}`),
		},
		"pt.json": &fstest.MapFile{
			Data: []byte(`{
				"fallback_pt": "Texto base em português",
				"nav": {
					"about": "Sobre"
				}
			}`),
		},
		"en.json": &fstest.MapFile{
			Data: []byte(`{
				"greeting": "Hello, {{name}}!",
				"only_en": "English default",
				"items": {
					"zero": "No items",
					"one": "{{count}} item",
					"other": "{{count}} items"
				}
			}`),
		},
	}
}

func TestLoadFSAndFallbackChain(t *testing.T) {
	b := i18n.NewBundle("en")
	if err := b.LoadFS(newTestFS()); err != nil {
		t.Fatalf("LoadFS falhou: %v", err)
	}

	wantLocales := []string{"en", "pt", "pt-BR"}
	if got := b.Locales(); !reflect.DeepEqual(got, wantLocales) {
		t.Fatalf("Locales() = %v, esperado %v", got, wantLocales)
	}

	ctxPTBR := i18n.WithLocale(context.Background(), "pt_br")
	if got := b.T(ctxPTBR, "greeting", map[string]any{"name": "Luiz"}); got != "Olá, Luiz!" {
		t.Fatalf("greeting pt-BR = %q, esperado %q", got, "Olá, Luiz!")
	}
	if got := b.T(ctxPTBR, "nav.home"); got != "Início" {
		t.Fatalf("nav.home pt-BR = %q, esperado %q", got, "Início")
	}
	// Fallback pt-BR -> pt
	if got := b.T(ctxPTBR, "nav.about"); got != "Sobre" {
		t.Fatalf("nav.about fallback pt = %q, esperado %q", got, "Sobre")
	}
	// Fallback pt-BR -> pt -> default (en)
	if got := b.T(ctxPTBR, "only_en"); got != "English default" {
		t.Fatalf("only_en fallback en = %q, esperado %q", got, "English default")
	}
	// Chave inexistente retorna a própria chave.
	if got := b.T(ctxPTBR, "missing.key"); got != "missing.key" {
		t.Fatalf("missing.key = %q, esperado %q", got, "missing.key")
	}
}

func TestPluralization(t *testing.T) {
	b := i18n.NewBundle("pt-BR")
	if err := b.LoadFS(newTestFS()); err != nil {
		t.Fatalf("LoadFS falhou: %v", err)
	}

	cases := []struct {
		locale string
		count  int64
		want   string
	}{
		{"pt-BR", 0, "Nenhum item"},
		{"pt-BR", 1, "1 item"},
		{"pt-BR", 5, "5 itens"},
		{"en", 0, "No items"},
		{"en", 1, "1 item"},
		{"en", 3, "3 items"},
	}

	for _, tc := range cases {
		if got := b.TNFor(tc.locale, "items", tc.count); got != tc.want {
			t.Errorf("TNFor(%q, items, %d) = %q, esperado %q", tc.locale, tc.count, got, tc.want)
		}
	}
}

func TestParseAcceptLanguage(t *testing.T) {
	header := "es-ES;q=0.5, pt-BR;q=0.9, en;q=0.8, fr;q=0"
	got := i18n.ParseAcceptLanguage(header)
	want := []string{"pt-BR", "en", "es-ES"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseAcceptLanguage = %v, esperado %v", got, want)
	}
}

func TestMiddlewarePrecedence(t *testing.T) {
	b := i18n.NewBundle("en")
	if err := b.LoadFS(newTestFS()); err != nil {
		t.Fatalf("LoadFS falhou: %v", err)
	}

	handler := i18n.Middleware(
		b,
		i18n.WithQueryParam("lang"),
		i18n.WithCookieName("locale"),
		i18n.WithUserLocaleFunc(func(r *http.Request) string {
			return r.Header.Get("X-User-Locale")
		}),
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(i18n.LocaleFromContext(r.Context())))
	}))

	// 1. Query param vence tudo.
	req := httptest.NewRequest(http.MethodGet, "/?lang=pt-BR", nil)
	req.AddCookie(&http.Cookie{Name: "locale", Value: "en"})
	req.Header.Set("X-User-Locale", "en")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "pt-BR" {
		t.Fatalf("query param: got %q, esperado %q", got, "pt-BR")
	}

	// 2. Cookie vence user func e Accept-Language.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "locale", Value: "pt"})
	req.Header.Set("X-User-Locale", "en")
	req.Header.Set("Accept-Language", "en")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "pt" {
		t.Fatalf("cookie: got %q, esperado %q", got, "pt")
	}

	// 3. Accept-Language usado como fallback.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "pt-BR;q=0.9, en;q=0.5")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "pt-BR" {
		t.Fatalf("Accept-Language: got %q, esperado %q", got, "pt-BR")
	}
}

func TestFormatMoneyCents(t *testing.T) {
	cases := []struct {
		locale   string
		cents    int64
		currency string
		want     string
	}{
		{"pt-BR", 123456, "BRL", "R$ 1.234,56"},
		{"pt-BR", -1234, "BRL", "-R$ 12,34"},
		{"pt-BR", 0, "BRL", "R$ 0,00"},
		{"en-US", 123456, "USD", "$1,234.56"},
		{"en-US", -500, "USD", "-$5.00"},
		{"es-ES", 123456, "EUR", "1.234,56 €"},
	}

	for _, tc := range cases {
		if got := i18n.FormatMoneyCents(tc.locale, tc.cents, tc.currency); got != tc.want {
			t.Errorf("FormatMoneyCents(%q, %d, %q) = %q, esperado %q",
				tc.locale, tc.cents, tc.currency, got, tc.want)
		}
	}
}

func TestFormatDate(t *testing.T) {
	dt := time.Date(2027, time.January, 2, 14, 30, 0, 0, time.UTC)

	if got := i18n.FormatDate("pt-BR", dt, i18n.DateShort); got != "02/01/2027" {
		t.Errorf("pt-BR DateShort = %q", got)
	}
	if got := i18n.FormatDate("pt-BR", dt, i18n.DateLong); got != "2 de janeiro de 2027" {
		t.Errorf("pt-BR DateLong = %q", got)
	}
	if got := i18n.FormatDate("en-US", dt, i18n.DateShort); got != "01/02/2027" {
		t.Errorf("en-US DateShort = %q", got)
	}
	if got := i18n.FormatDate("pt-BR", dt, i18n.DateTimeShort); got != "02/01/2027 14:30" {
		t.Errorf("pt-BR DateTimeShort = %q", got)
	}
}

func TestConcurrency(t *testing.T) {
	b := i18n.NewBundle("en")
	if err := b.LoadFS(newTestFS()); err != nil {
		t.Fatalf("LoadFS falhou: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx := i18n.WithLocale(context.Background(), "pt-BR")
			_ = b.T(ctx, "greeting", map[string]any{"name": id})
			_ = b.TN(ctx, "items", int64(id%3))
			_ = b.Locales()
		}(i)
	}
	wg.Wait()
}

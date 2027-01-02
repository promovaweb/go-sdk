package i18n

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type localeContextKey struct{}

// WithLocale retorna um novo context.Context carregando o locale normalizado.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeContextKey{}, normalizeLocale(locale))
}

// LocaleFromContext extrai o locale armazenado no context.Context.
// Retorna string vazia caso nenhum locale tenha sido definido.
func LocaleFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if loc, ok := ctx.Value(localeContextKey{}).(string); ok {
		return loc
	}
	return ""
}

// ParseAcceptLanguage interpreta o cabeçalho HTTP Accept-Language segundo a
// RFC 9110, retornando os locales ordenados por q-value decrescente.
// Entradas com q=0 ou inválidas são ignoradas.
func ParseAcceptLanguage(header string) []string {
	if strings.TrimSpace(header) == "" {
		return nil
	}

	type langEntry struct {
		tag string
		q   float64
		idx int
	}

	parts := strings.Split(header, ",")
	entries := make([]langEntry, 0, len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		sub := strings.Split(part, ";")
		tag := strings.TrimSpace(sub[0])
		if tag == "" || tag == "*" {
			continue
		}

		q := 1.0
		valid := true
		for _, param := range sub[1:] {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(strings.ToLower(param), "q=") {
				valStr := strings.TrimSpace(param[2:])
				parsed, err := strconv.ParseFloat(valStr, 64)
				if err != nil || parsed < 0 || parsed > 1 {
					valid = false
					break
				}
				q = parsed
			}
		}
		if !valid || q == 0 {
			continue
		}

		entries = append(entries, langEntry{
			tag: normalizeLocale(tag),
			q:   q,
			idx: i,
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].q != entries[j].q {
			return entries[i].q > entries[j].q
		}
		return entries[i].idx < entries[j].idx
	})

	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.tag)
	}
	return out
}

// MiddlewareOption configura o comportamento do Middleware HTTP.
type MiddlewareOption func(*middlewareConfig)

type middlewareConfig struct {
	queryParam     string
	cookieName     string
	userLocaleFunc func(*http.Request) string
}

// WithQueryParam define o nome do parâmetro de query usado para selecionar o
// idioma (ex.: "lang").
func WithQueryParam(name string) MiddlewareOption {
	return func(cfg *middlewareConfig) {
		cfg.queryParam = strings.TrimSpace(name)
	}
}

// WithCookieName define o nome do cookie usado para selecionar o idioma.
func WithCookieName(name string) MiddlewareOption {
	return func(cfg *middlewareConfig) {
		cfg.cookieName = strings.TrimSpace(name)
	}
}

// WithUserLocaleFunc define uma função opcional para obter a preferência de
// idioma do usuário autenticado.
func WithUserLocaleFunc(fn func(*http.Request) string) MiddlewareOption {
	return func(cfg *middlewareConfig) {
		cfg.userLocaleFunc = fn
	}
}

// Middleware detecta o locale da requisição HTTP e o injeta no context.Context.
// Ordem de precedência:
//  1. Query param (se configurado com WithQueryParam).
//  2. Cookie (se configurado com WithCookieName).
//  3. Função de preferência do usuário (se configurada com WithUserLocaleFunc).
//  4. Cabeçalho Accept-Language (RFC 9110, com q-values).
//  5. Locale padrão do Bundle.
func Middleware(bundle *Bundle, opts ...MiddlewareOption) func(http.Handler) http.Handler {
	cfg := &middlewareConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var candidates []string

			if cfg.queryParam != "" {
				if q := r.URL.Query().Get(cfg.queryParam); q != "" {
					candidates = append(candidates, q)
				}
			}
			if cfg.cookieName != "" {
				if c, err := r.Cookie(cfg.cookieName); err == nil && c.Value != "" {
					candidates = append(candidates, c.Value)
				}
			}
			if cfg.userLocaleFunc != nil {
				if ul := cfg.userLocaleFunc(r); ul != "" {
					candidates = append(candidates, ul)
				}
			}
			if al := r.Header.Get("Accept-Language"); al != "" {
				candidates = append(candidates, ParseAcceptLanguage(al)...)
			}

			locale := bundle.matchLocale(candidates...)
			next.ServeHTTP(w, r.WithContext(WithLocale(r.Context(), locale)))
		})
	}
}

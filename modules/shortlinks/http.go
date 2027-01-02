package shortlinks

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// HandlerOption customiza a extração de slug e domínio nos handlers HTTP.
type HandlerOption func(*handlerConfig)

type handlerConfig struct {
	slugExtractor   func(*http.Request) string
	domainExtractor func(*http.Request) string
}

// WithSlugExtractor sobrescreve a função que extrai o slug da URL do request HTTP.
func WithSlugExtractor(fn func(*http.Request) string) HandlerOption {
	return func(c *handlerConfig) {
		if fn != nil {
			c.slugExtractor = fn
		}
	}
}

// WithDomainExtractor sobrescreve a função que extrai o domínio do request HTTP.
func WithDomainExtractor(fn func(*http.Request) string) HandlerOption {
	return func(c *handlerConfig) {
		if fn != nil {
			c.domainExtractor = fn
		}
	}
}

// RedirectHandler retorna um http.Handler pronto para net/http, runtime/router e runtime/server.
// Responde HTTP 301/302/307/308 no sucesso, HTTP 410 Gone quando expirado/inativo/limite atingido
// sem ExpiredURL, HTTP 401 quando senha é exigida, HTTP 403 quando senha é inválida e HTTP 404
// quando o link não existe ou ainda não iniciou.
func (s *Service) RedirectHandler(opts ...HandlerOption) http.Handler {
	cfg := &handlerConfig{
		slugExtractor:   defaultSlugFromRequest,
		domainExtractor: defaultDomainFromRequest,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		linkSlug := strings.TrimSpace(cfg.slugExtractor(r))
		if linkSlug == "" {
			http.Error(w, ErrNotFound.Error(), http.StatusNotFound)
			return
		}
		domain := cfg.domainExtractor(r)

		password := strings.TrimSpace(r.Header.Get("X-Shortlink-Password"))
		if password == "" {
			password = strings.TrimSpace(r.URL.Query().Get("password"))
		}

		headers := make(map[string]string, len(r.Header))
		for k, vals := range r.Header {
			if len(vals) > 0 {
				headers[k] = vals[0]
			}
		}

		var visitorID string
		if ck, err := r.Cookie("sl_vid"); err == nil && ck != nil {
			visitorID = strings.TrimSpace(ck.Value)
		}

		res, err := s.Resolve(r.Context(), domain, linkSlug, ResolveRequest{
			TrackingToken: strings.TrimSpace(r.URL.Query().Get("tk")),
			VisitorID:     visitorID,
			Password:      password,
			IP:            extractClientIP(r),
			UserAgent:     r.UserAgent(),
			Referrer:      r.Referer(),
			Channel:       strings.TrimSpace(r.URL.Query().Get("ch")),
			QueryParams:   r.URL.Query(),
			Headers:       headers,
		})
		if err != nil {
			writeResolveError(w, err)
			return
		}

		// Evita cache indevido em redirects dinâmicos ou temporários
		if res.StatusCode == http.StatusFound || res.StatusCode == http.StatusTemporaryRedirect {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		}
		http.Redirect(w, r, res.TargetURL, res.StatusCode)
	})
}

// QRCodeHandler retorna um http.Handler que renderiza o QR Code da URL curta
// de um ShortLink em SVG (?format=svg, padrão) ou PNG (?format=png).
// Aceita também ?size=256, ?margin=4, ?level=L|M|Q|H, ?fg=#000000, ?bg=#FFFFFF e ?tk=<token>.
func (s *Service) QRCodeHandler(opts ...HandlerOption) http.Handler {
	cfg := &handlerConfig{
		slugExtractor:   defaultQRSlugFromRequest,
		domainExtractor: defaultDomainFromRequest,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		linkSlug := strings.TrimSpace(cfg.slugExtractor(r))
		if linkSlug == "" {
			http.Error(w, ErrNotFound.Error(), http.StatusNotFound)
			return
		}
		domain := NormalizeDomain(cfg.domainExtractor(r))
		link, err := s.GetBySlug(r.Context(), domain, linkSlug)
		if err != nil && domain != "" && errors.Is(err, ErrNotFound) {
			link, err = s.GetBySlug(r.Context(), "", linkSlug)
		}
		if err != nil {
			writeResolveError(w, err)
			return
		}

		content := s.FormatURL(link)
		if tk := strings.TrimSpace(r.URL.Query().Get("tk")); tk != "" {
			content += "?tk=" + tk
		}

		q := r.URL.Query()
		qrOpts := QROptions{
			Size:    256,
			Margin:  4,
			Level:   QRLevelM,
			FgColor: q.Get("fg"),
			BgColor: q.Get("bg"),
		}
		if szStr := strings.TrimSpace(q.Get("size")); szStr != "" {
			if sz, err := strconv.Atoi(szStr); err == nil && sz > 0 && sz <= 2048 {
				qrOpts.Size = sz
			}
		}
		if mgStr := strings.TrimSpace(q.Get("margin")); mgStr != "" {
			if mg, err := strconv.Atoi(mgStr); err == nil && mg >= 0 && mg <= 32 {
				qrOpts.Margin = mg
			}
		}
		switch strings.ToUpper(strings.TrimSpace(q.Get("level"))) {
		case "L":
			qrOpts.Level = QRLevelL
		case "M", "":
			qrOpts.Level = QRLevelM
		case "Q":
			qrOpts.Level = QRLevelQ
		case "H":
			qrOpts.Level = QRLevelH
		}

		format := strings.ToLower(strings.TrimSpace(q.Get("format")))
		if format == "" {
			format = "svg"
		}

		switch format {
		case "svg":
			svgStr, err := RenderQRCodeSVG(content, qrOpts)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(svgStr))
		case "png":
			pngBytes, err := RenderQRCodePNG(content, qrOpts)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(pngBytes)
		default:
			http.Error(w, "formato QR inválido (use svg ou png)", http.StatusBadRequest)
		}
	})
}

func writeResolveError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tenant.ErrMissingTenant), errors.Is(err, tenant.ErrInvalidTenant):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, ErrPasswordRequired):
		w.Header().Set("WWW-Authenticate", `Shortlink realm="Protected ShortLink"`)
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, ErrInvalidPassword):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, ErrExpired), errors.Is(err, ErrMaxClicksReached), errors.Is(err, ErrInactive):
		http.Error(w, err.Error(), http.StatusGone)
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrNotStarted):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func defaultSlugFromRequest(r *http.Request) string {
	if v := strings.TrimSpace(r.PathValue("slug")); v != "" {
		return v
	}
	if v := strings.TrimSpace(r.URL.Query().Get("slug")); v != "" {
		return v
	}
	trimmed := strings.Trim(r.URL.Path, "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	return parts[len(parts)-1]
}

func defaultQRSlugFromRequest(r *http.Request) string {
	if v := strings.TrimSpace(r.PathValue("slug")); v != "" {
		return v
	}
	if v := strings.TrimSpace(r.URL.Query().Get("slug")); v != "" {
		return v
	}
	trimmed := strings.Trim(r.URL.Path, "/")
	trimmed = strings.TrimSuffix(trimmed, "/qr")
	trimmed = strings.TrimSuffix(trimmed, ".svg")
	trimmed = strings.TrimSuffix(trimmed, ".png")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	return parts[len(parts)-1]
}

func defaultDomainFromRequest(r *http.Request) string {
	if d := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); d != "" {
		first, _, _ := strings.Cut(d, ",")
		return NormalizeDomain(first)
	}
	return NormalizeDomain(r.Host)
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		return strings.TrimSpace(first)
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

package tenant

import (
	"errors"
	"net"
	"net/http"
	"strings"
)

// DefaultHeader is the default HTTP header checked by HeaderExtractor.
const DefaultHeader = "X-Tenant-ID"

// Extractor extracts a tenant identifier from an incoming HTTP request.
// It should return ErrMissingTenant when the extractor's source is absent.
type Extractor func(*http.Request) (string, error)

// ErrorHandler handles missing or invalid tenant errors in Middleware.
type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)

// Option configures Middleware behavior.
type Option func(*middlewareConfig)

type middlewareConfig struct {
	errorHandler ErrorHandler
}

// WithErrorHandler customizes the HTTP response written when tenant extraction
// or validation fails.
func WithErrorHandler(fn ErrorHandler) Option {
	return func(cfg *middlewareConfig) {
		if fn != nil {
			cfg.errorHandler = fn
		}
	}
}

func defaultErrorHandler(w http.ResponseWriter, _ *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}

// HeaderExtractor returns an Extractor that reads the tenant ID from the given
// HTTP header. When header is empty, DefaultHeader ("X-Tenant-ID") is used.
func HeaderExtractor(header string) Extractor {
	name := strings.TrimSpace(header)
	if name == "" {
		name = DefaultHeader
	}
	return func(r *http.Request) (string, error) {
		if r == nil {
			return "", ErrMissingTenant
		}
		val := r.Header.Get(name)
		if val == "" {
			return "", ErrMissingTenant
		}
		if err := Validate(val); err != nil {
			return "", err
		}
		return val, nil
	}
}

// SubdomainExtractor returns an Extractor that extracts the tenant ID from the
// subdomain preceding baseDomain in the request Host header.
func SubdomainExtractor(baseDomain string) Extractor {
	base := strings.Trim(strings.ToLower(strings.TrimSpace(baseDomain)), ".")
	return func(r *http.Request) (string, error) {
		if r == nil || base == "" {
			return "", ErrMissingTenant
		}
		host := stripPort(r.Host)
		host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
		if host == "" {
			return "", ErrMissingTenant
		}
		suffix := "." + base
		if !strings.HasSuffix(host, suffix) {
			return "", ErrMissingTenant
		}
		sub := strings.TrimSuffix(host, suffix)
		if sub == "" {
			return "", ErrMissingTenant
		}
		if err := Validate(sub); err != nil {
			return "", err
		}
		return sub, nil
	}
}

func stripPort(hostport string) string {
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		return host
	}
	return hostport
}

// ChainExtractor tries each extractor in order and returns the first extracted
// tenant ID. If an extractor returns ErrMissingTenant, the next extractor is
// tried. Any other error (such as ErrInvalidTenant) fails closed immediately.
func ChainExtractor(extractors ...Extractor) Extractor {
	list := append([]Extractor(nil), extractors...)
	return func(r *http.Request) (string, error) {
		for _, ext := range list {
			if ext == nil {
				continue
			}
			id, err := ext(r)
			if err == nil {
				if err := Validate(id); err != nil {
					return "", err
				}
				return id, nil
			}
			if errors.Is(err, ErrMissingTenant) {
				continue
			}
			return "", err
		}
		return "", ErrMissingTenant
	}
}

// Middleware returns a fail-closed net/http middleware that extracts and
// validates the tenant ID from every request and stores it in the request
// context. Missing or invalid tenant IDs are rejected with HTTP 400 by default.
func Middleware(extractor Extractor, opts ...Option) func(http.Handler) http.Handler {
	cfg := middlewareConfig{
		errorHandler: defaultErrorHandler,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if extractor == nil {
				cfg.errorHandler(w, r, ErrMissingTenant)
				return
			}
			id, err := extractor(r)
			if err != nil {
				cfg.errorHandler(w, r, err)
				return
			}
			ctx, err := WithTenant(r.Context(), id)
			if err != nil {
				cfg.errorHandler(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

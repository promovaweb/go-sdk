package sharelinks

import (
	"context"
	"errors"
	"net/http"
)

type contextKey struct{}

// WithShareLink injeta um ShareLink validado no context.Context.
func WithShareLink(ctx context.Context, link ShareLink) context.Context {
	return context.WithValue(ctx, contextKey{}, link)
}

// ShareLinkFromContext extrai o ShareLink validado do context.Context.
func ShareLinkFromContext(ctx context.Context) (ShareLink, bool) {
	if ctx == nil {
		return ShareLink{}, false
	}
	link, ok := ctx.Value(contextKey{}).(ShareLink)
	return link, ok
}

// RequireShareLink é um middleware HTTP que extrai o token público, resolve o
// link via Service, valida o escopo exigido e injeta o ShareLink no contexto.
func RequireShareLink(svc *Service, requiredScope Scope, tokenExtractor func(*http.Request) string) func(http.Handler) http.Handler {
	if tokenExtractor == nil {
		tokenExtractor = func(r *http.Request) string {
			return r.URL.Query().Get("token")
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := tokenExtractor(r)
			if token == "" {
				http.Error(w, ErrNotFound.Error(), http.StatusUnauthorized)
				return
			}
			in := ResolveInput{
				Password:  r.Header.Get("X-Share-Password"),
				IP:        r.RemoteAddr,
				UserAgent: r.UserAgent(),
			}
			link, err := svc.Resolve(r.Context(), token, in)
			if err != nil {
				status := http.StatusUnauthorized
				switch {
				case errors.Is(err, ErrNotFound):
					status = http.StatusNotFound
				case errors.Is(err, ErrRevoked), errors.Is(err, ErrExpired), errors.Is(err, ErrMaxViewsReached):
					status = http.StatusGone
				case errors.Is(err, ErrPasswordRequired), errors.Is(err, ErrInvalidPassword):
					status = http.StatusUnauthorized
				}
				http.Error(w, err.Error(), status)
				return
			}
			if requiredScope != "" && link.Scope != requiredScope {
				http.Error(w, ErrScopeMismatch.Error(), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithShareLink(r.Context(), link)))
		})
	}
}

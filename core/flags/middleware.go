package flags

import (
	"net/http"
)

// RequireFlag retorna um middleware HTTP que bloqueia a requisição com statusCode
// (403 por padrão se statusCode <= 0) quando a flag estiver desativada para o
// EvalContext extraído da requisição.
func RequireFlag(
	svc *Service,
	flagKey string,
	extractor func(*http.Request) EvalContext,
	statusCode int,
) func(http.Handler) http.Handler {
	if statusCode <= 0 {
		statusCode = http.StatusForbidden
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if svc == nil {
				http.Error(w, http.StatusText(statusCode), statusCode)
				return
			}
			var evalCtx EvalContext
			if extractor != nil {
				evalCtx = extractor(r)
			}
			if !svc.IsEnabled(r.Context(), flagKey, evalCtx) {
				http.Error(w, http.StatusText(statusCode), statusCode)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

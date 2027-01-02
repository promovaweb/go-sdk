package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// actorMiddleware resolves the authenticated identity.Actor from gateway headers
// (compatible with Go APIs and Laravel Go backends) and attaches it to the context.
func actorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID, _ := tenant.FromContext(r.Context())

		userID := strings.TrimSpace(r.Header.Get("X-Actor-ID"))
		if userID == "" {
			next.ServeHTTP(w, r.WithContext(identity.WithActor(r.Context(), identity.Anonymous())))
			return
		}

		actor := identity.Actor{
			ID:       userID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
			Email:    strings.TrimSpace(r.Header.Get("X-Actor-Email")),
			Roles:    []string{"member"},
		}
		next.ServeHTTP(w, r.WithContext(identity.WithActor(r.Context(), actor)))
	})
}

// newRouter builds an HTTP handler with fail-closed multi-tenant enforcement
// and identity.Actor propagation.
func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		tenantID, err := tenant.Require(r.Context())
		if err != nil {
			http.Error(w, "missing tenant", http.StatusBadRequest)
			return
		}

		actor := identity.MustFromContext(r.Context())
		if !actor.IsAuthenticated() {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tenant_id": tenantID,
			"actor":     actor,
		})
	})

	// Fail-closed: requests without a valid X-Tenant-ID are rejected with 400
	// before reaching actorMiddleware or any business handler.
	mw := tenant.Middleware(tenant.HeaderExtractor(tenant.DefaultHeader))
	return mw(actorMiddleware(mux))
}

func main() {
	log.Println("HTTP multi-tenant example ouvindo em http://127.0.0.1:8081")
	if err := http.ListenAndServe("127.0.0.1:8081", newRouter()); err != nil {
		log.Fatal(err)
	}
}

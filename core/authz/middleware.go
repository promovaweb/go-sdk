package authz

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/promovaweb/go-sdk/core/identity"
)

// RequireAbility returns a net/http middleware that authorizes requests using gate
// and ability. Unauthenticated callers receive 401 Unauthorized; denied callers
// receive 403 Forbidden.
func RequireAbility(gate *Gate, ability string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := identity.FromContext(r.Context())
			if !ok || !actor.IsAuthenticated() {
				http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
				return
			}
			if gate == nil {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			if err := gate.Authorize(r.Context(), ability, nil); err != nil {
				if errors.Is(err, ErrUnauthenticated) {
					http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
					return
				}
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission returns a net/http middleware that checks whether the
// authenticated actor holds perm in store for the active tenant.
// Unauthenticated callers receive 401 Unauthorized; missing tenant, errors,
// or insufficient permissions receive 403 Forbidden.
func RequirePermission(store RoleStore, perm string) func(http.Handler) http.Handler {
	target := strings.TrimSpace(perm)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := identity.FromContext(r.Context())
			if !ok || !actor.IsAuthenticated() {
				http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
				return
			}
			if store == nil || target == "" {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			allowed, err := store.HasPermission(r.Context(), actor, target)
			if err != nil || !allowed {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole returns a net/http middleware that requires the authenticated actor
// to hold at least one of the specified roles. Unauthenticated callers receive
// 401 Unauthorized; callers without a matching role receive 403 Forbidden.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowedRoles := slices.Clone(roles)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := identity.FromContext(r.Context())
			if !ok || !actor.IsAuthenticated() {
				http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
				return
			}
			if len(allowedRoles) == 0 || !actor.HasAnyRole(allowedRoles...) {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireFeatureAndAbility returns a net/http middleware that enforces both a
// feature/entitlement check (via gate.HasFeature) and an ability authorization
// check (via gate.Authorize). Unauthenticated callers receive 401 Unauthorized;
// missing feature entitlement or denied ability receive 403 Forbidden.
func RequireFeatureAndAbility(gate *Gate, feature, ability string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := identity.FromContext(r.Context())
			if !ok || !actor.IsAuthenticated() {
				http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
				return
			}
			if gate == nil {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			enabled, err := gate.HasFeature(r.Context(), feature)
			if err != nil || !enabled {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			if err := gate.Authorize(r.Context(), ability, nil); err != nil {
				if errors.Is(err, ErrUnauthenticated) {
					http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
					return
				}
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

package ratelimit

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// HeaderRateLimitLimit is the standard IETF RateLimit quota ceiling header.
	HeaderRateLimitLimit = "RateLimit-Limit"

	// HeaderRateLimitRemaining is the standard IETF RateLimit remaining units header.
	HeaderRateLimitRemaining = "RateLimit-Remaining"

	// HeaderRateLimitReset is the standard IETF RateLimit delta-seconds reset header.
	HeaderRateLimitReset = "RateLimit-Reset"

	// HeaderRetryAfter is the RFC 9110 Retry-After delta-seconds header sent on 429 responses.
	HeaderRetryAfter = "Retry-After"
)

// KeyFunc extracts the rate limit partition key from an incoming HTTP request.
type KeyFunc func(r *http.Request) (string, error)

// PolicyResolver dynamically resolves the rate limit Policy for an HTTP request
// (for example, looking up Free/Pro/Enterprise quotas by tenant plan).
type PolicyResolver func(ctx context.Context, r *http.Request) (Policy, error)

// StaticPolicy returns a PolicyResolver that always applies policy.
func StaticPolicy(policy Policy) PolicyResolver {
	return func(context.Context, *http.Request) (Policy, error) {
		return policy, nil
	}
}

// ParseTrustedProxies parses CIDR blocks or single IP addresses into []*net.IPNet
// for use with KeyByIP and ClientIP.
func ParseTrustedProxies(cidrs ...string) ([]*net.IPNet, error) {
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, raw := range cidrs {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		if strings.Contains(item, "/") {
			_, network, err := net.ParseCIDR(item)
			if err != nil {
				return nil, fmt.Errorf("ratelimit: invalid trusted proxy cidr %q: %w", item, err)
			}
			nets = append(nets, network)
			continue
		}
		ip := net.ParseIP(item)
		if ip == nil {
			return nil, fmt.Errorf("ratelimit: invalid trusted proxy ip %q", item)
		}
		bits := 128
		if ip4 := ip.To4(); ip4 != nil {
			ip = ip4
			bits = 32
		}
		nets = append(nets, &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(bits, bits),
		})
	}
	return nets, nil
}

// ClientIP extracts the caller's IP address safely. Forwarded headers
// (X-Forwarded-For and X-Real-IP) are ONLY consulted when r.RemoteAddr belongs
// to trustedProxies; otherwise r.RemoteAddr is used directly to prevent spoofing.
// When walking X-Forwarded-For from right to left, the first untrusted hop is
// returned as the true client IP.
func ClientIP(r *http.Request, trustedProxies []*net.IPNet) (string, error) {
	if r == nil {
		return "", ErrMissingIP
	}
	remoteHost := parseHost(r.RemoteAddr)
	remoteIP := net.ParseIP(remoteHost)
	if remoteIP == nil {
		return "", ErrMissingIP
	}

	if len(trustedProxies) == 0 || !isTrustedIP(remoteIP, trustedProxies) {
		return remoteIP.String(), nil
	}

	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		var validChain []net.IP
		for _, part := range parts {
			candidate := net.ParseIP(strings.TrimSpace(part))
			if candidate != nil {
				validChain = append(validChain, candidate)
			}
		}
		// Traverse right-to-left skipping trusted proxies to find the connecting client.
		for i := len(validChain) - 1; i >= 0; i-- {
			if !isTrustedIP(validChain[i], trustedProxies) {
				return validChain[i].String(), nil
			}
		}
		if len(validChain) > 0 {
			return validChain[0].String(), nil
		}
	}

	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		if candidate := net.ParseIP(xri); candidate != nil {
			return candidate.String(), nil
		}
	}

	return remoteIP.String(), nil
}

func parseHost(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return strings.Trim(host, "[]")
	}
	return strings.Trim(addr, "[]")
}

func isTrustedIP(ip net.IP, trusted []*net.IPNet) bool {
	if ip == nil {
		return false
	}
	for _, network := range trusted {
		if network != nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

// KeyByIP partitions rate limits by client IP address, honoring X-Forwarded-For
// only when the immediate peer matches trustedProxies.
func KeyByIP(trustedProxies []*net.IPNet) KeyFunc {
	return func(r *http.Request) (string, error) {
		ip, err := ClientIP(r, trustedProxies)
		if err != nil {
			return "", err
		}
		return "ip:" + ip, nil
	}
}

// KeyByTenant partitions rate limits fail-closed by the validated tenant ID in r.Context().
func KeyByTenant(r *http.Request) (string, error) {
	if r == nil {
		return "", tenant.ErrMissingTenant
	}
	tid, err := tenant.Require(r.Context())
	if err != nil {
		return "", err
	}
	return "tenant:" + tid, nil
}

// KeyByActor partitions rate limits by the authenticated Actor in r.Context().
// If a tenant is also present in context, the key is scoped to that tenant.
func KeyByActor(r *http.Request) (string, error) {
	if r == nil {
		return "", ErrMissingActor
	}
	actor, ok := identity.FromContext(r.Context())
	if !ok || !actor.IsAuthenticated() {
		return "", ErrMissingActor
	}
	if tid, hasTenant := tenant.FromContext(r.Context()); hasTenant {
		return "tenant:" + tid + ":actor:" + actor.ID, nil
	}
	if actor.TenantID != "" {
		return "tenant:" + actor.TenantID + ":actor:" + actor.ID, nil
	}
	return "actor:" + actor.ID, nil
}

// KeyByAPIKey returns a KeyFunc that partitions rate limits by the value of header
// (defaulting to "X-API-Key" when header is empty). If header is "Authorization",
// any leading "Bearer " prefix is stripped automatically.
func KeyByAPIKey(header string) KeyFunc {
	headerName := strings.TrimSpace(header)
	if headerName == "" {
		headerName = "X-API-Key"
	}
	isAuthHeader := strings.EqualFold(headerName, "Authorization")
	return func(r *http.Request) (string, error) {
		if r == nil {
			return "", ErrMissingAPIKey
		}
		val := strings.TrimSpace(r.Header.Get(headerName))
		if isAuthHeader && len(val) > 7 && strings.EqualFold(val[:7], "Bearer ") {
			val = strings.TrimSpace(val[7:])
		}
		if val == "" {
			return "", ErrMissingAPIKey
		}
		if tid, ok := tenant.FromContext(r.Context()); ok {
			return "tenant:" + tid + ":apikey:" + val, nil
		}
		return "apikey:" + val, nil
	}
}

// KeyByTenantAndRoute partitions rate limits by validated tenant ID, HTTP method,
// and route pattern (using r.Pattern in Go 1.22+ ServeMux when available, falling
// back to r.URL.Path).
func KeyByTenantAndRoute(r *http.Request) (string, error) {
	if r == nil {
		return "", tenant.ErrMissingTenant
	}
	tid, err := tenant.Require(r.Context())
	if err != nil {
		return "", err
	}
	route := strings.TrimSpace(r.Pattern)
	if route == "" && r.URL != nil {
		route = r.URL.Path
	}
	if route == "" {
		route = "/"
	}
	// Go 1.22+ r.Pattern may already include "METHOD /path"; normalize cleanly.
	if strings.Contains(route, " ") {
		return fmt.Sprintf("tenant:%s:route:%s", tid, route), nil
	}
	return fmt.Sprintf("tenant:%s:route:%s:%s", tid, r.Method, route), nil
}

// ComposeKeys builds a composite KeyFunc by joining multiple KeyFuncs with ":".
func ComposeKeys(funcs ...KeyFunc) KeyFunc {
	return func(r *http.Request) (string, error) {
		parts := make([]string, 0, len(funcs))
		for _, fn := range funcs {
			if fn == nil {
				continue
			}
			part, err := fn(r)
			if err != nil {
				return "", err
			}
			parts = append(parts, part)
		}
		if len(parts) == 0 {
			return "", ErrInvalidKey
		}
		return strings.Join(parts, "|"), nil
	}
}

// MiddlewareOption customizes HTTP rate limit middleware behavior.
type MiddlewareOption func(*middlewareConfig)

type middlewareConfig struct {
	clock func() time.Time
}

// WithMiddlewareClock overrides the reference clock used to format delta-second headers.
func WithMiddlewareClock(clock func() time.Time) MiddlewareOption {
	return func(cfg *middlewareConfig) {
		if clock != nil {
			cfg.clock = clock
		}
	}
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code              string `json:"code"`
	Message           string `json:"message"`
	Limit             int64  `json:"limit,omitempty"`
	Remaining         int64  `json:"remaining,omitempty"`
	RetryAfterSeconds int64  `json:"retry_after_seconds,omitempty"`
}

// Middleware enforces rate limits on net/http handlers, injecting standard
// RateLimit-Limit, RateLimit-Remaining, and RateLimit-Reset headers on every
// evaluated response, and returning Retry-After + HTTP 429 JSON when exceeded.
func Middleware(limiter *Limiter, keyFunc KeyFunc, resolver PolicyResolver, opts ...MiddlewareOption) func(http.Handler) http.Handler {
	cfg := middlewareConfig{
		clock: nil,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	nowFn := func() time.Time {
		if cfg.clock != nil {
			return cfg.clock().UTC()
		}
		if limiter != nil && limiter.clock != nil {
			return limiter.clock().UTC()
		}
		return time.Now().UTC()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limiter == nil || keyFunc == nil || resolver == nil {
				writeJSONError(w, http.StatusInternalServerError, "ratelimit_misconfigured", "rate limiter middleware is not properly configured")
				return
			}

			key, err := keyFunc(r)
			if err != nil {
				status, code := classifyKeyError(err)
				writeJSONError(w, status, code, err.Error())
				return
			}

			policy, err := resolver(r.Context(), r)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "policy_resolution_failed", "failed to resolve rate limit policy")
				return
			}

			decision, err := limiter.Allow(r.Context(), key, policy)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "ratelimit_evaluation_failed", "failed to evaluate rate limit")
				return
			}

			now := nowFn()
			resetSec := deltaSecondsCeil(decision.ResetAt.Sub(now))
			w.Header().Set(HeaderRateLimitLimit, strconv.FormatInt(decision.Limit, 10))
			w.Header().Set(HeaderRateLimitRemaining, strconv.FormatInt(decision.Remaining, 10))
			w.Header().Set(HeaderRateLimitReset, strconv.FormatInt(resetSec, 10))

			if !decision.Allowed {
				retrySec := deltaSecondsCeil(decision.RetryAfter)
				if retrySec < 1 {
					retrySec = 1
				}
				w.Header().Set(HeaderRetryAfter, strconv.FormatInt(retrySec, 10))
				writeJSON(w, http.StatusTooManyRequests, errorEnvelope{
					Error: errorBody{
						Code:              "rate_limit_exceeded",
						Message:           "rate limit exceeded; retry after the indicated duration",
						Limit:             decision.Limit,
						Remaining:         decision.Remaining,
						RetryAfterSeconds: retrySec,
					},
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func classifyKeyError(err error) (int, string) {
	switch err {
	case tenant.ErrMissingTenant, tenant.ErrInvalidTenant:
		return http.StatusBadRequest, "missing_or_invalid_tenant"
	case ErrMissingActor, ErrMissingAPIKey:
		return http.StatusUnauthorized, "unauthorized"
	case ErrMissingIP:
		return http.StatusBadRequest, "invalid_client_ip"
	default:
		return http.StatusBadRequest, "invalid_ratelimit_key"
	}
}

func deltaSecondsCeil(d time.Duration) int64 {
	if d <= 0 {
		return 0
	}
	return int64(math.Ceil(d.Seconds()))
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

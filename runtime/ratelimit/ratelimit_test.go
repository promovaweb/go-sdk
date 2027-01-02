package ratelimit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/ratelimit"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(initial time.Time) *fakeClock {
	return &fakeClock{now: initial.UTC()}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

type fakeDistributedCache struct {
	mu   sync.Mutex
	data map[string][]byte
}

func newFakeDistributedCache() *fakeDistributedCache {
	return &fakeDistributedCache{data: make(map[string][]byte)}
}

func (f *fakeDistributedCache) Get(_ context.Context, key string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.data[key]
	if !ok {
		return nil, errors.New("cache: key not found")
	}
	return bytes.Clone(v), nil
}

func (f *fakeDistributedCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	f.mu.Lock()
	f.data[key] = bytes.Clone(value)
	f.mu.Unlock()
	return nil
}

func (f *fakeDistributedCache) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	delete(f.data, key)
	f.mu.Unlock()
	return nil
}

func TestTokenBucketRefillBurstAndPrune(t *testing.T) {
	clock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	store := ratelimit.NewMemoryStore()
	limiter := ratelimit.NewLimiter(store, ratelimit.WithClock(clock.Now))

	policy := ratelimit.Policy{
		Limit:     10,
		Window:    10 * time.Second, // 1 token per second
		Burst:     3,
		Algorithm: ratelimit.AlgorithmTokenBucket,
	}

	ctx := context.Background()

	// Consume full burst of 3 immediately.
	for i := int64(1); i <= 3; i++ {
		d, err := limiter.Allow(ctx, "tenant:acme", policy)
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i, err)
		}
		if !d.Allowed {
			t.Fatalf("expected request %d to be allowed", i)
		}
		if d.Remaining != 3-i {
			t.Fatalf("expected remaining %d, got %d", 3-i, d.Remaining)
		}
	}

	// 4th immediate request must be denied with RetryAfter = 1s.
	denied, err := limiter.Allow(ctx, "tenant:acme", policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if denied.Allowed {
		t.Fatalf("expected 4th request to be denied")
	}
	if denied.RetryAfter != time.Second {
		t.Fatalf("expected RetryAfter=1s, got %v", denied.RetryAfter)
	}

	// Advance 1.5s -> 1.5 tokens refilled -> 1 request allowed, 0 remaining whole tokens.
	clock.Advance(1500 * time.Millisecond)
	allowedAfterRefill, err := limiter.Allow(ctx, "tenant:acme", policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowedAfterRefill.Allowed || allowedAfterRefill.Remaining != 0 {
		t.Fatalf("expected allowed with 0 remaining, got %+v", allowedAfterRefill)
	}

	// Test Prune after expiration window.
	if store.Len() != 1 {
		t.Fatalf("expected 1 active entry before prune, got %d", store.Len())
	}
	clock.Advance(20 * time.Second)
	evicted := store.Prune(clock.Now())
	if evicted != 1 || store.Len() != 0 {
		t.Fatalf("expected 1 entry pruned and 0 remaining, got evicted=%d len=%d", evicted, store.Len())
	}
}

func TestSlidingWindowPreventsBoundaryBurst(t *testing.T) {
	clock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	store := ratelimit.NewMemoryStore()
	limiter := ratelimit.NewLimiter(store, ratelimit.WithClock(clock.Now))

	policy := ratelimit.Policy{
		Limit:     3,
		Window:    time.Minute,
		Algorithm: ratelimit.AlgorithmSlidingWindow,
	}

	ctx := context.Background()

	// t = 0s: 1st request
	d1, err := limiter.Allow(ctx, "tenant:beta", policy)
	if err != nil || !d1.Allowed || d1.Remaining != 2 {
		t.Fatalf("unexpected d1: %+v, err=%v", d1, err)
	}

	// t = 50s: 2nd and 3rd requests (near end of fixed minute)
	clock.Advance(50 * time.Second)
	_, _ = limiter.Allow(ctx, "tenant:beta", policy)
	d3, err := limiter.Allow(ctx, "tenant:beta", policy)
	if err != nil || !d3.Allowed || d3.Remaining != 0 {
		t.Fatalf("unexpected d3: %+v, err=%v", d3, err)
	}

	// t = 55s: 4th request denied; oldest timestamp is at t=0s so RetryAfter must be 5s.
	clock.Advance(5 * time.Second)
	d4, err := limiter.Allow(ctx, "tenant:beta", policy)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if d4.Allowed {
		t.Fatalf("expected sliding window to block 4th request within 60s")
	}
	if d4.RetryAfter != 5*time.Second {
		t.Fatalf("expected RetryAfter=5s, got %v", d4.RetryAfter)
	}

	// t = 61s: t=0s expired, but t=50s (x2) are still inside trailing 60s window!
	// Only 1 request should pass before blocking again (no fixed-window double burst).
	clock.Advance(6 * time.Second)
	d5, err := limiter.Allow(ctx, "tenant:beta", policy)
	if err != nil || !d5.Allowed || d5.Remaining != 0 {
		t.Fatalf("expected exactly 1 slot freed at t=61s, got %+v err=%v", d5, err)
	}
	d6, err := limiter.Allow(ctx, "tenant:beta", policy)
	if err != nil || d6.Allowed {
		t.Fatalf("expected boundary burst to be blocked at t=61s, got %+v err=%v", d6, err)
	}
}

func TestCacheStoreDistributedAdapter(t *testing.T) {
	clock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	kv := newFakeDistributedCache()
	cs, err := ratelimit.NewCacheStore(kv, "rl-test")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	limiter := ratelimit.NewLimiter(cs, ratelimit.WithClock(clock.Now))

	policy := ratelimit.Policy{
		Limit:     2,
		Window:    time.Minute,
		Algorithm: ratelimit.AlgorithmSlidingWindow,
	}

	ctx := context.Background()
	if d, err := limiter.Allow(ctx, "k1", policy); err != nil || !d.Allowed {
		t.Fatalf("expected first allow, got %+v err=%v", d, err)
	}
	if d, err := limiter.Allow(ctx, "k1", policy); err != nil || !d.Allowed {
		t.Fatalf("expected second allow, got %+v err=%v", d, err)
	}
	if d, err := limiter.Allow(ctx, "k1", policy); err != nil || d.Allowed {
		t.Fatalf("expected third denied, got %+v err=%v", d, err)
	}
	if err := limiter.Reset(ctx, "k1"); err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if d, err := limiter.Allow(ctx, "k1", policy); err != nil || !d.Allowed {
		t.Fatalf("expected allow after reset, got %+v err=%v", d, err)
	}
}

func TestDynamicPolicyResolverByPlanAndRFCHeaders(t *testing.T) {
	clock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	limiter := ratelimit.NewLimiter(ratelimit.NewMemoryStore(), ratelimit.WithClock(clock.Now))

	tenantPlans := map[string]string{
		"free_org": "free",
		"pro_org":  "pro",
	}

	resolver := func(ctx context.Context, _ *http.Request) (ratelimit.Policy, error) {
		tid, err := tenant.Require(ctx)
		if err != nil {
			return ratelimit.Policy{}, err
		}
		switch tenantPlans[tid] {
		case "pro":
			return ratelimit.Policy{Limit: 5, Window: time.Minute, Algorithm: ratelimit.AlgorithmSlidingWindow}, nil
		default:
			return ratelimit.Policy{Limit: 2, Window: time.Minute, Algorithm: ratelimit.AlgorithmSlidingWindow}, nil
		}
	}

	mw := ratelimit.Middleware(limiter, ratelimit.KeyByTenant, resolver, ratelimit.WithMiddlewareClock(clock.Now))
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	sendForTenant := func(tid string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v1/items", nil)
		req = req.WithContext(tenant.MustWithTenant(req.Context(), tid))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Free tenant: limit 2/min.
	r1 := sendForTenant("free_org")
	if r1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r1.Code)
	}
	if r1.Header().Get("RateLimit-Limit") != "2" || r1.Header().Get("RateLimit-Remaining") != "1" || r1.Header().Get("RateLimit-Reset") != "60" {
		t.Fatalf("unexpected RateLimit headers on r1: %v", r1.Header())
	}

	r2 := sendForTenant("free_org")
	if r2.Code != http.StatusOK || r2.Header().Get("RateLimit-Remaining") != "0" {
		t.Fatalf("expected 200 with 0 remaining, got %d headers=%v", r2.Code, r2.Header())
	}

	// 3rd request for free_org -> 429 Too Many Requests + Retry-After + structured JSON.
	r3 := sendForTenant("free_org")
	if r3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", r3.Code)
	}
	if r3.Header().Get("Retry-After") != "60" {
		t.Fatalf("expected Retry-After=60, got %q", r3.Header().Get("Retry-After"))
	}
	var errResp struct {
		Error struct {
			Code              string `json:"code"`
			Limit             int64  `json:"limit"`
			Remaining         int64  `json:"remaining"`
			RetryAfterSeconds int64  `json:"retry_after_seconds"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r3.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("invalid 429 json: %v", err)
	}
	if errResp.Error.Code != "rate_limit_exceeded" || errResp.Error.Limit != 2 || errResp.Error.RetryAfterSeconds != 60 {
		t.Fatalf("unexpected 429 body: %+v", errResp)
	}

	// Pro tenant has independent quota of 5/min and is unaffected by free_org exhaustion.
	for i := 0; i < 5; i++ {
		rp := sendForTenant("pro_org")
		if rp.Code != http.StatusOK {
			t.Fatalf("expected pro_org request %d to succeed, got %d", i+1, rp.Code)
		}
		if rp.Header().Get("RateLimit-Limit") != "5" {
			t.Fatalf("expected pro limit 5, got %q", rp.Header().Get("RateLimit-Limit"))
		}
	}
	rpBlocked := sendForTenant("pro_org")
	if rpBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 6th pro_org request to return 429, got %d", rpBlocked.Code)
	}
}

func TestTrustedProxiesAntiSpoofingAndKeyExtractors(t *testing.T) {
	trusted, err := ratelimit.ParseTrustedProxies("10.0.0.0/8", "127.0.0.1")
	if err != nil {
		t.Fatalf("failed to parse trusted proxies: %v", err)
	}

	// Case 1: Untrusted direct peer tries to spoof X-Forwarded-For -> must ignore XFF!
	spoofReq := httptest.NewRequest(http.MethodGet, "/login", nil)
	spoofReq.RemoteAddr = "198.51.100.44:54321"
	spoofReq.Header.Set("X-Forwarded-For", "203.0.113.1")

	keyIP := ratelimit.KeyByIP(trusted)
	k1, err := keyIP(spoofReq)
	if err != nil || k1 != "ip:198.51.100.44" {
		t.Fatalf("expected spoofed XFF to be ignored (ip:198.51.100.44), got %q err=%v", k1, err)
	}

	// Case 2: Trusted proxy forwards chain "attackerSpoof, realClient, edgeProxy" -> picks realClient (right-most untrusted).
	proxiedReq := httptest.NewRequest(http.MethodGet, "/login", nil)
	proxiedReq.RemoteAddr = "10.1.2.3:443"
	proxiedReq.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.99, 10.9.8.7")

	k2, err := keyIP(proxiedReq)
	if err != nil || k2 != "ip:203.0.113.99" {
		t.Fatalf("expected real client ip:203.0.113.99, got %q err=%v", k2, err)
	}

	// Case 3: KeyByActor, KeyByAPIKey, KeyByTenantAndRoute.
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_77", Type: identity.TypeUser})

	authedReq := httptest.NewRequest(http.MethodPost, "/v1/messages", nil).WithContext(ctx)
	authedReq.Header.Set("X-API-Key", "pk_live_abc")

	actorKey, err := ratelimit.KeyByActor(authedReq)
	if err != nil || actorKey != "tenant:acme:actor:usr_77" {
		t.Fatalf("unexpected actor key: %q err=%v", actorKey, err)
	}

	apiKey, err := ratelimit.KeyByAPIKey("")(authedReq)
	if err != nil || apiKey != "tenant:acme:apikey:pk_live_abc" {
		t.Fatalf("unexpected api key: %q err=%v", apiKey, err)
	}

	routeKey, err := ratelimit.KeyByTenantAndRoute(authedReq)
	if err != nil || routeKey != "tenant:acme:route:POST:/v1/messages" {
		t.Fatalf("unexpected route key: %q err=%v", routeKey, err)
	}
}

func TestIdempotencyMiddlewareReplayConflictMismatchAndTenantIsolation(t *testing.T) {
	clock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	store := ratelimit.NewMemoryIdempotencyStore()
	mw := ratelimit.IdempotencyMiddleware(store, ratelimit.WithIdempotencyClock(clock.Now))

	var executions atomic.Int32
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := executions.Add(1)
		raw, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Execution-Count", fmt.Sprintf("%d", n))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"order_id":"ord_%d","echo":%s}`, n, string(raw))
	}))

	// 1. Initial POST executes handler once and returns 201 Created.
	req1 := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(`{"amount":1500}`))
	req1 = req1.WithContext(tenant.MustWithTenant(req1.Context(), "tenant_a"))
	req1.Header.Set("Idempotency-Key", "idem-order-1")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec1.Code, rec1.Body.String())
	}
	if rec1.Header().Get("Idempotent-Replayed") != "" {
		t.Fatalf("first response must not be marked replayed")
	}

	// 2. Exact retry with same tenant + key + method + path + payload -> replays response without executing handler!
	req2 := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(`{"amount":1500}`))
	req2 = req2.WithContext(tenant.MustWithTenant(req2.Context(), "tenant_a"))
	req2.Header.Set("Idempotency-Key", "idem-order-1")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected replayed 201, got %d", rec2.Code)
	}
	if rec2.Body.String() != rec1.Body.String() {
		t.Fatalf("replayed body mismatch: got %s want %s", rec2.Body.String(), rec1.Body.String())
	}
	if rec2.Header().Get("X-Execution-Count") != "1" || rec2.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("expected replayed headers, got %v", rec2.Header())
	}
	if executions.Load() != 1 {
		t.Fatalf("expected handler execution count 1, got %d", executions.Load())
	}

	// 3. Reusing same Idempotency-Key with different payload -> 422 Unprocessable Entity.
	reqMismatch := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(`{"amount":9999}`))
	reqMismatch = reqMismatch.WithContext(tenant.MustWithTenant(reqMismatch.Context(), "tenant_a"))
	reqMismatch.Header.Set("Idempotency-Key", "idem-order-1")
	recMismatch := httptest.NewRecorder()
	handler.ServeHTTP(recMismatch, reqMismatch)

	if recMismatch.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on payload mismatch, got %d body=%s", recMismatch.Code, recMismatch.Body.String())
	}

	// 4. Different tenant using the SAME Idempotency-Key is completely isolated -> executes normally!
	reqOtherTenant := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(`{"amount":9999}`))
	reqOtherTenant = reqOtherTenant.WithContext(tenant.MustWithTenant(reqOtherTenant.Context(), "tenant_b"))
	reqOtherTenant.Header.Set("Idempotency-Key", "idem-order-1")
	recOtherTenant := httptest.NewRecorder()
	handler.ServeHTTP(recOtherTenant, reqOtherTenant)

	if recOtherTenant.Code != http.StatusCreated || executions.Load() != 2 {
		t.Fatalf("expected tenant_b to execute independently (201, count=2), got code=%d count=%d", recOtherTenant.Code, executions.Load())
	}

	// 5. Missing tenant fail-closed check.
	reqNoTenant := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(`{"amount":100}`))
	reqNoTenant.Header.Set("Idempotency-Key", "idem-no-tenant")
	recNoTenant := httptest.NewRecorder()
	handler.ServeHTTP(recNoTenant, reqNoTenant)
	if recNoTenant.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when tenant missing from context, got %d", recNoTenant.Code)
	}
}

func TestIdempotencyInFlightConflict409AndConcurrencyRace(t *testing.T) {
	store := ratelimit.NewMemoryIdempotencyStore()
	mw := ratelimit.IdempotencyMiddleware(store)

	started := make(chan struct{})
	release := make(chan struct{})
	var firstEntered atomic.Bool

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if firstEntered.CompareAndSwap(false, true) {
			close(started)
			<-release
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"status":"created"}`))
	}))

	var wg sync.WaitGroup
	wg.Add(1)
	recPrimary := httptest.NewRecorder()
	go func() {
		defer wg.Done()
		req := httptest.NewRequest(http.MethodPost, "/v1/charges", strings.NewReader(`{"cents":500}`))
		req = req.WithContext(tenant.MustWithTenant(req.Context(), "acme"))
		req.Header.Set("Idempotency-Key", "concurrent-key-1")
		handler.ServeHTTP(recPrimary, req)
	}()

	// Wait until primary request holds the in-flight reservation.
	<-started

	// Fire 10 concurrent duplicate requests while primary is in-flight -> all must return 409 Conflict safely under -race.
	var conflictWG sync.WaitGroup
	for i := 0; i < 10; i++ {
		conflictWG.Add(1)
		go func() {
			defer conflictWG.Done()
			req := httptest.NewRequest(http.MethodPost, "/v1/charges", strings.NewReader(`{"cents":500}`))
			req = req.WithContext(tenant.MustWithTenant(req.Context(), "acme"))
			req.Header.Set("Idempotency-Key", "concurrent-key-1")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusConflict {
				t.Errorf("expected 409 Conflict while in-flight, got %d", rec.Code)
			}
		}()
	}
	conflictWG.Wait()

	// Release primary and verify completion + subsequent replay.
	close(release)
	wg.Wait()

	if recPrimary.Code != http.StatusCreated {
		t.Fatalf("expected primary to finish 201, got %d", recPrimary.Code)
	}

	reqReplay := httptest.NewRequest(http.MethodPost, "/v1/charges", strings.NewReader(`{"cents":500}`))
	reqReplay = reqReplay.WithContext(tenant.MustWithTenant(reqReplay.Context(), "acme"))
	reqReplay.Header.Set("Idempotency-Key", "concurrent-key-1")
	recReplay := httptest.NewRecorder()
	handler.ServeHTTP(recReplay, reqReplay)
	if recReplay.Code != http.StatusCreated || recReplay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("expected replay after in-flight finished, got code=%d headers=%v", recReplay.Code, recReplay.Header())
	}
}

func TestTurnstileVerifierMiddlewareAndSecretRedaction(t *testing.T) {
	const superSecret = "0x4AAAAAA_SUPER_SECRET_TURNSTILE_KEY_999"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.FormValue("secret") != superSecret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.FormValue("response") {
		case "valid-token":
			_ = json.NewEncoder(w).Encode(ratelimit.TurnstileResponse{
				Success:  true,
				Hostname: "app.promovaweb.com",
				Action:   "login",
			})
		case "echo-secret-error":
			// Simulate upstream accidentally echoing secret in error code to verify scrubbing!
			_ = json.NewEncoder(w).Encode(ratelimit.TurnstileResponse{
				Success:    false,
				ErrorCodes: []string{"invalid-input-secret:" + superSecret},
			})
		default:
			_ = json.NewEncoder(w).Encode(ratelimit.TurnstileResponse{
				Success:    false,
				ErrorCodes: []string{"invalid-input-response"},
			})
		}
	}))
	defer ts.Close()

	verifier, err := ratelimit.NewTurnstileVerifier(superSecret)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	verifier.Endpoint = ts.URL
	verifier.ExpectedHostname = "app.promovaweb.com"
	verifier.ExpectedAction = "login"

	// Ensure String(), GoString(), and JSON serialization never leak SecretKey.
	if strings.Contains(verifier.String(), superSecret) || strings.Contains(fmt.Sprintf("%#v", *verifier), superSecret) {
		t.Fatalf("SecretKey leaked in verifier string formatting!")
	}
	marshaledVerifier, _ := json.Marshal(verifier)
	if strings.Contains(string(marshaledVerifier), superSecret) {
		t.Fatalf("SecretKey leaked in JSON marshal: %s", string(marshaledVerifier))
	}

	// Verify secret redaction in error messages (both upstream body and network URL errors).
	_, err = verifier.Verify(context.Background(), "echo-secret-error", "203.0.113.10")
	if err == nil {
		t.Fatalf("expected error on rejected token")
	}
	if strings.Contains(err.Error(), superSecret) {
		t.Fatalf("SecretKey leaked in Verify error: %v", err)
	}

	badVerifier, _ := ratelimit.NewTurnstileVerifier(superSecret)
	badVerifier.Endpoint = "http://127.0.0.1:1/turnstile?leak=" + superSecret
	_, netErr := badVerifier.Verify(context.Background(), "valid-token", "")
	if netErr == nil || strings.Contains(netErr.Error(), superSecret) {
		t.Fatalf("SecretKey leaked in network error: %v", netErr)
	}

	// Test RequireTurnstile middleware with JSON body extraction while preserving body for downstream handler.
	mw := ratelimit.RequireTurnstile(verifier, nil)
	protected := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}))

	// Missing token -> 400.
	reqMissing := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"a@b.com"}`))
	reqMissing.Header.Set("Content-Type", "application/json")
	recMissing := httptest.NewRecorder()
	protected.ServeHTTP(recMissing, reqMissing)
	if recMissing.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when token missing, got %d", recMissing.Code)
	}

	// Invalid token -> 403.
	reqInvalid := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"a@b.com","cf-turnstile-response":"bad-token"}`))
	reqInvalid.Header.Set("Content-Type", "application/json")
	recInvalid := httptest.NewRecorder()
	protected.ServeHTTP(recInvalid, reqInvalid)
	if recInvalid.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when token rejected, got %d", recInvalid.Code)
	}

	// Valid token in JSON body -> 200 and downstream handler reads intact body.
	payload := `{"email":"a@b.com","cf-turnstile-response":"valid-token"}`
	reqValid := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(payload))
	reqValid.Header.Set("Content-Type", "application/json")
	recValid := httptest.NewRecorder()
	protected.ServeHTTP(recValid, reqValid)
	if recValid.Code != http.StatusOK || recValid.Body.String() != payload {
		t.Fatalf("expected 200 with intact body, got code=%d body=%s", recValid.Code, recValid.Body.String())
	}
}

func TestLimiterHighConcurrencyRace(t *testing.T) {
	limiter := ratelimit.NewLimiter(ratelimit.NewMemoryStore())
	policy := ratelimit.Policy{
		Limit:     50,
		Window:    time.Minute,
		Algorithm: ratelimit.AlgorithmTokenBucket,
	}

	var allowedCount atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := limiter.Allow(context.Background(), "tenant:race", policy)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if d.Allowed {
				allowedCount.Add(1)
			}
		}()
	}
	wg.Wait()

	if allowedCount.Load() != 50 {
		t.Fatalf("expected exactly 50 requests allowed under concurrency, got %d", allowedCount.Load())
	}
}

func TestEdgeCasesValidationOptionsAndErrorPaths(t *testing.T) {
	// Policy validation errors.
	invalidPolicies := []ratelimit.Policy{
		{Limit: 0, Window: time.Minute},
		{Limit: 10, Window: 0},
		{Limit: 10, Window: time.Minute, Burst: -1},
		{Limit: 10, Window: time.Minute, Algorithm: "unknown"},
	}
	store := ratelimit.NewMemoryStore()
	for i, p := range invalidPolicies {
		if err := p.Validate(); !errors.Is(err, ratelimit.ErrInvalidPolicy) {
			t.Fatalf("case %d: expected ErrInvalidPolicy, got %v", i, err)
		}
		if _, err := store.Allow(context.Background(), "k", p, 1, time.Now()); !errors.Is(err, ratelimit.ErrInvalidPolicy) {
			t.Fatalf("case %d: expected store ErrInvalidPolicy, got %v", i, err)
		}
	}

	// Empty key and canceled context on MemoryStore & CacheStore.
	if _, err := store.Allow(context.Background(), "  ", ratelimit.Policy{Limit: 1, Window: time.Second}, 1, time.Now()); !errors.Is(err, ratelimit.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
	if err := store.Reset(context.Background(), ""); !errors.Is(err, ratelimit.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey on Reset, got %v", err)
	}
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Allow(canceledCtx, "k", ratelimit.Policy{Limit: 1, Window: time.Second}, 1, time.Now()); err == nil {
		t.Fatalf("expected context canceled error")
	}

	if _, err := ratelimit.NewCacheStore(nil, ""); !errors.Is(err, ratelimit.ErrNilStore) {
		t.Fatalf("expected ErrNilStore, got %v", err)
	}
	cs, _ := ratelimit.NewCacheStore(newFakeDistributedCache(), "")
	tbPol := ratelimit.Policy{Limit: 2, Window: time.Minute, Burst: 2, Algorithm: ratelimit.AlgorithmTokenBucket}
	if d, err := cs.Allow(context.Background(), "tb-key", tbPol, 2, time.Now()); err != nil || !d.Allowed {
		t.Fatalf("expected CacheStore token bucket allow, got %+v err=%v", d, err)
	}
	if d, err := cs.Allow(context.Background(), "tb-key", tbPol, 1, time.Now()); err != nil || d.Allowed {
		t.Fatalf("expected CacheStore token bucket deny, got %+v err=%v", d, err)
	}

	// Default NewLimiter(nil), Store(), StaticPolicy, ComposeKeys, Bearer API key, X-Real-IP, IPv6 trusted proxies.
	lim := ratelimit.NewLimiter(nil)
	if lim.Store() == nil {
		t.Fatalf("expected non-nil default store")
	}
	if err := lim.Reset(context.Background(), "nonexistent"); err != nil {
		t.Fatalf("unexpected reset error: %v", err)
	}

	if _, err := ratelimit.ParseTrustedProxies("not-an-ip"); err == nil {
		t.Fatalf("expected error on invalid IP")
	}
	if _, err := ratelimit.ParseTrustedProxies("10.0.0.0/99"); err == nil {
		t.Fatalf("expected error on invalid CIDR")
	}
	v6Trusted, err := ratelimit.ParseTrustedProxies("::1", "2001:db8::/32")
	if err != nil || len(v6Trusted) != 2 {
		t.Fatalf("expected valid IPv6 trusted proxies, got %v err=%v", v6Trusted, err)
	}

	xriReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	xriReq.RemoteAddr = "[::1]:8080"
	xriReq.Header.Set("X-Real-IP", "203.0.113.77")
	ip, err := ratelimit.ClientIP(xriReq, v6Trusted)
	if err != nil || ip != "203.0.113.77" {
		t.Fatalf("expected X-Real-IP 203.0.113.77, got %q err=%v", ip, err)
	}

	bearerKeyFn := ratelimit.KeyByAPIKey("Authorization")
	bearerReq := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	bearerReq.Header.Set("Authorization", "Bearer tok_secret_123")
	bk, err := bearerKeyFn(bearerReq)
	if err != nil || bk != "apikey:tok_secret_123" {
		t.Fatalf("expected bearer token extraction, got %q err=%v", bk, err)
	}

	composed := ratelimit.ComposeKeys(ratelimit.KeyByIP(nil), bearerKeyFn)
	bearerReq.RemoteAddr = "192.0.2.10:1234"
	ck, err := composed(bearerReq)
	if err != nil || ck != "ip:192.0.2.10|apikey:tok_secret_123" {
		t.Fatalf("unexpected composed key: %q err=%v", ck, err)
	}

	// StaticPolicy + Middleware missing key error classification (401 on missing API key).
	staticMW := ratelimit.Middleware(lim, ratelimit.KeyByAPIKey("X-API-Key"), ratelimit.StaticPolicy(tbPol))
	unauthRec := httptest.NewRecorder()
	staticMW(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/v1/data", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when X-API-Key missing, got %d", unauthRec.Code)
	}

	// Idempotency options: GET bypass, requireHeader, maxBodyBytes (413), 5xx release (not cached), Prune.
	idemClock := newFakeClock(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	idemStore := ratelimit.NewMemoryIdempotencyStore()
	failOnce := true
	idemMW := ratelimit.IdempotencyMiddleware(
		idemStore,
		ratelimit.WithIdempotencyHeader("X-Idempotency-Key"),
		ratelimit.WithIdempotencyTTL(10*time.Minute),
		ratelimit.WithInFlightTTL(time.Minute),
		ratelimit.WithMaxIdempotencyBodyBytes(32),
		ratelimit.WithRequireTenant(false),
		ratelimit.WithRequireIdempotencyKey(true),
		ratelimit.WithCacheServerErrors(false),
		ratelimit.WithIdempotencyClock(idemClock.Now),
	)
	idemHandler := idemMW(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if failOnce {
			failOnce = false
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"retry":true}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"saved":true}`))
	}))

	// GET bypasses requireHeader.
	recGet := httptest.NewRecorder()
	idemHandler.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/items", nil))
	if recGet.Code != http.StatusServiceUnavailable { // executed handler
		t.Fatalf("expected GET to bypass idempotency check, got %d", recGet.Code)
	}
	failOnce = true

	// POST without required header -> 400.
	recNoHdr := httptest.NewRecorder()
	idemHandler.ServeHTTP(recNoHdr, httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{}`)))
	if recNoHdr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when required idempotency header missing, got %d", recNoHdr.Code)
	}

	// POST exceeding maxBodyBytes -> 413.
	recTooLarge := httptest.NewRecorder()
	reqLarge := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(strings.Repeat("x", 64)))
	reqLarge.Header.Set("X-Idempotency-Key", "k-large")
	idemHandler.ServeHTTP(recTooLarge, reqLarge)
	if recTooLarge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 on oversized body, got %d", recTooLarge.Code)
	}

	// POST returning 503 releases lock so immediate retry succeeds with 200.
	req503 := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"a":1}`))
	req503.Header.Set("X-Idempotency-Key", "k-transient")
	rec503 := httptest.NewRecorder()
	idemHandler.ServeHTTP(rec503, req503)
	if rec503.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on first attempt, got %d", rec503.Code)
	}

	reqRetryOK := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"a":1}`))
	reqRetryOK.Header.Set("X-Idempotency-Key", "k-transient")
	recRetryOK := httptest.NewRecorder()
	idemHandler.ServeHTTP(recRetryOK, reqRetryOK)
	if recRetryOK.Code != http.StatusOK || recRetryOK.Header().Get("Idempotent-Replayed") != "" {
		t.Fatalf("expected fresh 200 execution after transient 503, got %d headers=%v", recRetryOK.Code, recRetryOK.Header())
	}

	idemClock.Advance(15 * time.Minute)
	if evicted := idemStore.Prune(idemClock.Now()); evicted != 1 {
		t.Fatalf("expected 1 idempotency record pruned, got %d", evicted)
	}

	// Turnstile form-urlencoded + header extractors + empty secret check.
	if _, err := ratelimit.NewTurnstileVerifier("  "); !errors.Is(err, ratelimit.ErrMissingTurnstileSecret) {
		t.Fatalf("expected ErrMissingTurnstileSecret, got %v", err)
	}
	formReq := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader("name=Ana&cf-turnstile-response=tok_form_1"))
	formReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ftok, err := ratelimit.DefaultTurnstileTokenExtractor(formReq)
	if err != nil || ftok != "tok_form_1" {
		t.Fatalf("expected form token extraction tok_form_1, got %q err=%v", ftok, err)
	}
	hdrExtractor := ratelimit.TurnstileTokenFromHeader("CF-Turnstile-Response")
	hdrReq := httptest.NewRequest(http.MethodPost, "/contact", nil)
	hdrReq.Header.Set("CF-Turnstile-Response", "tok_hdr_1")
	htok, err := hdrExtractor(hdrReq)
	if err != nil || htok != "tok_hdr_1" {
		t.Fatalf("expected header token extraction tok_hdr_1, got %q err=%v", htok, err)
	}
}


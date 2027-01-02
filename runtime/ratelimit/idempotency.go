package ratelimit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// DefaultIdempotencyHeader is the HTTP header carrying the caller's idempotency token.
	DefaultIdempotencyHeader = "Idempotency-Key"

	// HeaderIdempotentReplayed is set to "true" when a cached response is replayed.
	HeaderIdempotentReplayed = "Idempotent-Replayed"

	// DefaultIdempotencyTTL is the default retention window for completed idempotency records.
	DefaultIdempotencyTTL = 24 * time.Hour

	// DefaultMaxIdempotencyBodyBytes caps the buffered request/response body size (4 MiB).
	DefaultMaxIdempotencyBodyBytes = 4 << 20

	// MaxIdempotencyKeyLength caps the length of the Idempotency-Key header value.
	MaxIdempotencyKeyLength = 256
)

var (
	// ErrIdempotencyInFlight indicates an identical request with the same key is currently executing.
	ErrIdempotencyInFlight = errors.New("ratelimit: idempotency key is currently in flight")

	// ErrIdempotencyMismatch indicates an existing Idempotency-Key was reused with a different method, path, or body hash.
	ErrIdempotencyMismatch = errors.New("ratelimit: idempotency key reused with different request fingerprint")
)

// IdempotencyStatus tracks whether an idempotency record is still executing or completed.
type IdempotencyStatus string

const (
	// IdempotencyStatusInFlight marks a request currently being processed.
	IdempotencyStatusInFlight IdempotencyStatus = "in_flight"

	// IdempotencyStatusCompleted marks a request whose HTTP response has been captured for replay.
	IdempotencyStatusCompleted IdempotencyStatus = "completed"
)

// IdempotencyRecord stores the request fingerprint and captured HTTP response for an Idempotency-Key.
type IdempotencyRecord struct {
	Key        string            `json:"key"`
	TenantID   string            `json:"tenant_id"`
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	BodyHash   string            `json:"body_hash"`
	Status     IdempotencyStatus `json:"status"`
	StatusCode int               `json:"status_code,omitempty"`
	Headers    http.Header       `json:"headers,omitempty"`
	Body       []byte            `json:"body,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	ExpiresAt  time.Time         `json:"expires_at"`
}

// Clone returns a deep copy of the IdempotencyRecord so callers cannot mutate store state.
func (r IdempotencyRecord) Clone() IdempotencyRecord {
	cp := r
	if r.Headers != nil {
		cp.Headers = r.Headers.Clone()
	}
	if r.Body != nil {
		cp.Body = bytes.Clone(r.Body)
	}
	return cp
}

// IdempotencyStore coordinates atomic reservation, completion, and cleanup of idempotency keys.
type IdempotencyStore interface {
	// Reserve attempts to claim rec.Key for (rec.TenantID, rec.Method, rec.Path, rec.BodyHash).
	// If no active record exists, Reserve saves rec as IdempotencyStatusInFlight and returns (rec, true, nil).
	// If an active record exists with a different Method, Path, or BodyHash, it returns ErrIdempotencyMismatch.
	// If an active record exists with the same fingerprint and status in_flight, it returns ErrIdempotencyInFlight.
	// If an active record exists with the same fingerprint and status completed, it returns (existing, false, nil).
	Reserve(ctx context.Context, rec IdempotencyRecord, ttl time.Duration, now time.Time) (IdempotencyRecord, bool, error)

	// Complete stores the captured HTTP response for a previously reserved key.
	Complete(ctx context.Context, rec IdempotencyRecord, ttl time.Duration, now time.Time) error

	// Release deletes an in-flight reservation (for example on panic or transient 5xx when configured not to cache failures).
	Release(ctx context.Context, tenantID, key string) error
}

// MemoryIdempotencyStore is a thread-safe in-memory IdempotencyStore with TTL expiration.
type MemoryIdempotencyStore struct {
	mu      sync.Mutex
	records map[string]IdempotencyRecord
}

// NewMemoryIdempotencyStore creates a thread-safe in-memory IdempotencyStore.
func NewMemoryIdempotencyStore() *MemoryIdempotencyStore {
	return &MemoryIdempotencyStore{
		records: make(map[string]IdempotencyRecord),
	}
}

func idempotencyCompositeKey(tenantID, key string) string {
	return tenantID + "\x00" + key
}

// Reserve atomically claims an idempotency key or returns the existing state/conflict.
func (s *MemoryIdempotencyStore) Reserve(ctx context.Context, rec IdempotencyRecord, ttl time.Duration, now time.Time) (IdempotencyRecord, bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return IdempotencyRecord{}, false, err
		}
	}
	if strings.TrimSpace(rec.Key) == "" {
		return IdempotencyRecord{}, false, ErrInvalidKey
	}
	if ttl <= 0 {
		ttl = DefaultIdempotencyTTL
	}
	now = now.UTC()
	ck := idempotencyCompositeKey(rec.TenantID, rec.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.records[ck]; ok && now.Before(existing.ExpiresAt) {
		if existing.Method != rec.Method || existing.Path != rec.Path || existing.BodyHash != rec.BodyHash {
			return IdempotencyRecord{}, false, ErrIdempotencyMismatch
		}
		if existing.Status == IdempotencyStatusInFlight {
			return IdempotencyRecord{}, false, ErrIdempotencyInFlight
		}
		return existing.Clone(), false, nil
	}

	stored := rec.Clone()
	stored.Status = IdempotencyStatusInFlight
	stored.CreatedAt = now
	stored.ExpiresAt = now.Add(ttl)
	s.records[ck] = stored
	return stored.Clone(), true, nil
}

// Complete persists the completed HTTP response under (rec.TenantID, rec.Key).
func (s *MemoryIdempotencyStore) Complete(ctx context.Context, rec IdempotencyRecord, ttl time.Duration, now time.Time) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(rec.Key) == "" {
		return ErrInvalidKey
	}
	if ttl <= 0 {
		ttl = DefaultIdempotencyTTL
	}
	now = now.UTC()
	ck := idempotencyCompositeKey(rec.TenantID, rec.Key)

	s.mu.Lock()
	stored := rec.Clone()
	stored.Status = IdempotencyStatusCompleted
	if stored.CreatedAt.IsZero() {
		stored.CreatedAt = now
	}
	stored.ExpiresAt = now.Add(ttl)
	s.records[ck] = stored
	s.mu.Unlock()
	return nil
}

// Release deletes an idempotency record for (tenantID, key).
func (s *MemoryIdempotencyStore) Release(ctx context.Context, tenantID, key string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	ck := idempotencyCompositeKey(tenantID, key)
	s.mu.Lock()
	delete(s.records, ck)
	s.mu.Unlock()
	return nil
}

// Prune removes expired idempotency records at or before now, returning the evicted count.
func (s *MemoryIdempotencyStore) Prune(now time.Time) int {
	now = now.UTC()
	removed := 0
	s.mu.Lock()
	for k, rec := range s.records {
		if !now.Before(rec.ExpiresAt) {
			delete(s.records, k)
			removed++
		}
	}
	s.mu.Unlock()
	return removed
}

// IdempotencyOption configures IdempotencyMiddleware.
type IdempotencyOption func(*idempotencyConfig)

type idempotencyConfig struct {
	headerName    string
	ttl           time.Duration
	inFlightTTL   time.Duration
	maxBodyBytes  int64
	requireTenant bool
	requireHeader bool
	cache5xx      bool
	clock         func() time.Time
}

// WithIdempotencyHeader customizes the idempotency header name (defaults to "Idempotency-Key").
func WithIdempotencyHeader(header string) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		if h := strings.TrimSpace(header); h != "" {
			cfg.headerName = h
		}
	}
}

// WithIdempotencyTTL sets the retention duration for completed responses (defaults to 24h).
func WithIdempotencyTTL(ttl time.Duration) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		if ttl > 0 {
			cfg.ttl = ttl
		}
	}
}

// WithInFlightTTL sets the lease duration for in-flight locks (defaults to 2 minutes).
func WithInFlightTTL(ttl time.Duration) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		if ttl > 0 {
			cfg.inFlightTTL = ttl
		}
	}
}

// WithMaxIdempotencyBodyBytes sets the maximum request body size read for SHA-256 hashing.
func WithMaxIdempotencyBodyBytes(maxBytes int64) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		if maxBytes > 0 {
			cfg.maxBodyBytes = maxBytes
		}
	}
}

// WithRequireTenant controls whether requests carrying Idempotency-Key must have a
// valid tenant in context (defaults to true for fail-closed multi-tenant isolation).
func WithRequireTenant(required bool) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		cfg.requireTenant = required
	}
}

// WithRequireIdempotencyKey rejects POST/PUT/PATCH requests that omit the Idempotency-Key header.
func WithRequireIdempotencyKey(required bool) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		cfg.requireHeader = required
	}
}

// WithCacheServerErrors controls whether 5xx responses are stored and replayed
// (defaults to false so transient server failures release the lock for safe retries).
func WithCacheServerErrors(cache5xx bool) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		cfg.cache5xx = cache5xx
	}
}

// WithIdempotencyClock overrides the clock used by IdempotencyMiddleware.
func WithIdempotencyClock(clock func() time.Time) IdempotencyOption {
	return func(cfg *idempotencyConfig) {
		if clock != nil {
			cfg.clock = clock
		}
	}
}

// IdempotencyMiddleware intercepts POST, PUT, and PATCH requests carrying an
// Idempotency-Key header, isolating records by (TenantID, Method, Path, SHA-256(body)).
// Concurrent requests with the same key receive 409 Conflict; reuse of a key
// with a different payload/method/path receives 422 Unprocessable Entity;
// safe retries receive the exact status, headers, and body of the original execution.
func IdempotencyMiddleware(store IdempotencyStore, opts ...IdempotencyOption) func(http.Handler) http.Handler {
	cfg := idempotencyConfig{
		headerName:    DefaultIdempotencyHeader,
		ttl:           DefaultIdempotencyTTL,
		inFlightTTL:   2 * time.Minute,
		maxBodyBytes:  DefaultMaxIdempotencyBodyBytes,
		requireTenant: true,
		requireHeader: false,
		cache5xx:      false,
		clock:         time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if store == nil {
				writeJSONError(w, http.StatusInternalServerError, "idempotency_misconfigured", "idempotency store is nil")
				return
			}

			if !isMutatingIdempotentMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			idemKey := strings.TrimSpace(r.Header.Get(cfg.headerName))
			if idemKey == "" {
				if cfg.requireHeader {
					writeJSONError(w, http.StatusBadRequest, "missing_idempotency_key", cfg.headerName+" header is required")
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			if len(idemKey) > MaxIdempotencyKeyLength {
				writeJSONError(w, http.StatusBadRequest, "invalid_idempotency_key", "idempotency key exceeds maximum length")
				return
			}

			tenantID := "_global"
			if tid, ok := tenant.FromContext(r.Context()); ok {
				tenantID = tid
			} else if cfg.requireTenant {
				writeJSONError(w, http.StatusBadRequest, "missing_or_invalid_tenant", tenant.ErrMissingTenant.Error())
				return
			}

			bodyBytes, ok := readBoundedBody(w, r, cfg.maxBodyBytes)
			if !ok {
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

			sum := sha256.Sum256(bodyBytes)
			bodyHash := hex.EncodeToString(sum[:])
			reqPath := requestCanonicalPath(r)
			now := cfg.clock().UTC()

			candidate := IdempotencyRecord{
				Key:      idemKey,
				TenantID: tenantID,
				Method:   r.Method,
				Path:     reqPath,
				BodyHash: bodyHash,
			}

			existing, reserved, err := store.Reserve(r.Context(), candidate, cfg.inFlightTTL, now)
			if err != nil {
				if errors.Is(err, ErrIdempotencyInFlight) {
					writeJSONError(w, http.StatusConflict, "idempotency_key_in_flight", "a request with the same Idempotency-Key is currently being processed")
					return
				}
				if errors.Is(err, ErrIdempotencyMismatch) {
					writeJSONError(w, http.StatusUnprocessableEntity, "idempotency_key_payload_mismatch", "Idempotency-Key has already been used with a different request method, path, or payload")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "idempotency_store_error", "failed to reserve idempotency key")
				return
			}

			if !reserved {
				replayIdempotentResponse(w, existing)
				return
			}

			recWriter := newResponseRecorder(w)
			completedNormally := false
			defer func() {
				if !completedNormally {
					_ = store.Release(context.WithoutCancel(r.Context()), tenantID, idemKey)
				}
			}()

			next.ServeHTTP(recWriter, r)
			completedNormally = true

			statusCode := recWriter.statusCode
			if statusCode == 0 {
				statusCode = http.StatusOK
			}

			if statusCode >= 500 && !cfg.cache5xx {
				_ = store.Release(r.Context(), tenantID, idemKey)
				recWriter.flushToUnderlying()
				return
			}

			finalRecord := IdempotencyRecord{
				Key:        idemKey,
				TenantID:   tenantID,
				Method:     r.Method,
				Path:       reqPath,
				BodyHash:   bodyHash,
				Status:     IdempotencyStatusCompleted,
				StatusCode: statusCode,
				Headers:    recWriter.capturedHeaders(),
				Body:       recWriter.body.Bytes(),
				CreatedAt:  now,
			}
			_ = store.Complete(r.Context(), finalRecord, cfg.ttl, cfg.clock().UTC())
			recWriter.flushToUnderlying()
		})
	}
}

func isMutatingIdempotentMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	default:
		return false
	}
}

func requestCanonicalPath(r *http.Request) string {
	if r == nil || r.URL == nil {
		return "/"
	}
	if r.URL.RawQuery != "" {
		return r.URL.Path + "?" + r.URL.RawQuery
	}
	if r.URL.Path == "" {
		return "/"
	}
	return r.URL.Path
}

func readBoundedBody(w http.ResponseWriter, r *http.Request, maxBytes int64) ([]byte, bool) {
	if r.Body == nil {
		return nil, true
	}
	defer r.Body.Close()

	limited := io.LimitReader(r.Body, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "failed to read request body")
		return nil, false
	}
	if int64(len(data)) > maxBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "request_body_too_large", "request body exceeds maximum idempotency buffer size")
		return nil, false
	}
	return data, true
}

func replayIdempotentResponse(w http.ResponseWriter, rec IdempotencyRecord) {
	for k, vals := range rec.Headers {
		w.Header().Del(k)
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.Header().Set(HeaderIdempotentReplayed, "true")
	code := rec.StatusCode
	if code == 0 {
		code = http.StatusOK
	}
	w.WriteHeader(code)
	if len(rec.Body) > 0 {
		_, _ = w.Write(rec.Body)
	}
}

type responseRecorder struct {
	underlying  http.ResponseWriter
	header      http.Header
	body        bytes.Buffer
	statusCode  int
	wroteHeader bool
}

func newResponseRecorder(w http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		underlying: w,
		header:     w.Header().Clone(),
	}
}

func (rw *responseRecorder) Header() http.Header {
	return rw.header
}

func (rw *responseRecorder) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.statusCode = code
	rw.wroteHeader = true
}

func (rw *responseRecorder) Write(p []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.body.Write(p)
}

func (rw *responseRecorder) capturedHeaders() http.Header {
	return rw.header.Clone()
}

func (rw *responseRecorder) flushToUnderlying() {
	dst := rw.underlying.Header()
	for k := range dst {
		delete(dst, k)
	}
	for k, vals := range rw.header {
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
	code := rw.statusCode
	if code == 0 {
		code = http.StatusOK
	}
	rw.underlying.WriteHeader(code)
	if rw.body.Len() > 0 {
		_, _ = rw.underlying.Write(rw.body.Bytes())
	}
}

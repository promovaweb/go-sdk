package cloudflare_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
)

type kvEntry struct {
	value         []byte
	expirationTTL string
}

type fakeKVServer struct {
	mu           sync.RWMutex
	expectedAuth string
	accountID    string
	namespaceID  string
	entries      map[string]kvEntry
	bulkDeletes  [][]string
	listPageSize int
}

func newFakeKVServer(t *testing.T, accountID, namespaceID, token string) (*fakeKVServer, *httptest.Server) {
	t.Helper()
	fake := &fakeKVServer{
		expectedAuth: "Bearer " + token,
		accountID:    accountID,
		namespaceID:  namespaceID,
		entries:      make(map[string]kvEntry),
	}

	prefixPath := fmt.Sprintf("/accounts/%s/storage/kv/namespaces/%s", accountID, namespaceID)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != fake.expectedAuth {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`))
			return
		}

		path := r.URL.Path
		if !strings.HasPrefix(path, prefixPath) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		rest := strings.TrimPrefix(path, prefixPath)

		switch {
		case strings.HasPrefix(rest, "/values/"):
			rawKey := strings.TrimPrefix(r.URL.EscapedPath(), prefixPath+"/values/")
			key, err := url.PathUnescape(rawKey)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			switch r.Method {
			case http.MethodGet:
				fake.mu.RLock()
				entry, ok := fake.entries[key]
				fake.mu.RUnlock()
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10009,"message":"key not found"}]}`))
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(entry.value)

			case http.MethodPut:
				data, err := io.ReadAll(r.Body)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				fake.mu.Lock()
				fake.entries[key] = kvEntry{
					value:         data,
					expirationTTL: r.URL.Query().Get("expiration_ttl"),
				}
				fake.mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{}}`))

			case http.MethodDelete:
				fake.mu.Lock()
				_, ok := fake.entries[key]
				delete(fake.entries, key)
				fake.mu.Unlock()
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10009,"message":"key not found"}]}`))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{}}`))

			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}

		case rest == "/keys" && r.Method == http.MethodGet:
			prefix := r.URL.Query().Get("prefix")
			cursor := r.URL.Query().Get("cursor")

			fake.mu.RLock()
			var matched []string
			for k := range fake.entries {
				if prefix == "" || strings.HasPrefix(k, prefix) {
					matched = append(matched, k)
				}
			}
			pageSize := fake.listPageSize
			fake.mu.RUnlock()

			sort.Strings(matched)

			start := 0
			if cursor != "" {
				for i, k := range matched {
					if k == cursor {
						start = i
						break
					}
				}
			}

			end := len(matched)
			nextCursor := ""
			if pageSize > 0 && start+pageSize < end {
				end = start + pageSize
				nextCursor = matched[end]
			}

			type keyItem struct {
				Name string `json:"name"`
			}
			items := make([]keyItem, 0, end-start)
			for _, k := range matched[start:end] {
				items = append(items, keyItem{Name: k})
			}

			resp := map[string]any{
				"success": true,
				"errors":  []any{},
				"result":  items,
				"result_info": map[string]any{
					"count":  len(items),
					"cursor": nextCursor,
				},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case rest == "/bulk/delete" && r.Method == http.MethodPost:
			var keys []string
			if err := json.NewDecoder(r.Body).Decode(&keys); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			fake.mu.Lock()
			fake.bulkDeletes = append(fake.bulkDeletes, append([]string(nil), keys...))
			for _, k := range keys {
				delete(fake.entries, k)
			}
			fake.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{}}`))

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	t.Cleanup(srv.Close)
	return fake, srv
}

func TestNewValidation(t *testing.T) {
	if _, err := cloudflare.New(cloudflare.Config{NamespaceID: "ns", APIToken: "tok"}); !errors.Is(err, cloudflare.ErrMissingAccountID) {
		t.Fatalf("expected ErrMissingAccountID, got %v", err)
	}
	if _, err := cloudflare.New(cloudflare.Config{AccountID: "acc", APIToken: "tok"}); !errors.Is(err, cloudflare.ErrMissingNamespaceID) {
		t.Fatalf("expected ErrMissingNamespaceID, got %v", err)
	}
	if _, err := cloudflare.New(cloudflare.Config{AccountID: "acc", NamespaceID: "ns"}); !errors.Is(err, cloudflare.ErrMissingAPIToken) {
		t.Fatalf("expected ErrMissingAPIToken, got %v", err)
	}
}

func TestSetGetHasDeleteAndTTL(t *testing.T) {
	fake, srv := newFakeKVServer(t, "acc-1", "ns-1", "secret-token-123")

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   "acc-1",
			NamespaceID: "ns-1",
			APIToken:    "secret-token-123",
		},
		cloudflare.WithBaseURL(srv.URL),
		cloudflare.WithHTTPClient(srv.Client()),
		cloudflare.WithKeyPrefix("app:"),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()

	// Invalid key
	if _, err := store.Get(ctx, "   "); !errors.Is(err, cache.ErrInvalidKey) {
		t.Fatalf("Get(blank) error = %v, want ErrInvalidKey", err)
	}
	if err := store.Set(ctx, "", []byte("v"), 0); !errors.Is(err, cache.ErrInvalidKey) {
		t.Fatalf("Set(empty) error = %v, want ErrInvalidKey", err)
	}

	// Miss -> ErrNotFound
	if _, err := store.Get(ctx, "missing"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
	}

	has, err := store.Has(ctx, "missing")
	if err != nil || has {
		t.Fatalf("Has(missing) = (%v, %v), want (false, nil)", has, err)
	}

	// Set without TTL
	if err := store.Set(ctx, "k/no-ttl", []byte("hello"), 0); err != nil {
		t.Fatalf("Set(no-ttl) error = %v", err)
	}
	fake.mu.RLock()
	entry := fake.entries["app:k/no-ttl"]
	fake.mu.RUnlock()
	if entry.expirationTTL != "" {
		t.Fatalf("expected empty expiration_ttl, got %q", entry.expirationTTL)
	}

	// Set with short TTL (< 60s -> rounded up to 60s)
	if err := store.Set(ctx, "k-short-ttl", []byte("short"), 15*time.Second); err != nil {
		t.Fatalf("Set(short-ttl) error = %v", err)
	}
	fake.mu.RLock()
	entry = fake.entries["app:k-short-ttl"]
	fake.mu.RUnlock()
	if entry.expirationTTL != "60" {
		t.Fatalf("expected expiration_ttl=60, got %q", entry.expirationTTL)
	}

	// Set with TTL > 60s
	if err := store.Set(ctx, "k-long-ttl", []byte("long"), 125*time.Second); err != nil {
		t.Fatalf("Set(long-ttl) error = %v", err)
	}
	fake.mu.RLock()
	entry = fake.entries["app:k-long-ttl"]
	fake.mu.RUnlock()
	if entry.expirationTTL != "125" {
		t.Fatalf("expected expiration_ttl=125, got %q", entry.expirationTTL)
	}

	// Get hit
	got, err := store.Get(ctx, "k/no-ttl")
	if err != nil {
		t.Fatalf("Get(hit) error = %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("Get(hit) = %q, want %q", string(got), "hello")
	}

	// Has hit
	has, err = store.Has(ctx, "k/no-ttl")
	if err != nil || !has {
		t.Fatalf("Has(hit) = (%v, %v), want (true, nil)", has, err)
	}

	// Delete existing
	if err := store.Delete(ctx, "k/no-ttl"); err != nil {
		t.Fatalf("Delete(existing) error = %v", err)
	}
	if _, err := store.Get(ctx, "k/no-ttl"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("Get(after delete) error = %v, want ErrNotFound", err)
	}

	// Delete missing (404 -> idempotent)
	if err := store.Delete(ctx, "k/no-ttl"); err != nil {
		t.Fatalf("Delete(missing) error = %v, want nil", err)
	}
}

func TestClearBulkDeleteAndPrefixIsolation(t *testing.T) {
	fake, srv := newFakeKVServer(t, "acc-1", "ns-1", "tok-clear")
	fake.listPageSize = 2

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   "acc-1",
			NamespaceID: "ns-1",
			APIToken:    "tok-clear",
			BaseURL:     srv.URL,
			KeyPrefix:   "svc:",
			HTTPClient:  srv.Client(),
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// Pre-populate another prefix that should NOT be deleted.
	fake.mu.Lock()
	fake.entries["other:keep"] = kvEntry{value: []byte("stay")}
	fake.mu.Unlock()

	ctx := context.Background()
	for _, k := range []string{"a", "b", "c"} {
		if err := store.Set(ctx, k, []byte(k), 0); err != nil {
			t.Fatalf("Set(%s) error = %v", k, err)
		}
	}

	if err := store.Clear(ctx); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}

	fake.mu.RLock()
	defer fake.mu.RUnlock()

	if len(fake.bulkDeletes) != 1 || len(fake.bulkDeletes[0]) != 3 {
		t.Fatalf("expected 1 bulk delete of 3 keys, got %v", fake.bulkDeletes)
	}
	if _, ok := fake.entries["other:keep"]; !ok {
		t.Fatalf("expected unrelated key other:keep to remain")
	}
	if len(fake.entries) != 1 {
		t.Fatalf("expected only 1 key remaining, got %d", len(fake.entries))
	}
}

func TestRememberWithCloudflareStore(t *testing.T) {
	_, srv := newFakeKVServer(t, "acc-1", "ns-1", "tok-remember")

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   "acc-1",
			NamespaceID: "ns-1",
			APIToken:    "tok-remember",
			BaseURL:     srv.URL,
			HTTPClient:  srv.Client(),
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	type product struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	var calls atomic.Int32
	loader := func(ctx context.Context) (product, error) {
		calls.Add(1)
		return product{ID: "p-1", Name: "SDK Pro"}, nil
	}

	ctx := context.Background()
	first, err := cache.Remember(ctx, store, "product:p-1", 2*time.Minute, loader)
	if err != nil {
		t.Fatalf("first Remember() error = %v", err)
	}
	second, err := cache.Remember(ctx, store, "product:p-1", 2*time.Minute, loader)
	if err != nil {
		t.Fatalf("second Remember() error = %v", err)
	}

	if calls.Load() != 1 {
		t.Fatalf("expected loader to be called once, got %d", calls.Load())
	}
	if first != second || second.Name != "SDK Pro" {
		t.Fatalf("unexpected Remember results: first=%+v second=%+v", first, second)
	}
}

func TestAPIErrorRedactsToken(t *testing.T) {
	const secret = "cf-super-secret-token-xyz"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":10000,"message":"token %s is invalid"}]}`, secret)
	}))
	defer srv.Close()

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   "acc-1",
			NamespaceID: "ns-1",
			APIToken:    secret,
			BaseURL:     srv.URL,
			HTTPClient:  srv.Client(),
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = store.Get(context.Background(), "any-key")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	var apiErr *cloudflare.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *cloudflare.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("StatusCode = %d, want 403", apiErr.StatusCode)
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(apiErr.Message, secret) {
		t.Fatalf("API token leaked in error: %v", err)
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error message, got %q", apiErr.Message)
	}
}

func TestConcurrentAccess(t *testing.T) {
	_, srv := newFakeKVServer(t, "acc-1", "ns-1", "tok-race")

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   "acc-1",
			NamespaceID: "ns-1",
			APIToken:    "tok-race",
			BaseURL:     srv.URL,
			HTTPClient:  srv.Client(),
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()
	var wg sync.WaitGroup
	errCh := make(chan error, 64)

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("worker:%d", id)
			val := fmt.Sprintf("payload-%d", id)

			if err := store.Set(ctx, key, []byte(val), 90*time.Second); err != nil {
				errCh <- err
				return
			}
			got, err := store.Get(ctx, key)
			if err != nil {
				errCh <- err
				return
			}
			if string(got) != val {
				errCh <- fmt.Errorf("got %q, want %q", string(got), val)
				return
			}
			ok, err := store.Has(ctx, key)
			if err != nil || !ok {
				errCh <- fmt.Errorf("Has(%s) = (%v, %v)", key, ok, err)
				return
			}
			if err := store.Delete(ctx, key); err != nil {
				errCh <- err
				return
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent error: %v", err)
	}
}

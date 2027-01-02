package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
)

type storedObj struct {
	data        []byte
	contentType string
	etag        string
	updatedAt   time.Time
}

type fakeSupabaseServer struct {
	mu      sync.RWMutex
	apiKey  string
	bucket  string
	objects map[string]storedObj
	lastHdr http.Header
}

func newFakeSupabaseServer(apiKey, bucket string) (*fakeSupabaseServer, *httptest.Server) {
	f := &fakeSupabaseServer{
		apiKey:  apiKey,
		bucket:  bucket,
		objects: make(map[string]storedObj),
	}
	srv := httptest.NewServer(http.HandlerFunc(f.handle))
	return f, srv
}

func (f *fakeSupabaseServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("apikey") != f.apiKey || r.Header.Get("Authorization") != "Bearer "+f.apiKey {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":   "Unauthorized",
			"message": "invalid credentials",
		})
		return
	}

	f.mu.Lock()
	f.lastHdr = r.Header.Clone()
	f.mu.Unlock()

	listPrefix := "/storage/v1/object/list/" + f.bucket
	signPrefix := "/storage/v1/object/sign/" + f.bucket + "/"
	objPrefix := "/storage/v1/object/" + f.bucket + "/"

	switch {
	case r.Method == http.MethodPost && r.URL.Path == listPrefix:
		f.handleList(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, signPrefix):
		f.handleSign(w, r, strings.TrimPrefix(r.URL.Path, signPrefix))
	case strings.HasPrefix(r.URL.Path, objPrefix):
		key := strings.TrimPrefix(r.URL.Path, objPrefix)
		switch r.Method {
		case http.MethodPost:
			f.handlePut(w, r, key)
		case http.MethodGet:
			f.handleGet(w, key, true)
		case http.MethodHead:
			f.handleGet(w, key, false)
		case http.MethodDelete:
			f.handleDelete(w, key)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeSupabaseServer) handlePut(w http.ResponseWriter, r *http.Request, key string) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.objects[key]; exists && r.Header.Get("x-upsert") != "true" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":   "Duplicate",
			"message": "The resource already exists",
		})
		return
	}

	ct := r.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	etag := fmt.Sprintf("etag-%d", len(body))
	f.objects[key] = storedObj{
		data:        body,
		contentType: ct,
		etag:        etag,
		updatedAt:   time.Now().UTC().Truncate(time.Second),
	}
	w.Header().Set("ETag", `"`+etag+`"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"Key": f.bucket + "/" + key})
}

func (f *fakeSupabaseServer) handleGet(w http.ResponseWriter, key string, includeBody bool) {
	f.mu.RLock()
	obj, ok := f.objects[key]
	f.mu.RUnlock()

	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		if includeBody {
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "not_found", "message": "Object not found"})
		}
		return
	}

	w.Header().Set("Content-Type", obj.contentType)
	w.Header().Set("ETag", `"`+obj.etag+`"`)
	w.Header().Set("Last-Modified", obj.updatedAt.UTC().Format(http.TimeFormat))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(obj.data)))
	w.WriteHeader(http.StatusOK)
	if includeBody {
		_, _ = w.Write(obj.data)
	}
}

func (f *fakeSupabaseServer) handleDelete(w http.ResponseWriter, key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.objects[key]; !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	delete(f.objects, key)
	w.WriteHeader(http.StatusOK)
}

func (f *fakeSupabaseServer) handleList(w http.ResponseWriter, r *http.Request) {
	var req listRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	type respMeta struct {
		Size     int64  `json:"size"`
		Mimetype string `json:"mimetype"`
		ETag     string `json:"eTag"`
	}
	type respItem struct {
		Name      string    `json:"name"`
		UpdatedAt string    `json:"updated_at"`
		Metadata  *respMeta `json:"metadata"`
	}

	items := make([]respItem, 0)
	baseDir := strings.TrimSuffix(req.Prefix, "/")
	for k, obj := range f.objects {
		if req.Prefix != "" && !strings.HasPrefix(k, req.Prefix) {
			continue
		}
		name := k
		if baseDir != "" && strings.HasPrefix(k, baseDir+"/") {
			name = strings.TrimPrefix(k, baseDir+"/")
		}
		items = append(items, respItem{
			Name:      name,
			UpdatedAt: obj.updatedAt.Format(time.RFC3339),
			Metadata: &respMeta{
				Size:     int64(len(obj.data)),
				Mimetype: obj.contentType,
				ETag:     obj.etag,
			},
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(items)
}

func (f *fakeSupabaseServer) handleSign(w http.ResponseWriter, r *http.Request, key string) {
	var req signRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ExpiresIn <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.RLock()
	_, ok := f.objects[key]
	f.mu.RUnlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"signedURL": fmt.Sprintf("/object/sign/%s/%s?token=signed-tok-%d", f.bucket, key, req.ExpiresIn),
	})
}

func TestNewValidation(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
	}{
		{"empty url", Config{APIKey: "k", Bucket: "b"}},
		{"invalid url", Config{ProjectURL: "://bad", APIKey: "k", Bucket: "b"}},
		{"empty api key", Config{ProjectURL: "https://proj.supabase.co", Bucket: "b"}},
		{"empty bucket", Config{ProjectURL: "https://proj.supabase.co", APIKey: "k"}},
		{"invalid bucket", Config{ProjectURL: "https://proj.supabase.co", APIKey: "k", Bucket: "a/b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.cfg); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestDiskCRUDAndSignedURL(t *testing.T) {
	const apiKey = "sb_secret_test_key_12345"
	fake, srv := newFakeSupabaseServer(apiKey, "assets")
	defer srv.Close()

	disk, err := New(Config{
		ProjectURL: srv.URL,
		APIKey:     apiKey,
		Bucket:     "assets",
		Upsert:     true,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()

	// Put with x-upsert
	info, err := disk.Put(ctx, "docs/hello.txt", strings.NewReader("hello world"), storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"env": "test"},
	})
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	if info.Key != "docs/hello.txt" || info.Size != 11 || info.ContentType != "text/plain" {
		t.Fatalf("unexpected ObjectInfo: %+v", info)
	}
	fake.mu.RLock()
	upsertHdr := fake.lastHdr.Get("x-upsert")
	fake.mu.RUnlock()
	if upsertHdr != "true" {
		t.Fatalf("expected x-upsert=true, got %q", upsertHdr)
	}

	// Overwrite with Upsert: true
	if _, err := disk.Put(ctx, "docs/hello.txt", strings.NewReader("updated"), storage.PutOptions{
		ContentType: "text/plain",
	}); err != nil {
		t.Fatalf("Put() overwrite error = %v", err)
	}

	// Exists
	ok, err := disk.Exists(ctx, "docs/hello.txt")
	if err != nil || !ok {
		t.Fatalf("Exists() = %v, %v; want true, nil", ok, err)
	}

	// Stat
	stat, err := disk.Stat(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if stat.Size != 7 || stat.ContentType != "text/plain" || stat.ETag == "" {
		t.Fatalf("unexpected Stat(): %+v", stat)
	}

	// Get
	rc, getInfo, err := disk.Get(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	data, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(data) != "updated" || getInfo.Size != 7 {
		t.Fatalf("unexpected Get(): data=%q info=%+v", string(data), getInfo)
	}

	// List
	_, _ = disk.Put(ctx, "docs/a.txt", strings.NewReader("a"), storage.PutOptions{ContentType: "text/plain"})
	items, err := disk.List(ctx, "docs/")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(items) != 2 || items[0].Key != "docs/a.txt" || items[1].Key != "docs/hello.txt" {
		t.Fatalf("unexpected List(): %+v", items)
	}

	// SignedURL
	signed, err := disk.SignedURL(ctx, "docs/hello.txt", http.MethodGet, 90*time.Second)
	if err != nil {
		t.Fatalf("SignedURL() error = %v", err)
	}
	wantPrefix := srv.URL + "/storage/v1/object/sign/assets/docs/hello.txt?token=signed-tok-90"
	if signed != wantPrefix {
		t.Fatalf("SignedURL() = %q, want %q", signed, wantPrefix)
	}

	// Delete
	if err := disk.Delete(ctx, "docs/hello.txt"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Exists after delete -> false, nil
	ok, err = disk.Exists(ctx, "docs/hello.txt")
	if err != nil || ok {
		t.Fatalf("Exists() after delete = %v, %v; want false, nil", ok, err)
	}
}

func TestNotFoundErrors(t *testing.T) {
	_, srv := newFakeSupabaseServer("secret-key", "bucket")
	defer srv.Close()

	disk, err := New(Config{
		ProjectURL: srv.URL,
		APIKey:     "secret-key",
		Bucket:     "bucket",
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()

	if _, _, err := disk.Get(ctx, "missing.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Get() err = %v, want ErrNotFound", err)
	}
	if _, err := disk.Stat(ctx, "missing.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Stat() err = %v, want ErrNotFound", err)
	}
	if err := disk.Delete(ctx, "missing.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Delete() err = %v, want ErrNotFound", err)
	}
	if _, err := disk.SignedURL(ctx, "missing.txt", http.MethodGet, time.Minute); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("SignedURL() err = %v, want ErrNotFound", err)
	}
}

func TestPutMaxBytes(t *testing.T) {
	_, srv := newFakeSupabaseServer("secret-key", "bucket")
	defer srv.Close()

	disk, err := New(Config{
		ProjectURL: srv.URL,
		APIKey:     "secret-key",
		Bucket:     "bucket",
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = disk.Put(context.Background(), "big.bin", strings.NewReader("123456"), storage.PutOptions{MaxBytes: 5})
	if !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("Put() err = %v, want ErrTooLarge", err)
	}
}

func TestAPIKeyRedactionInErrors(t *testing.T) {
	const secret = "sb_super_secret_token_999"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":   "err_" + secret,
			"message": "failed with key " + secret,
		})
	}))
	defer srv.Close()

	disk, err := New(Config{
		ProjectURL: srv.URL,
		APIKey:     secret,
		Bucket:     "bucket",
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = disk.Put(context.Background(), "a.txt", strings.NewReader("x"), storage.PutOptions{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if strings.Contains(apiErr.Error(), secret) || strings.Contains(apiErr.Message, secret) || strings.Contains(apiErr.Code, secret) {
		t.Fatalf("APIKey leaked in error: %+v", apiErr)
	}
	if !strings.Contains(apiErr.Message, redactedValue) {
		t.Fatalf("expected redacted marker in message, got %q", apiErr.Message)
	}
}

func TestConcurrencyRace(t *testing.T) {
	_, srv := newFakeSupabaseServer("race-key", "concurrent")
	defer srv.Close()

	disk, err := New(Config{
		ProjectURL: srv.URL,
		APIKey:     "race-key",
		Bucket:     "concurrent",
		Upsert:     true,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()
	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers*4)

	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("workers/item-%d.txt", id)
			if _, err := disk.Put(ctx, key, strings.NewReader("payload"), storage.PutOptions{ContentType: "text/plain"}); err != nil {
				errs <- err
				return
			}
			if _, err := disk.Exists(ctx, key); err != nil {
				errs <- err
				return
			}
			rc, _, err := disk.Get(ctx, key)
			if err != nil {
				errs <- err
				return
			}
			_, _ = io.ReadAll(rc)
			_ = rc.Close()

			if _, err := disk.SignedURL(ctx, key, http.MethodGet, 30*time.Second); err != nil {
				errs <- err
				return
			}
			if _, err := disk.List(ctx, "workers/"); err != nil {
				errs <- err
				return
			}
			if err := disk.Delete(ctx, key); err != nil {
				errs <- err
				return
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent operation failed: %v", err)
	}
}

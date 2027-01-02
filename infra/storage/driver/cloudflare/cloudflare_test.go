package cloudflare

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
)

type mockObject struct {
	data        []byte
	contentType string
	etag        string
	meta        map[string]string
	updatedAt   time.Time
}

type mockR2Server struct {
	mu          sync.RWMutex
	bucket      string
	objects     map[string]mockObject
	lastAuth    string
	lastAmzDate string
	lastSha256  string
	pageSize    int
	failNext    *struct {
		status int
		body   string
	}
}

func newMockR2Server(bucket string) (*mockR2Server, *httptest.Server) {
	m := &mockR2Server{
		bucket:   bucket,
		objects:  make(map[string]mockObject),
		pageSize: 100,
	}
	srv := httptest.NewServer(http.HandlerFunc(m.handle))
	return m, srv
}

func (m *mockR2Server) handle(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	m.lastAuth = r.Header.Get("Authorization")
	m.lastAmzDate = r.Header.Get("X-Amz-Date")
	m.lastSha256 = r.Header.Get("X-Amz-Content-Sha256")
	if m.failNext != nil {
		f := m.failNext
		m.failNext = nil
		m.mu.Unlock()
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.body)
		return
	}
	m.mu.Unlock()

	trimmed := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) == 0 || parts[0] != m.bucket {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Bucket-level ListObjectsV2
	if len(parts) == 1 || parts[1] == "" {
		if r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2" {
			m.handleList(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	key := parts[1]
	switch r.Method {
	case http.MethodPut:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		sum := sha256.Sum256(body)
		etag := hex.EncodeToString(sum[:])
		meta := make(map[string]string)
		for k, vals := range r.Header {
			lk := strings.ToLower(k)
			if strings.HasPrefix(lk, "x-amz-meta-") && len(vals) > 0 {
				meta[strings.TrimPrefix(lk, "x-amz-meta-")] = vals[0]
			}
		}
		m.mu.Lock()
		m.objects[key] = mockObject{
			data:        body,
			contentType: r.Header.Get("Content-Type"),
			etag:        etag,
			meta:        meta,
			updatedAt:   time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC),
		}
		m.mu.Unlock()
		w.Header().Set("ETag", `"`+etag+`"`)
		w.WriteHeader(http.StatusOK)

	case http.MethodGet, http.MethodHead:
		m.mu.RLock()
		obj, ok := m.objects[key]
		m.mu.RUnlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", obj.contentType)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(obj.data)))
		w.Header().Set("ETag", `"`+obj.etag+`"`)
		w.Header().Set("Last-Modified", obj.updatedAt.UTC().Format(http.TimeFormat))
		for k, v := range obj.meta {
			w.Header().Set("X-Amz-Meta-"+k, v)
		}
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(obj.data)
		}

	case http.MethodDelete:
		m.mu.Lock()
		_, ok := m.objects[key]
		if ok {
			delete(m.objects, key)
		}
		m.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (m *mockR2Server) handleList(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("prefix")
	token := r.URL.Query().Get("continuation-token")

	m.mu.RLock()
	keys := make([]string, 0, len(m.objects))
	for k := range m.objects {
		if prefix == "" || strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	pageSize := m.pageSize
	m.mu.RUnlock()

	// Sort deterministically
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	start := 0
	if token != "" {
		_, _ = fmt.Sscanf(token, "%d", &start)
	}
	end := start + pageSize
	isTruncated := false
	nextToken := ""
	if end < len(keys) {
		isTruncated = true
		nextToken = fmt.Sprintf("%d", end)
	} else {
		end = len(keys)
	}

	res := listBucketResult{
		IsTruncated:           isTruncated,
		NextContinuationToken: nextToken,
	}
	m.mu.RLock()
	for _, k := range keys[start:end] {
		obj := m.objects[k]
		res.Contents = append(res.Contents, listObject{
			Key:          k,
			Size:         int64(len(obj.data)),
			ETag:         `"` + obj.etag + `"`,
			LastModified: obj.updatedAt.UTC().Format(time.RFC3339),
		})
	}
	m.mu.RUnlock()

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	_ = xml.NewEncoder(w).Encode(res)
}

func fixedClock() func() time.Time {
	t := time.Date(2027, 1, 2, 15, 4, 5, 0, time.UTC)
	return func() time.Time { return t }
}

func TestConfigValidation(t *testing.T) {
	if _, err := New(Config{Bucket: "b", AccessKeyID: "ak", SecretAccessKey: "sk"}); !errors.Is(err, ErrMissingAccountID) {
		t.Fatalf("expected ErrMissingAccountID, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc", AccessKeyID: "ak", SecretAccessKey: "sk"}); !errors.Is(err, ErrMissingBucket) {
		t.Fatalf("expected ErrMissingBucket, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc", Bucket: "b", SecretAccessKey: "sk"}); !errors.Is(err, ErrMissingAccessKeyID) {
		t.Fatalf("expected ErrMissingAccessKeyID, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc", Bucket: "b", AccessKeyID: "ak"}); !errors.Is(err, ErrMissingSecretAccessKey) {
		t.Fatalf("expected ErrMissingSecretAccessKey, got %v", err)
	}
}

func TestSigV4HeaderAndPutGetStatExistsDelete(t *testing.T) {
	mock, srv := newMockR2Server("my-bucket")
	defer srv.Close()

	store, err := New(Config{
		AccountID:       "acct123",
		Bucket:          "my-bucket",
		AccessKeyID:     "AKIA_TEST_KEY",
		SecretAccessKey: "SECRET_TEST_VALUE",
		Endpoint:        srv.URL,
		PublicBaseURL:   "https://cdn.example.com/",
	}, WithHTTPClient(srv.Client()), WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()

	// Put
	payload := "hello cloudflare r2"
	info, err := store.Put(ctx, "docs/hello.txt", strings.NewReader(payload), storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"author": "team"},
		MaxBytes:    1024,
	})
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if info.Key != "docs/hello.txt" || info.Size != int64(len(payload)) || info.ContentType != "text/plain" {
		t.Fatalf("unexpected ObjectInfo: %+v", info)
	}

	// Verify SigV4 headers on PUT
	mock.mu.RLock()
	auth := mock.lastAuth
	amzDate := mock.lastAmzDate
	payloadHash := mock.lastSha256
	mock.mu.RUnlock()

	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKIA_TEST_KEY/20270102/auto/s3/aws4_request, SignedHeaders=") {
		t.Fatalf("unexpected Authorization header: %s", auth)
	}
	if !strings.Contains(auth, "Signature=") {
		t.Fatalf("missing Signature in Authorization header: %s", auth)
	}
	if amzDate != "20270102T150405Z" {
		t.Fatalf("unexpected X-Amz-Date: %s", amzDate)
	}
	expectedHash := sha256Hex([]byte(payload))
	if payloadHash != expectedHash {
		t.Fatalf("expected sha256 %s, got %s", expectedHash, payloadHash)
	}

	// MaxBytes exceeded
	if _, err := store.Put(ctx, "docs/big.txt", strings.NewReader("123456"), storage.PutOptions{MaxBytes: 3}); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}

	// Path traversal rejected
	if _, err := store.Put(ctx, "../escape.txt", strings.NewReader("x"), storage.PutOptions{}); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("expected ErrPathTraversal, got %v", err)
	}

	// Exists (true & false)
	exists, err := store.Exists(ctx, "docs/hello.txt")
	if err != nil || !exists {
		t.Fatalf("expected Exists=true, got %v, %v", exists, err)
	}
	exists, err = store.Exists(ctx, "docs/missing.txt")
	if err != nil || exists {
		t.Fatalf("expected Exists=false, got %v, %v", exists, err)
	}

	// Stat (HEAD)
	stat, err := store.Stat(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if stat.Size != int64(len(payload)) || stat.ETag != expectedHash || stat.Metadata["author"] != "team" {
		t.Fatalf("unexpected Stat: %+v", stat)
	}

	// Get
	rc, getInfo, err := store.Get(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	gotBytes, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(gotBytes) != payload || getInfo.Metadata["author"] != "team" {
		t.Fatalf("unexpected Get payload=%q info=%+v", string(gotBytes), getInfo)
	}

	// Get missing -> ErrNotFound
	if _, _, err := store.Get(ctx, "docs/missing.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	// PublicURL
	pub, err := store.PublicURL("docs/hello.txt")
	if err != nil || pub != "https://cdn.example.com/docs/hello.txt" {
		t.Fatalf("unexpected PublicURL: %q, %v", pub, err)
	}

	// Delete
	if err := store.Delete(ctx, "docs/hello.txt"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := store.Delete(ctx, "docs/hello.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second Delete, got %v", err)
	}
}

func TestListObjectsV2Pagination(t *testing.T) {
	mock, srv := newMockR2Server("my-bucket")
	defer srv.Close()
	mock.pageSize = 2

	store, err := New(Config{
		AccountID:       "acct123",
		Bucket:          "my-bucket",
		AccessKeyID:     "AKIA_LIST",
		SecretAccessKey: "SECRET_LIST",
		Endpoint:        srv.URL,
	}, WithHTTPClient(srv.Client()), WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()
	for _, k := range []string{"a/3.txt", "a/1.txt", "a/2.txt", "b/1.txt"} {
		if _, err := store.Put(ctx, k, strings.NewReader(k), storage.PutOptions{}); err != nil {
			t.Fatalf("Put %s failed: %v", k, err)
		}
	}

	items, err := store.List(ctx, "a/")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	want := []string{"a/1.txt", "a/2.txt", "a/3.txt"}
	for i, w := range want {
		if items[i].Key != w {
			t.Fatalf("item[%d] = %q, want %q", i, items[i].Key, w)
		}
	}
}

func TestPresignGetAndPut(t *testing.T) {
	store, err := New(Config{
		AccountID:       "acct123",
		Bucket:          "my-bucket",
		AccessKeyID:     "AKIA_PRESIGN",
		SecretAccessKey: "SECRET_PRESIGN",
	}, WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()
	getURL, err := store.PresignGet(ctx, "reports/2027/q1.pdf", 15*time.Minute)
	if err != nil {
		t.Fatalf("PresignGet failed: %v", err)
	}
	u, err := url.Parse(getURL)
	if err != nil {
		t.Fatalf("url.Parse failed: %v", err)
	}
	if u.Host != "acct123.r2.cloudflarestorage.com" || u.Path != "/my-bucket/reports/2027/q1.pdf" {
		t.Fatalf("unexpected presigned URL target: %s", getURL)
	}
	q := u.Query()
	if q.Get("X-Amz-Algorithm") != "AWS4-HMAC-SHA256" ||
		q.Get("X-Amz-Credential") != "AKIA_PRESIGN/20270102/auto/s3/aws4_request" ||
		q.Get("X-Amz-Date") != "20270102T150405Z" ||
		q.Get("X-Amz-Expires") != "900" ||
		q.Get("X-Amz-SignedHeaders") != "host" ||
		len(q.Get("X-Amz-Signature")) != 64 {
		t.Fatalf("unexpected presign query params: %v", q)
	}

	putURL, err := store.PresignPut(ctx, "reports/2027/q1.pdf", 15*time.Minute)
	if err != nil {
		t.Fatalf("PresignPut failed: %v", err)
	}
	uPut, _ := url.Parse(putURL)
	if uPut.Query().Get("X-Amz-Signature") == q.Get("X-Amz-Signature") {
		t.Fatalf("expected different signatures for GET and PUT")
	}

	// Invalid TTL
	if _, err := store.PresignGet(ctx, "a.txt", 0); !errors.Is(err, ErrInvalidTTL) {
		t.Fatalf("expected ErrInvalidTTL for 0, got %v", err)
	}
	if _, err := store.PresignGet(ctx, "a.txt", 8*24*time.Hour); !errors.Is(err, ErrInvalidTTL) {
		t.Fatalf("expected ErrInvalidTTL for >7d, got %v", err)
	}

	// Unsupported method
	if _, err := store.SignedURL(ctx, "a.txt", http.MethodPost, time.Minute); !errors.Is(err, ErrUnsupportedMethod) {
		t.Fatalf("expected ErrUnsupportedMethod, got %v", err)
	}
}

func TestSecretRedactionInErrors(t *testing.T) {
	mock, srv := newMockR2Server("my-bucket")
	defer srv.Close()

	accessKey := "AKIA_SUPER_SECRET_ID"
	secretKey := "SUPER_SECRET_KEY_999"

	store, err := New(Config{
		AccountID:       "acct123",
		Bucket:          "my-bucket",
		AccessKeyID:     accessKey,
		SecretAccessKey: secretKey,
		Endpoint:        srv.URL,
	}, WithHTTPClient(srv.Client()), WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	mock.mu.Lock()
	mock.failNext = &struct {
		status int
		body   string
	}{
		status: http.StatusForbidden,
		body:   fmt.Sprintf(`<Error><Code>AccessDenied</Code><Message>Invalid key %s and secret %s</Message></Error>`, accessKey, secretKey),
	}
	mock.mu.Unlock()

	_, _, err = store.Get(context.Background(), "secret.txt")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if strings.Contains(err.Error(), accessKey) || strings.Contains(err.Error(), secretKey) {
		t.Fatalf("credentials leaked in error: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error: %s", err.Error())
	}
}

func TestConcurrentAccess(t *testing.T) {
	_, srv := newMockR2Server("my-bucket")
	defer srv.Close()

	store, err := New(Config{
		AccountID:       "acct123",
		Bucket:          "my-bucket",
		AccessKeyID:     "AKIA_RACE",
		SecretAccessKey: "SECRET_RACE",
		Endpoint:        srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("concurrent/item-%d.txt", n)
			payload := fmt.Sprintf("payload-%d", n)
			if _, err := store.Put(ctx, key, bytes.NewBufferString(payload), storage.PutOptions{ContentType: "text/plain"}); err != nil {
				t.Errorf("Put %s: %v", key, err)
				return
			}
			if ok, err := store.Exists(ctx, key); err != nil || !ok {
				t.Errorf("Exists %s: %v, %v", key, ok, err)
				return
			}
			if _, err := store.PresignGet(ctx, key, time.Minute); err != nil {
				t.Errorf("PresignGet %s: %v", key, err)
				return
			}
			rc, _, err := store.Get(ctx, key)
			if err != nil {
				t.Errorf("Get %s: %v", key, err)
				return
			}
			_, _ = io.ReadAll(rc)
			_ = rc.Close()
		}(i)
	}
	wg.Wait()
}

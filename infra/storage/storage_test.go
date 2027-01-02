package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestCleanKey(t *testing.T) {
	t.Parallel()

	valid := []struct {
		in   string
		want string
	}{
		{"file.txt", "file.txt"},
		{"docs/report.pdf", "docs/report.pdf"},
		{"docs//nested/./report.pdf", "docs/nested/report.pdf"},
		{"a/b/c/", "a/b/c"},
	}

	for _, tc := range valid {
		got, err := CleanKey(tc.in)
		if err != nil {
			t.Fatalf("CleanKey(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("CleanKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	invalid := []struct {
		in      string
		wantErr error
	}{
		{"", ErrInvalidKey},
		{"   ", ErrInvalidKey},
		{".", ErrInvalidKey},
		{"./", ErrInvalidKey},
		{"bad\x00key", ErrInvalidKey},
		{"/etc/passwd", ErrPathTraversal},
		{"\\windows\\system32", ErrPathTraversal},
		{"a\\b", ErrPathTraversal},
		{"..", ErrPathTraversal},
		{"../secret", ErrPathTraversal},
		{"docs/../../secret", ErrPathTraversal},
		{"docs/../secret", ErrPathTraversal},
	}

	for _, tc := range invalid {
		_, err := CleanKey(tc.in)
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("CleanKey(%q) error = %v, want %v", tc.in, err, tc.wantErr)
		}
	}
}

func TestMemoryStoreCRUDAndDefensiveCopy(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := NewMemoryStore()

	payload := []byte("hello storage world")
	wantSum := sha256.Sum256(payload)
	wantETag := hex.EncodeToString(wantSum[:])

	meta := map[string]string{"owner": "ana"}
	info, err := store.Put(ctx, "docs/hello.txt", bytes.NewReader(payload), PutOptions{
		ContentType: "text/plain",
		Metadata:    meta,
	})
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if info.Key != "docs/hello.txt" {
		t.Fatalf("info.Key = %q, want %q", info.Key, "docs/hello.txt")
	}
	if info.Size != int64(len(payload)) {
		t.Fatalf("info.Size = %d, want %d", info.Size, len(payload))
	}
	if info.ContentType != "text/plain" {
		t.Fatalf("info.ContentType = %q, want text/plain", info.ContentType)
	}
	if info.ETag != wantETag {
		t.Fatalf("info.ETag = %q, want %q", info.ETag, wantETag)
	}
	if info.UpdatedAt.IsZero() {
		t.Fatal("info.UpdatedAt should not be zero")
	}

	// Mutate caller metadata map and returned info metadata to verify defensive copies.
	meta["owner"] = "mutated"
	info.Metadata["owner"] = "mutated2"

	statInfo, err := store.Stat(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if statInfo.Metadata["owner"] != "ana" {
		t.Fatalf("Stat metadata mutated: got %q, want %q", statInfo.Metadata["owner"], "ana")
	}

	rc, getInfo, err := store.Get(ctx, "docs/hello.txt")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	gotBytes, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if !bytes.Equal(gotBytes, payload) {
		t.Fatalf("Get body = %q, want %q", gotBytes, payload)
	}
	if getInfo.ETag != wantETag {
		t.Fatalf("getInfo.ETag = %q, want %q", getInfo.ETag, wantETag)
	}

	// Put a second object and test List.
	if _, err := store.Put(ctx, "images/logo.png", strings.NewReader("pngdata"), PutOptions{}); err != nil {
		t.Fatalf("Put second object failed: %v", err)
	}

	all, err := store.List(ctx, "")
	if err != nil {
		t.Fatalf("List all failed: %v", err)
	}
	if len(all) != 2 || all[0].Key != "docs/hello.txt" || all[1].Key != "images/logo.png" {
		t.Fatalf("unexpected List all result: %+v", all)
	}

	docsOnly, err := store.List(ctx, "docs/")
	if err != nil {
		t.Fatalf("List prefix failed: %v", err)
	}
	if len(docsOnly) != 1 || docsOnly[0].Key != "docs/hello.txt" {
		t.Fatalf("unexpected List docs/ result: %+v", docsOnly)
	}

	// Delete and verify ErrNotFound.
	if err := store.Delete(ctx, "docs/hello.txt"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := store.Delete(ctx, "docs/hello.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete error = %v, want ErrNotFound", err)
	}
	if _, err := store.Stat(ctx, "docs/hello.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Stat after Delete error = %v, want ErrNotFound", err)
	}
	if _, _, err := store.Get(ctx, "docs/hello.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete error = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreMaxBytes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := NewMemoryStore()

	// Exact limit succeeds.
	if _, err := store.Put(ctx, "exact.bin", strings.NewReader("12345"), PutOptions{MaxBytes: 5}); err != nil {
		t.Fatalf("Put at exact MaxBytes failed: %v", err)
	}

	// Exceeding limit fails with ErrTooLarge.
	if _, err := store.Put(ctx, "too-big.bin", strings.NewReader("123456"), PutOptions{MaxBytes: 5}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Put over MaxBytes error = %v, want ErrTooLarge", err)
	}

	if _, err := store.Stat(ctx, "too-big.bin"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("object exceeding MaxBytes should not be stored, got err = %v", err)
	}
}

func TestTenantStoreFailClosedAndIsolation(t *testing.T) {
	t.Parallel()

	base := NewMemoryStore()
	ts := NewTenantStore(base)

	// Fail-closed without tenant in context.
	noTenant := context.Background()
	if _, err := ts.Put(noTenant, "a.txt", strings.NewReader("x"), PutOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Put without tenant error = %v, want tenant.ErrMissingTenant", err)
	}
	if _, _, err := ts.Get(noTenant, "a.txt"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Get without tenant error = %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := ts.Stat(noTenant, "a.txt"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Stat without tenant error = %v, want tenant.ErrMissingTenant", err)
	}
	if err := ts.Delete(noTenant, "a.txt"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete without tenant error = %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := ts.List(noTenant, ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("List without tenant error = %v, want tenant.ErrMissingTenant", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "acme")
	ctxB := tenant.MustWithTenant(context.Background(), "beta")

	// Tenant A puts an object.
	infoA, err := ts.Put(ctxA, "invoices/01.pdf", strings.NewReader("acme-pdf"), PutOptions{ContentType: "application/pdf"})
	if err != nil {
		t.Fatalf("tenant A Put failed: %v", err)
	}
	if infoA.Key != "invoices/01.pdf" {
		t.Fatalf("tenant A info.Key = %q, want invoices/01.pdf", infoA.Key)
	}

	// Verify underlying store has prefixed key.
	if _, err := base.Stat(context.Background(), "acme/invoices/01.pdf"); err != nil {
		t.Fatalf("underlying store missing prefixed key: %v", err)
	}

	// Tenant B cannot see Tenant A's object.
	if _, err := ts.Stat(ctxB, "invoices/01.pdf"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B Stat on tenant A key = %v, want ErrNotFound", err)
	}
	if _, _, err := ts.Get(ctxB, "invoices/01.pdf"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B Get on tenant A key = %v, want ErrNotFound", err)
	}

	// Tenant B cannot escape namespace via path traversal.
	if _, _, err := ts.Get(ctxB, "../acme/invoices/01.pdf"); !errors.Is(err, ErrPathTraversal) {
		t.Fatalf("tenant B path traversal Get = %v, want ErrPathTraversal", err)
	}

	// Tenant B puts its own object with the same logical key.
	if _, err := ts.Put(ctxB, "invoices/01.pdf", strings.NewReader("beta-pdf"), PutOptions{}); err != nil {
		t.Fatalf("tenant B Put failed: %v", err)
	}

	// List returns only each tenant's objects with prefix stripped.
	listA, err := ts.List(ctxA, "invoices/")
	if err != nil {
		t.Fatalf("tenant A List failed: %v", err)
	}
	if len(listA) != 1 || listA[0].Key != "invoices/01.pdf" {
		t.Fatalf("unexpected tenant A List: %+v", listA)
	}

	rcA, getInfoA, err := ts.Get(ctxA, "invoices/01.pdf")
	if err != nil {
		t.Fatalf("tenant A Get failed: %v", err)
	}
	dataA, _ := io.ReadAll(rcA)
	_ = rcA.Close()
	if string(dataA) != "acme-pdf" || getInfoA.Key != "invoices/01.pdf" {
		t.Fatalf("tenant A Get mismatch: data=%q key=%q", dataA, getInfoA.Key)
	}

	// Delete in tenant A does not affect tenant B.
	if err := ts.Delete(ctxA, "invoices/01.pdf"); err != nil {
		t.Fatalf("tenant A Delete failed: %v", err)
	}
	if _, err := ts.Stat(ctxB, "invoices/01.pdf"); err != nil {
		t.Fatalf("tenant B object should still exist after tenant A Delete: %v", err)
	}
}

type fakeSignerStore struct {
	*MemoryStore
	lastKey string
}

func (f *fakeSignerStore) SignedURL(_ context.Context, key string, method string, ttl time.Duration) (string, error) {
	f.lastKey = key
	return fmt.Sprintf("https://signed.example/%s?method=%s&ttl=%s", key, method, ttl), nil
}

func TestTenantStoreSignedURL(t *testing.T) {
	t.Parallel()

	signer := &fakeSignerStore{MemoryStore: NewMemoryStore()}
	ts := NewTenantStore(signer)

	if _, err := ts.SignedURL(context.Background(), "a.txt", "GET", time.Minute); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("SignedURL without tenant = %v, want ErrMissingTenant", err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	u, err := ts.SignedURL(ctx, "docs/a.txt", "GET", 5*time.Minute)
	if err != nil {
		t.Fatalf("SignedURL failed: %v", err)
	}
	if signer.lastKey != "acme/docs/a.txt" {
		t.Fatalf("signer received key %q, want acme/docs/a.txt", signer.lastKey)
	}
	if !strings.Contains(u, "acme/docs/a.txt") {
		t.Fatalf("unexpected signed URL: %q", u)
	}
}

func TestConcurrencyRace(t *testing.T) {
	t.Parallel()

	base := NewMemoryStore()
	ts := NewTenantStore(base)

	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx := tenant.MustWithTenant(context.Background(), fmt.Sprintf("tenant-%d", id%4))
			key := fmt.Sprintf("items/item-%d.txt", id)
			body := fmt.Sprintf("payload-%d", id)

			if _, err := ts.Put(ctx, key, strings.NewReader(body), PutOptions{
				ContentType: "text/plain",
				Metadata:    map[string]string{"worker": fmt.Sprintf("%d", id)},
			}); err != nil {
				t.Errorf("Put failed: %v", err)
				return
			}
			if _, err := ts.Stat(ctx, key); err != nil {
				t.Errorf("Stat failed: %v", err)
				return
			}
			rc, _, err := ts.Get(ctx, key)
			if err != nil {
				t.Errorf("Get failed: %v", err)
				return
			}
			_, _ = io.ReadAll(rc)
			_ = rc.Close()

			if _, err := ts.List(ctx, "items/"); err != nil {
				t.Errorf("List failed: %v", err)
				return
			}
		}(i)
	}
	wg.Wait()
}

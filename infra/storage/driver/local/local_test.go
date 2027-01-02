package local_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/local"
)

func TestNewInvalidRoot(t *testing.T) {
	if _, err := local.New(""); !errors.Is(err, local.ErrInvalidRoot) {
		t.Fatalf("expected ErrInvalidRoot for empty root, got %v", err)
	}
	if _, err := local.New("   "); !errors.Is(err, local.ErrInvalidRoot) {
		t.Fatalf("expected ErrInvalidRoot for whitespace root, got %v", err)
	}
}

func TestPutGetStatExistsDelete(t *testing.T) {
	ctx := context.Background()
	store, err := local.New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const key = "docs/2027/contrato.json"
	const payload = `{"ok":true}`

	info, err := store.Put(ctx, key, strings.NewReader(payload), storage.PutOptions{
		Metadata: map[string]string{"author": "team"},
	})
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	if info.Key != key {
		t.Fatalf("expected key %q, got %q", key, info.Key)
	}
	if info.Size != int64(len(payload)) {
		t.Fatalf("expected size %d, got %d", len(payload), info.Size)
	}
	if !strings.HasPrefix(info.ContentType, "application/json") {
		t.Fatalf("expected json content type, got %q", info.ContentType)
	}
	if info.ETag == "" {
		t.Fatalf("expected non-empty ETag")
	}

	exists, err := store.Exists(ctx, key)
	if err != nil || !exists {
		t.Fatalf("Exists: got (%v, %v), want (true, nil)", exists, err)
	}

	stat, err := store.Stat(ctx, key)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if stat.Size != info.Size || stat.ETag != info.ETag {
		t.Fatalf("Stat mismatch: got %+v, want size=%d etag=%s", stat, info.Size, info.ETag)
	}

	rc, meta, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	data, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(data) != payload {
		t.Fatalf("expected payload %q, got %q", payload, string(data))
	}
	if meta.ETag != info.ETag {
		t.Fatalf("Get ETag mismatch: got %q, want %q", meta.ETag, info.ETag)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	exists, err = store.Exists(ctx, key)
	if err != nil || exists {
		t.Fatalf("Exists after delete: got (%v, %v), want (false, nil)", exists, err)
	}
	if err := store.Delete(ctx, key); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
}

func TestPutMaxBytes(t *testing.T) {
	ctx := context.Background()
	store, err := local.New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = store.Put(ctx, "big.txt", strings.NewReader("1234567890"), storage.PutOptions{
		MaxBytes: 5,
	})
	if !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}

	exists, err := store.Exists(ctx, "big.txt")
	if err != nil || exists {
		t.Fatalf("expected file not to exist after ErrTooLarge, got (%v, %v)", exists, err)
	}
}

func TestListWithPrefix(t *testing.T) {
	ctx := context.Background()
	store, err := local.New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	keys := []string{
		"a/1.txt",
		"a/2.txt",
		"b/1.txt",
		"root.md",
	}
	for _, k := range keys {
		if _, err := store.Put(ctx, k, strings.NewReader("content-"+k), storage.PutOptions{}); err != nil {
			t.Fatalf("Put(%s): %v", k, err)
		}
	}

	all, err := store.List(ctx, "")
	if err != nil {
		t.Fatalf("List all: %v", err)
	}
	if len(all) != len(keys) {
		t.Fatalf("expected %d items, got %d", len(keys), len(all))
	}

	onlyA, err := store.List(ctx, "a/")
	if err != nil {
		t.Fatalf("List a/: %v", err)
	}
	if len(onlyA) != 2 || onlyA[0].Key != "a/1.txt" || onlyA[1].Key != "a/2.txt" {
		t.Fatalf("unexpected List(a/) result: %+v", onlyA)
	}
}

func TestPathTraversalProtection(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	store, err := local.New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	badKeys := []string{
		"../secret.txt",
		"a/../../secret.txt",
		"/etc/passwd",
		`\windows\system32`,
		"a\\b.txt",
	}
	for _, k := range badKeys {
		if _, err := store.Put(ctx, k, strings.NewReader("x"), storage.PutOptions{}); !errors.Is(err, storage.ErrPathTraversal) {
			t.Fatalf("Put(%q): expected ErrPathTraversal, got %v", k, err)
		}
		if _, _, err := store.Get(ctx, k); !errors.Is(err, storage.ErrPathTraversal) {
			t.Fatalf("Get(%q): expected ErrPathTraversal, got %v", k, err)
		}
		if _, err := store.Stat(ctx, k); !errors.Is(err, storage.ErrPathTraversal) {
			t.Fatalf("Stat(%q): expected ErrPathTraversal, got %v", k, err)
		}
		if err := store.Delete(ctx, k); !errors.Is(err, storage.ErrPathTraversal) {
			t.Fatalf("Delete(%q): expected ErrPathTraversal, got %v", k, err)
		}
	}

	// Symlink escaping root directory (file symlink).
	escapeLink := filepath.Join(store.Root(), "escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Fatalf("Symlink file: %v", err)
	}
	if _, _, err := store.Get(ctx, "escape.txt"); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("Get(escape.txt): expected ErrPathTraversal, got %v", err)
	}
	if _, err := store.Stat(ctx, "escape.txt"); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("Stat(escape.txt): expected ErrPathTraversal, got %v", err)
	}
	if _, err := store.Put(ctx, "escape.txt", strings.NewReader("overwrite"), storage.PutOptions{}); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("Put(escape.txt): expected ErrPathTraversal, got %v", err)
	}

	// Symlink escaping root directory (directory symlink).
	escapeDir := filepath.Join(store.Root(), "escape-dir")
	if err := os.Symlink(outside, escapeDir); err != nil {
		t.Fatalf("Symlink dir: %v", err)
	}
	if _, err := store.Put(ctx, "escape-dir/pwned.txt", strings.NewReader("x"), storage.PutOptions{}); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("Put(escape-dir/pwned.txt): expected ErrPathTraversal, got %v", err)
	}
	if _, _, err := store.Get(ctx, "escape-dir/secret.txt"); !errors.Is(err, storage.ErrPathTraversal) {
		t.Fatalf("Get(escape-dir/secret.txt): expected ErrPathTraversal, got %v", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	ctx := context.Background()
	store, err := local.New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("worker/%02d/data.txt", id)
			body := fmt.Sprintf("payload-%d", id)

			if _, err := store.Put(ctx, key, strings.NewReader(body), storage.PutOptions{}); err != nil {
				t.Errorf("Put(%s): %v", key, err)
				return
			}
			rc, _, err := store.Get(ctx, key)
			if err != nil {
				t.Errorf("Get(%s): %v", key, err)
				return
			}
			got, _ := io.ReadAll(rc)
			_ = rc.Close()
			if string(got) != body {
				t.Errorf("Get(%s): got %q, want %q", key, string(got), body)
			}
			if _, err := store.List(ctx, "worker/"); err != nil {
				t.Errorf("List: %v", err)
			}
			if err := store.Delete(ctx, key); err != nil {
				t.Errorf("Delete(%s): %v", key, err)
			}
		}(i)
	}
	wg.Wait()
}

func TestTenantStoreIntegration(t *testing.T) {
	base, err := local.New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := storage.NewTenantStore(base)

	ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
	ctxBeta := tenant.MustWithTenant(context.Background(), "beta")

	if _, err := ts.Put(context.Background(), "file.txt", strings.NewReader("nope"), storage.PutOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant without tenant, got %v", err)
	}

	info, err := ts.Put(ctxAcme, "invoices/2027.txt", strings.NewReader("acme-data"), storage.PutOptions{})
	if err != nil {
		t.Fatalf("TenantStore.Put: %v", err)
	}
	if info.Key != "invoices/2027.txt" {
		t.Fatalf("expected stripped key, got %q", info.Key)
	}

	if _, err := ts.Stat(ctxBeta, "invoices/2027.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for beta tenant, got %v", err)
	}

	items, err := ts.List(ctxAcme, "invoices/")
	if err != nil {
		t.Fatalf("TenantStore.List: %v", err)
	}
	if len(items) != 1 || items[0].Key != "invoices/2027.txt" {
		t.Fatalf("unexpected TenantStore.List result: %+v", items)
	}
}

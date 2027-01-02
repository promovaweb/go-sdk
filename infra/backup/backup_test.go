package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, EncryptionKeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func testCtx(id string) context.Context {
	return tenant.MustWithTenant(context.Background(), id)
}

func TestCreateVerifyRestorePlain(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()
	bus := events.NewBus()
	defer bus.Close()

	sub, err := bus.Subscribe(ctx, EventSnapshotCreated)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	svc, err := NewService(store, WithEventBus(bus))
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "app.conf"), []byte("port=8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "skip.tmp"), []byte("ignore"), 0o600); err != nil {
		t.Fatal(err)
	}

	snap, err := svc.CreateSnapshot(
		ctx,
		"daily",
		DirSource{Dir: srcDir, Prefix: "cfg", Exclude: []string{"*.tmp"}},
		BytesSource{Path: "data/hello.txt", Data: []byte("hello world")},
		ReaderSource{Path: "data/stream.txt", Reader: strings.NewReader("stream payload")},
		SQLDumpSource{
			Path: "db/dump.sql",
			Dump: func(_ context.Context, w io.Writer) error {
				_, err := w.Write([]byte("CREATE TABLE t (id INT);\n"))
				return err
			},
		},
	)
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if snap.Encrypted {
		t.Fatalf("expected unencrypted snapshot")
	}
	if snap.ItemCount != 4 {
		t.Fatalf("got %d items, want 4", snap.ItemCount)
	}

	select {
	case ev := <-sub.Events():
		if ev.Topic != EventSnapshotCreated {
			t.Fatalf("unexpected topic: %s", ev.Topic)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for backup.snapshot.created event")
	}

	vr, err := svc.Verify(ctx, snap.ID)
	if err != nil || !vr.Valid {
		t.Fatalf("Verify failed: valid=%v err=%v", vr.Valid, err)
	}

	dryDir := filepath.Join(t.TempDir(), "dry")
	dryRes, err := svc.Restore(ctx, snap.ID, dryDir, RestoreOptions{DryRun: true})
	if err != nil {
		t.Fatalf("DryRun Restore: %v", err)
	}
	if !dryRes.DryRun || dryRes.FilesRestored != 4 {
		t.Fatalf("unexpected dry run result: %+v", dryRes)
	}
	if _, err := os.Stat(dryDir); !os.IsNotExist(err) {
		t.Fatalf("dry run should not create targetDir")
	}

	restoreDir := filepath.Join(t.TempDir(), "restored")
	res, err := svc.Restore(ctx, snap.ID, restoreDir, RestoreOptions{})
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if res.FilesRestored != 4 {
		t.Fatalf("got %d restored files, want 4", res.FilesRestored)
	}

	got, err := os.ReadFile(filepath.Join(restoreDir, "cfg", "app.conf"))
	if err != nil || string(got) != "port=8080\n" {
		t.Fatalf("unexpected cfg/app.conf: %q err=%v", string(got), err)
	}
	if _, err := os.Stat(filepath.Join(restoreDir, "cfg", "skip.tmp")); !os.IsNotExist(err) {
		t.Fatalf("excluded file should not be present")
	}

	if _, err := svc.Restore(ctx, snap.ID, restoreDir, RestoreOptions{Overwrite: false}); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("expected ErrTargetExists, got %v", err)
	}
	if _, err := svc.Restore(ctx, snap.ID, restoreDir, RestoreOptions{Overwrite: true}); err != nil {
		t.Fatalf("Restore with Overwrite failed: %v", err)
	}
}

func TestEncryptionAndWrongKey(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()
	key := testKey(t)
	wrongKey := testKey(t)

	svc, err := NewService(store, WithEncryptionKey(key))
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	snap, err := svc.CreateSnapshot(ctx, "secret", BytesSource{Path: "secret.txt", Data: []byte("top-secret-data")})
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if !snap.Encrypted {
		t.Fatalf("expected encrypted snapshot")
	}

	vr, err := svc.Verify(ctx, snap.ID)
	if err != nil || !vr.Valid || !vr.Encrypted {
		t.Fatalf("Verify encrypted failed: %+v err=%v", vr, err)
	}

	wrongSvc, err := NewService(store, WithEncryptionKey(wrongKey))
	if err != nil {
		t.Fatalf("NewService wrong key: %v", err)
	}
	if _, err := wrongSvc.Verify(ctx, snap.ID); !errors.Is(err, ErrDecryptionFailed) {
		t.Fatalf("expected ErrDecryptionFailed, got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), string(wrongKey)) {
		t.Fatalf("error must never leak encryption key")
	}

	noKeySvc, err := NewService(store)
	if err != nil {
		t.Fatalf("NewService no key: %v", err)
	}
	if _, err := noKeySvc.Verify(ctx, snap.ID); !errors.Is(err, ErrEncryptionKeyRequired) {
		t.Fatalf("expected ErrEncryptionKeyRequired, got %v", err)
	}

	if _, err := NewService(store, WithEncryptionKey([]byte("short"))); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for short key, got %v", err)
	}
}

func TestVerifyDetectsCorruption(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()
	svc, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}

	snap, err := svc.CreateSnapshot(ctx, "check", BytesSource{Path: "file.txt", Data: []byte("clean")})
	if err != nil {
		t.Fatal(err)
	}

	// Overwrite stored archive with corrupted bytes.
	if _, err := store.Put(ctx, snap.Key, strings.NewReader("not-a-valid-tar-gz"), storage.PutOptions{
		Metadata: map[string]string{
			"snapshot_id": snap.ID,
			"name":        snap.Name,
			"tenant_id":   snap.TenantID,
		},
	}); err != nil {
		t.Fatal(err)
	}

	vr, err := svc.Verify(ctx, snap.ID)
	if !errors.Is(err, ErrCorruptedArchive) || vr.Valid {
		t.Fatalf("expected ErrCorruptedArchive, got valid=%v err=%v", vr.Valid, err)
	}
}

func TestRestoreRejectsPathTraversal(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()
	svc, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	manifestBytes, _ := json.Marshal(Manifest{Version: 1, SnapshotID: "evil", Items: []ManifestItem{}})
	_ = tw.WriteHeader(&tar.Header{Name: ManifestFileName, Mode: 0o600, Size: int64(len(manifestBytes)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(manifestBytes)

	evilData := []byte("owned")
	_ = tw.WriteHeader(&tar.Header{Name: "../../etc/passwd", Mode: 0o600, Size: int64(len(evilData)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(evilData)
	_ = tw.Close()
	_ = gw.Close()

	_, err = store.Put(ctx, "backups/acme/evil.tar.gz", bytes.NewReader(buf.Bytes()), storage.PutOptions{
		Metadata: map[string]string{
			"snapshot_id": "evil",
			"name":        "evil",
			"tenant_id":   "acme",
			"created_at":  time.Now().UTC().Format(time.RFC3339Nano),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Restore(ctx, "evil", filepath.Join(t.TempDir(), "out"), RestoreOptions{}); !errors.Is(err, ErrPathTraversal) {
		t.Fatalf("expected ErrPathTraversal, got %v", err)
	}
}

func TestApplyRetentionGFS(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()

	base := time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	current := base
	svc, err := NewService(store, WithClock(func() time.Time { return current }))
	if err != nil {
		t.Fatal(err)
	}

	// Create 6 snapshots across multiple days, weeks, and months.
	offsets := []int{0, 1, 2, 10, 25, 45}
	for i, daysAgo := range offsets {
		current = base.AddDate(0, 0, -daysAgo)
		if _, err := svc.CreateSnapshot(ctx, fmt.Sprintf("s%d", i), BytesSource{Path: "a.txt", Data: []byte("x")}); err != nil {
			t.Fatalf("CreateSnapshot %d: %v", i, err)
		}
	}

	res, err := svc.ApplyRetention(ctx, RetentionPolicy{
		KeepDaily:   2,
		KeepWeekly:  1,
		KeepMonthly: 1,
	})
	if err != nil {
		t.Fatalf("ApplyRetention: %v", err)
	}
	if res.Evaluated != 6 {
		t.Fatalf("evaluated=%d, want 6", res.Evaluated)
	}
	if len(res.Deleted) == 0 || len(res.Kept) == 0 {
		t.Fatalf("expected both kept and deleted snapshots: %+v", res)
	}

	remaining, err := svc.ListSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != len(res.Kept) {
		t.Fatalf("remaining=%d, want %d", len(remaining), len(res.Kept))
	}
}

func TestMissingTenantFailClosed(t *testing.T) {
	store := storage.NewMemoryStore()
	svc, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListSnapshots(context.Background()); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.CreateSnapshot(context.Background(), "x", BytesSource{Path: "a", Data: []byte("1")}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	ctx := testCtx("acme")
	store := storage.NewMemoryStore()
	svc, err := NewService(store, WithEncryptionKey(testKey(t)))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			snap, err := svc.CreateSnapshot(ctx, fmt.Sprintf("conc-%d", idx), BytesSource{
				Path: fmt.Sprintf("item-%d.txt", idx),
				Data: []byte("payload"),
			})
			if err != nil {
				t.Errorf("CreateSnapshot %d: %v", idx, err)
				return
			}
			if _, err := svc.Verify(ctx, snap.ID); err != nil {
				t.Errorf("Verify %d: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}

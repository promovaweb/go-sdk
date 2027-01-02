package tempdir

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewScopeAndCloseIdempotent(t *testing.T) {
	root := t.TempDir()
	mgr, err := NewManager(WithRoot(root), WithDefaultTTL(5*time.Minute))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	scope, err := mgr.NewScope(context.Background(), WithLabel("job-1"))
	if err != nil {
		t.Fatalf("NewScope: %v", err)
	}

	if scope.ID == "" || scope.Dir == "" || scope.Label != "job-1" {
		t.Fatalf("unexpected scope fields: %+v", scope)
	}

	if err := scope.Mkdir("sub/dir"); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := scope.WriteFile("sub/dir/hello.txt", []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	f, err := scope.CreateFile("raw.bin")
	if err != nil {
		t.Fatalf("CreateFile: %v", err)
	}
	if _, err := f.Write([]byte("1234")); err != nil {
		t.Fatalf("Write raw.bin: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close raw.bin: %v", err)
	}

	size, err := scope.SizeBytes()
	if err != nil {
		t.Fatalf("SizeBytes: %v", err)
	}
	if size != 9 {
		t.Fatalf("expected 9 bytes, got %d", size)
	}

	files, err := scope.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if len(files) != 2 || files[0] != "raw.bin" || files[1] != "sub/dir/hello.txt" {
		t.Fatalf("unexpected files: %v", files)
	}

	scopes, err := mgr.ListScopes()
	if err != nil {
		t.Fatalf("ListScopes: %v", err)
	}
	if len(scopes) != 1 || scopes[0].ID != scope.ID || scopes[0].Label != "job-1" {
		t.Fatalf("unexpected ListScopes: %+v", scopes)
	}

	if err := scope.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := scope.Close(); err != nil {
		t.Fatalf("second Close (idempotent): %v", err)
	}

	if _, err := os.Stat(scope.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected scope dir removed, stat err: %v", err)
	}

	if _, err := scope.Path("a.txt"); !errors.Is(err, ErrScopeClosed) {
		t.Fatalf("expected ErrScopeClosed on Path, got: %v", err)
	}
	if err := scope.WriteFile("a.txt", []byte("x"), 0o600); !errors.Is(err, ErrScopeClosed) {
		t.Fatalf("expected ErrScopeClosed on WriteFile, got: %v", err)
	}
	if _, err := scope.SizeBytes(); !errors.Is(err, ErrScopeClosed) {
		t.Fatalf("expected ErrScopeClosed on SizeBytes, got: %v", err)
	}
}

func TestWithScopeSuccessAndPanicRecovery(t *testing.T) {
	root := t.TempDir()
	mgr, err := NewManager(WithRoot(root))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	var capturedDir string
	err = mgr.WithScope(context.Background(), func(s *Scope) error {
		capturedDir = s.Dir
		return s.WriteFile("ok.txt", []byte("ok"), 0o600)
	}, WithLabel("ok-scope"))
	if err != nil {
		t.Fatalf("WithScope success: %v", err)
	}
	if _, err := os.Stat(capturedDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected dir removed after WithScope, got: %v", err)
	}

	var panicDir string
	err = mgr.WithScope(context.Background(), func(s *Scope) error {
		panicDir = s.Dir
		_ = s.WriteFile("before-panic.txt", []byte("boom"), 0o600)
		panic("unexpected failure")
	}, WithLabel("panic-scope"))
	if err == nil || !strings.Contains(err.Error(), "unexpected failure") {
		t.Fatalf("expected panic error, got: %v", err)
	}
	if _, err := os.Stat(panicDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected dir removed after panic, got: %v", err)
	}
}

func TestPathTraversalBlocked(t *testing.T) {
	mgr, err := NewManager(WithRoot(t.TempDir()))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	scope, err := mgr.NewScope(context.Background())
	if err != nil {
		t.Fatalf("NewScope: %v", err)
	}
	defer scope.Close()

	badPaths := []string{
		"../escape",
		"../../etc/passwd",
		"sub/../../escape.txt",
		"/etc/passwd",
		"bad\x00name.txt",
	}

	for _, rel := range badPaths {
		if _, err := scope.Path(rel); !errors.Is(err, ErrPathTraversal) {
			t.Errorf("Path(%q): expected ErrPathTraversal, got %v", rel, err)
		}
		if err := scope.WriteFile(rel, []byte("x"), 0o600); !errors.Is(err, ErrPathTraversal) {
			t.Errorf("WriteFile(%q): expected ErrPathTraversal, got %v", rel, err)
		}
		if _, err := scope.CreateFile(rel); !errors.Is(err, ErrPathTraversal) {
			t.Errorf("CreateFile(%q): expected ErrPathTraversal, got %v", rel, err)
		}
		if err := scope.Mkdir(rel); !errors.Is(err, ErrPathTraversal) {
			t.Errorf("Mkdir(%q): expected ErrPathTraversal, got %v", rel, err)
		}
	}
}

func TestQuotasMaxScopeAndMaxTotalBytes(t *testing.T) {
	mgr, err := NewManager(
		WithRoot(t.TempDir()),
		WithMaxScopeBytes(10),
		WithMaxTotalBytes(15),
	)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	s1, err := mgr.NewScope(context.Background())
	if err != nil {
		t.Fatalf("NewScope s1: %v", err)
	}
	defer s1.Close()

	s2, err := mgr.NewScope(context.Background())
	if err != nil {
		t.Fatalf("NewScope s2: %v", err)
	}
	defer s2.Close()

	// 8 bytes dentro do limite do escopo (10) e total (15).
	if err := s1.WriteFile("a.bin", bytes.Repeat([]byte("a"), 8), 0o600); err != nil {
		t.Fatalf("s1 WriteFile 8B: %v", err)
	}

	// +3 bytes ultrapassa MaxScopeBytes (10).
	if err := s1.WriteFile("b.bin", bytes.Repeat([]byte("b"), 3), 0o600); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected ErrQuotaExceeded for MaxScopeBytes, got: %v", err)
	}

	// Sobrescrever a.bin com 9 bytes deve funcionar (delta +1, total no escopo = 9 <= 10).
	if err := s1.WriteFile("a.bin", bytes.Repeat([]byte("a"), 9), 0o600); err != nil {
		t.Fatalf("s1 overwrite 9B: %v", err)
	}

	// s2 tentar gravar 7 bytes: 9 + 7 = 16 > MaxTotalBytes (15).
	if err := s2.WriteFile("c.bin", bytes.Repeat([]byte("c"), 7), 0o600); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected ErrQuotaExceeded for MaxTotalBytes, got: %v", err)
	}

	// s2 gravar 6 bytes: 9 + 6 = 15 <= MaxTotalBytes (15).
	if err := s2.WriteFile("c.bin", bytes.Repeat([]byte("c"), 6), 0o600); err != nil {
		t.Fatalf("s2 WriteFile 6B: %v", err)
	}
}

func TestCloseOnCancel(t *testing.T) {
	mgr, err := NewManager(WithRoot(t.TempDir()), WithCloseOnCancel(true))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	scope, err := mgr.NewScope(ctx)
	if err != nil {
		t.Fatalf("NewScope: %v", err)
	}
	dir := scope.Dir

	cancel()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected scope dir %s to be removed on context cancel", dir)
}

func TestGCCleanupWithoutClose(t *testing.T) {
	mgr, err := NewManager(WithRoot(t.TempDir()), WithCloseOnCancel(false))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	createLeakedScope := func() string {
		scope, err := mgr.NewScope(context.Background(), WithLabel("leaked"))
		if err != nil {
			t.Fatalf("NewScope: %v", err)
		}
		if err := scope.WriteFile("tmp.txt", []byte("gc-me"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		return scope.Dir
	}

	leakedDir := createLeakedScope()
	if _, err := os.Stat(leakedDir); err != nil {
		t.Fatalf("expected leakedDir to exist initially: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if _, err := os.Stat(leakedDir); errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("expected runtime.AddCleanup to remove %s after GC", leakedDir)
}

func TestSweepByTTLAndDeadPID(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	alivePIDs := map[int]bool{
		os.Getpid(): true,
		999999:      false,
	}

	mgr, err := NewManager(
		WithRoot(root),
		WithDefaultTTL(10*time.Minute),
		WithClock(func() time.Time { return now }),
		WithPIDChecker(func(pid int) bool { return alivePIDs[pid] }),
	)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	// 1. Escopo válido (não expirado, PID vivo)
	liveScope, err := mgr.NewScope(context.Background(), WithTTL(30*time.Minute), WithLabel("live"))
	if err != nil {
		t.Fatalf("NewScope live: %v", err)
	}
	defer liveScope.Close()
	if err := liveScope.WriteFile("keep.txt", []byte("keep"), 0o600); err != nil {
		t.Fatalf("WriteFile live: %v", err)
	}

	// 2. Escopo expirado por TTL
	expiredScope, err := mgr.NewScope(context.Background(), WithTTL(5*time.Minute), WithLabel("expired"))
	if err != nil {
		t.Fatalf("NewScope expired: %v", err)
	}
	if err := expiredScope.WriteFile("old.txt", []byte("12345"), 0o600); err != nil {
		t.Fatalf("WriteFile expired: %v", err)
	}

	// 3. Escopo órfão (PID morto simulado em disco)
	orphanDir := filepath.Join(root, "scope-orphan-deadpid")
	if err := os.MkdirAll(orphanDir, 0o700); err != nil {
		t.Fatalf("MkdirAll orphan: %v", err)
	}
	if err := writeScopeMeta(orphanDir, scopeMeta{
		ID:        "scope-orphan-deadpid",
		PID:       999999,
		CreatedAt: now,
		ExpiresAt: now.Add(1 * time.Hour),
		Label:     "orphan",
	}); err != nil {
		t.Fatalf("writeScopeMeta orphan: %v", err)
	}
	if err := os.WriteFile(filepath.Join(orphanDir, "data.bin"), []byte("123456"), 0o600); err != nil {
		t.Fatalf("WriteFile orphan: %v", err)
	}

	// Avança relógio 10 minutos: expiredScope vence; liveScope continua válido.
	now = now.Add(10 * time.Minute)

	report, err := mgr.Sweep(context.Background())
	if err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	if report.Scanned != 3 || report.Removed != 2 || report.Expired != 1 || report.Orphaned != 1 {
		t.Fatalf("unexpected SweepReport: %+v", report)
	}
	if report.ReclaimedBytes != 11 {
		t.Fatalf("expected 11 reclaimed bytes, got %d", report.ReclaimedBytes)
	}

	if _, err := os.Stat(liveScope.Dir); err != nil {
		t.Fatalf("expected liveScope dir to remain: %v", err)
	}
	if _, err := os.Stat(expiredScope.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected expiredScope dir removed, got: %v", err)
	}
	if _, err := os.Stat(orphanDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected orphanDir removed, got: %v", err)
	}

	stats := mgr.Stats()
	if stats.SweepsTotal != 1 || stats.SweptTotal != 2 || stats.ReclaimedBytes != 11 {
		t.Fatalf("unexpected Stats: %+v", stats)
	}
}

func TestStartReaper(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	var mu sync.Mutex

	mgr, err := NewManager(
		WithRoot(root),
		WithClock(func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return now
		}),
	)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	scope, err := mgr.NewScope(context.Background(), WithTTL(1*time.Minute))
	if err != nil {
		t.Fatalf("NewScope: %v", err)
	}
	dir := scope.Dir

	stop := mgr.StartReaper(context.Background(), 20*time.Millisecond)
	defer stop()

	mu.Lock()
	now = now.Add(2 * time.Minute)
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			stop()
			if mgr.Stats().SweepsTotal == 0 {
				t.Fatalf("expected SweepsTotal > 0")
			}
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("expected StartReaper to remove expired scope %s", dir)
}

func TestConcurrencyUnderRace(t *testing.T) {
	mgr, err := NewManager(
		WithRoot(t.TempDir()),
		WithMaxScopeBytes(1024),
		WithMaxTotalBytes(64*1024),
	)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := mgr.WithScope(context.Background(), func(s *Scope) error {
				for j := range 5 {
					name := fmt.Sprintf("w%d/f%d.txt", idx, j)
					if err := s.WriteFile(name, []byte("concurrent-payload"), 0o600); err != nil {
						return err
					}
				}
				_, err := s.Files()
				return err
			}, WithLabel(fmt.Sprintf("worker-%d", idx)))
			if err != nil {
				errCh <- err
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent worker error: %v", err)
	}

	stats := mgr.Stats()
	if stats.CreatedTotal != workers || stats.ClosedTotal != workers || stats.ActiveScopes != 0 {
		t.Fatalf("unexpected final stats: %+v", stats)
	}
}

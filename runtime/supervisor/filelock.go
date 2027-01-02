package supervisor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LockMetadata describes the diagnostic payload written inside an acquired lock file.
type LockMetadata struct {
	PID        int       `json:"pid"`
	AcquiredAt time.Time `json:"acquired_at"`
}

// FileLock represents an exclusive cross-process file lock protecting a local resource
// (such as an embedded SQLite database or state directory) from concurrent single-node execution.
type FileLock struct {
	mu         sync.Mutex
	path       string
	file       *os.File
	pid        int
	acquiredAt time.Time
	released   bool
}

var (
	inProcessLocksMu sync.Mutex
	inProcessLocks   = make(map[string]struct{})
)

// Acquire attempts to obtain an exclusive non-blocking cross-process lock at path.
// It returns ErrLockHeld if another process or an active FileLock handle in the current process
// already holds the lock.
func Acquire(path string) (*FileLock, error) {
	return TryAcquire(path)
}

// TryAcquire attempts to obtain an exclusive non-blocking cross-process lock at path.
// Upon acquisition, it truncates the lock file and writes the current PID and UTC timestamp.
// If the lock is already held, TryAcquire immediately returns ErrLockHeld without modifying the file.
func TryAcquire(path string) (*FileLock, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return nil, ErrInvalidLockPath
	}

	absPath, err := filepath.Abs(trimmed)
	if err != nil {
		return nil, fmt.Errorf("supervisor: resolve lock path %q: %w", trimmed, err)
	}
	cleanPath := filepath.Clean(absPath)

	if err := os.MkdirAll(filepath.Dir(cleanPath), 0o755); err != nil {
		return nil, fmt.Errorf("supervisor: create lock parent directory: %w", err)
	}

	// Guard within the same process first so identical normalized paths cannot stomp each other's fd
	// on platforms or filesystems with per-process POSIX lock semantics, while still pairing with OS flock.
	inProcessLocksMu.Lock()
	if _, held := inProcessLocks[cleanPath]; held {
		inProcessLocksMu.Unlock()
		return nil, fmt.Errorf("%w: %s", ErrLockHeld, cleanPath)
	}
	inProcessLocks[cleanPath] = struct{}{}
	inProcessLocksMu.Unlock()

	cleanupInProcess := func() {
		inProcessLocksMu.Lock()
		delete(inProcessLocks, cleanPath)
		inProcessLocksMu.Unlock()
	}

	f, err := os.OpenFile(cleanPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		cleanupInProcess()
		return nil, fmt.Errorf("supervisor: open lock file %q: %w", cleanPath, err)
	}

	if err := lockFileExclusiveNonBlocking(f); err != nil {
		_ = f.Close()
		cleanupInProcess()
		return nil, err
	}

	pid := os.Getpid()
	now := time.Now().UTC()
	meta := LockMetadata{
		PID:        pid,
		AcquiredAt: now,
	}
	payload, err := json.Marshal(meta)
	if err != nil {
		_ = unlockFile(f)
		_ = f.Close()
		cleanupInProcess()
		return nil, fmt.Errorf("supervisor: encode lock metadata: %w", err)
	}
	payload = append(payload, '\n')

	if err := f.Truncate(0); err == nil {
		_, _ = f.Seek(0, 0)
		_, _ = f.Write(payload)
		_ = f.Sync()
	}

	return &FileLock{
		path:       cleanPath,
		file:       f,
		pid:        pid,
		acquiredAt: now,
	}, nil
}

// Path returns the normalized absolute filesystem path of the lock file.
func (l *FileLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// PID returns the process ID recorded when the lock was acquired.
func (l *FileLock) PID() int {
	if l == nil {
		return 0
	}
	return l.pid
}

// AcquiredAt returns the UTC timestamp recorded when the lock was acquired.
func (l *FileLock) AcquiredAt() time.Time {
	if l == nil {
		return time.Time{}
	}
	return l.acquiredAt
}

// Release unlocks and closes the underlying OS file descriptor.
// Calling Release multiple times is safe and idempotent.
func (l *FileLock) Release() error {
	if l == nil {
		return nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.released {
		return nil
	}
	l.released = true

	var unlockErr error
	if l.file != nil {
		unlockErr = unlockFile(l.file)
		if closeErr := l.file.Close(); closeErr != nil && unlockErr == nil {
			unlockErr = closeErr
		}
		l.file = nil
	}

	inProcessLocksMu.Lock()
	delete(inProcessLocks, l.path)
	inProcessLocksMu.Unlock()

	return unlockErr
}

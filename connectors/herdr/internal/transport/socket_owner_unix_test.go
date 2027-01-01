//go:build unix

package transport

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// fakeFileInfo implements os.FileInfo for testing checkSocketOwnerWith branches.
type fakeFileInfo struct {
	// name is the file base name.
	name string
	// mode is the file mode and permission bits.
	mode fs.FileMode
	// sys is the underlying stat payload returned by Sys.
	sys any
}

// Name returns the file name.
func (f fakeFileInfo) Name() string { return f.name }

// Size returns zero for fake entries.
func (f fakeFileInfo) Size() int64 { return 0 }

// Mode returns the configured file mode.
func (f fakeFileInfo) Mode() fs.FileMode { return f.mode }

// ModTime returns the zero time.
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }

// IsDir reports whether mode has the directory bit set.
func (f fakeFileInfo) IsDir() bool { return f.mode.IsDir() }

// Sys returns the configured underlying stat value.
func (f fakeFileInfo) Sys() any { return f.sys }

// TestTransportUnixSocketAndProcessGroup verifies classifyUnixDialError
// default, checkSocketOwnerWith error/UID/parent-directory branches, and
// process-group signal helpers.
func TestTransportUnixSocketAndProcessGroup(t *testing.T) {
	t.Parallel()

	t.Run("classifyUnixDialError_default", func(t *testing.T) {
		t.Parallel()
		boom := errors.New("unexpected dial failure")
		err := classifyUnixDialError("/tmp/x.sock", boom)
		if !errors.Is(err, boom) {
			t.Fatalf("classifyUnixDialError(default) = %v, want boom", err)
		}
	})

	t.Run("checkSocketOwnerWith_all_branches", func(t *testing.T) {
		t.Parallel()
		uid := func() int { return 1000 }
		goodSock := fakeFileInfo{name: "s.sock", mode: os.ModeSocket | 0o600, sys: &syscall.Stat_t{Uid: 1000}}
		goodDir := fakeFileInfo{name: "dir", mode: os.ModeDir | 0o700, sys: &syscall.Stat_t{Uid: 1000}}

		// Lstat ErrNotExist.
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
			func(string) (os.FileInfo, error) { return goodDir, nil },
			uid,
		); !errors.Is(err, ErrSocketNotFound) {
			t.Fatalf("Lstat not exist = %v, want ErrSocketNotFound", err)
		}

		// Lstat ErrPermission.
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return nil, os.ErrPermission },
			func(string) (os.FileInfo, error) { return goodDir, nil },
			uid,
		); !errors.Is(err, ErrSocketPermission) {
			t.Fatalf("Lstat permission = %v, want ErrSocketPermission", err)
		}

		// Lstat generic error.
		genericErr := errors.New("io error")
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return nil, genericErr },
			func(string) (os.FileInfo, error) { return goodDir, nil },
			uid,
		); !errors.Is(err, genericErr) {
			t.Fatalf("Lstat generic = %v, want genericErr", err)
		}

		// Non-Stat_t Sys() on socket.
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) {
				return fakeFileInfo{name: "s.sock", mode: os.ModeSocket | 0o600, sys: "bad"}, nil
			},
			func(string) (os.FileInfo, error) { return goodDir, nil },
			uid,
		); !errors.Is(err, ErrSocketOwnerMismatch) {
			t.Fatalf("non-Stat_t socket = %v, want ErrSocketOwnerMismatch", err)
		}

		// Wrong socket UID.
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) {
				return fakeFileInfo{name: "s.sock", mode: os.ModeSocket | 0o600, sys: &syscall.Stat_t{Uid: 9999}}, nil
			},
			func(string) (os.FileInfo, error) { return goodDir, nil },
			uid,
		); !errors.Is(err, ErrSocketOwnerMismatch) {
			t.Fatalf("wrong socket UID = %v, want ErrSocketOwnerMismatch", err)
		}

		// Parent dir Stat error.
		dirErr := errors.New("stat dir failed")
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return goodSock, nil },
			func(string) (os.FileInfo, error) { return nil, dirErr },
			uid,
		); !errors.Is(err, dirErr) {
			t.Fatalf("parent Stat error = %v, want dirErr", err)
		}

		// Non-Stat_t Sys() on parent dir.
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return goodSock, nil },
			func(string) (os.FileInfo, error) {
				return fakeFileInfo{name: "dir", mode: os.ModeDir | 0o700, sys: "bad"}, nil
			},
			uid,
		); !errors.Is(err, ErrSocketOwnerMismatch) {
			t.Fatalf("non-Stat_t dir = %v, want ErrSocketOwnerMismatch", err)
		}

		// Wrong parent dir UID (neither euid nor root).
		if err := checkSocketOwnerWith("/tmp/s.sock",
			func(string) (os.FileInfo, error) { return goodSock, nil },
			func(string) (os.FileInfo, error) {
				return fakeFileInfo{name: "dir", mode: os.ModeDir | 0o700, sys: &syscall.Stat_t{Uid: 2000}}, nil
			},
			uid,
		); !errors.Is(err, ErrSocketOwnerMismatch) {
			t.Fatalf("wrong parent dir UID = %v, want ErrSocketOwnerMismatch", err)
		}
	})

	t.Run("configureProcessGroup_cancel_and_nonpositive_pid", func(t *testing.T) {
		t.Parallel()
		cmd := exec.CommandContext(context.Background(), "true")
		configureProcessGroup(cmd)

		// Cancel before Process is set returns nil.
		if err := cmd.Cancel(); err != nil {
			t.Fatalf("cmd.Cancel() with nil Process = %v, want nil", err)
		}

		// Cancel on ESRCH returns os.ErrProcessDone; other kill errors propagate.
		cmd2 := exec.CommandContext(context.Background(), "true")
		configureProcessGroupWith(cmd2, func(int, syscall.Signal) error { return syscall.ESRCH })
		cmd2.Process = &os.Process{Pid: 424242}
		if err := cmd2.Cancel(); !errors.Is(err, os.ErrProcessDone) {
			t.Fatalf("cmd2.Cancel(ESRCH) = %v, want os.ErrProcessDone", err)
		}

		cmd3 := exec.CommandContext(context.Background(), "true")
		configureProcessGroupWith(cmd3, func(int, syscall.Signal) error { return syscall.EPERM })
		cmd3.Process = &os.Process{Pid: 424242}
		if err := cmd3.Cancel(); !errors.Is(err, syscall.EPERM) {
			t.Fatalf("cmd3.Cancel(EPERM) = %v, want EPERM", err)
		}

		// Non-positive pid in terminateProcessGroup and killProcessGroup is a no-op.
		terminateProcessGroup(cmd, 0)
		killProcessGroup(cmd, 0)
	})
}

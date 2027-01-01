//go:build linux

package transport

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestVerifyPeerOwnerLinux verifies all branches of verifyPeerOwnerWith
// on Linux without connecting to any external daemon.
func TestVerifyPeerOwnerLinux(t *testing.T) {
	t.Parallel()

	// Non-UnixConn returns nil.
	c1, c2 := net.Pipe()
	defer func() { _ = c1.Close(); _ = c2.Close() }()
	if err := verifyPeerOwnerWith(c1, syscall.GetsockoptUcred, os.Geteuid); err != nil {
		t.Fatalf("verifyPeerOwnerWith(net.Pipe) = %v, want nil", err)
	}

	// Zero-value *net.UnixConn fails SyscallConn().
	if err := verifyPeerOwnerWith(&net.UnixConn{}, syscall.GetsockoptUcred, os.Geteuid); err == nil {
		t.Fatal("verifyPeerOwnerWith(zero UnixConn) = nil, want error")
	}

	// Real temporary Unix socket for Control error, GetsockoptUcred error, and UID mismatch.
	dir, err := os.MkdirTemp("/tmp", "lxp-*") //nolint:usetesting // macOS 104-byte Unix socket limit.
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s.sock")
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "unix", sock)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var d net.Dialer
	conn, err := d.DialContext(context.Background(), "unix", sock)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	// GetsockoptUcred error.
	sockBoom := errors.New("ucred failed")
	if err := verifyPeerOwnerWith(conn, func(_, _, _ int) (*syscall.Ucred, error) {
		return nil, sockBoom
	}, os.Geteuid); !errors.Is(err, sockBoom) {
		t.Fatalf("GetsockoptUcred err = %v, want sockBoom", err)
	}

	// UID mismatch.
	if err := verifyPeerOwnerWith(conn, func(_, _, _ int) (*syscall.Ucred, error) {
		return &syscall.Ucred{Uid: 12345}, nil
	}, func() int { return 99999 }); !errors.Is(err, ErrSocketOwnerMismatch) {
		t.Fatalf("UID mismatch = %v, want ErrSocketOwnerMismatch", err)
	}

	// Closed UnixConn triggers raw.Control error.
	_ = conn.Close()
	if err := verifyPeerOwnerWith(conn, syscall.GetsockoptUcred, os.Geteuid); err == nil {
		t.Fatal("verifyPeerOwnerWith(closed UnixConn) = nil, want Control error")
	}
}

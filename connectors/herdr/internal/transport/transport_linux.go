//go:build linux

package transport

import (
	"fmt"
	"net"
	"os"
	"syscall"
)

// verifyPeerOwner checks the connected Unix socket peer's effective UID using
// Linux SO_PEERCRED, closing the TOCTOU window between Lstat and connect.
func verifyPeerOwner(conn net.Conn) error {
	return verifyPeerOwnerWith(conn, syscall.GetsockoptUcred, os.Geteuid)
}

// verifyPeerOwnerWith runs verifyPeerOwner using injectable SO_PEERCRED and
// UID lookups for deterministic testing.
func verifyPeerOwnerWith(
	conn net.Conn,
	getsockoptUcred func(fd, level, opt int) (*syscall.Ucred, error),
	geteuid func() int,
) error {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return nil
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return fmt.Errorf("herdrcore: inspect unix socket peer: %w", err)
	}
	var cred *syscall.Ucred
	var sockErr error
	if ctrlErr := raw.Control(func(fd uintptr) {
		cred, sockErr = getsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); ctrlErr != nil {
		return fmt.Errorf("herdrcore: control unix socket peer: %w", ctrlErr)
	}
	if sockErr != nil {
		return fmt.Errorf("herdrcore: read SO_PEERCRED: %w", sockErr)
	}
	// #nosec G115 -- os.Geteuid() is non-negative on Linux.
	euid := uint32(geteuid())
	if cred.Uid != euid {
		return fmt.Errorf("%w: peer process uid %d does not match %d", ErrSocketOwnerMismatch, cred.Uid, euid)
	}
	return nil
}

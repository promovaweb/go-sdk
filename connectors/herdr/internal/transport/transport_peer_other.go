//go:build unix && !linux

package transport

import "net"

// verifyPeerOwner is a no-op on non-Linux Unix systems where SO_PEERCRED is
// not exposed by the Go standard library syscall package. Pre-dial protection
// relies on checkSocketOwner and private (0700) parent directories.
func verifyPeerOwner(_ net.Conn) error {
	return nil
}

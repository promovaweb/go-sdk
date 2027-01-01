//go:build !unix

package herdrcore

import (
	"context"
	"fmt"
	"net"
	"runtime"
)

// resolveDefaultSocketPath returns ErrUnsupportedPlatform on non-Unix systems
// (such as Windows, where herdr-core uses named pipes rather than Unix sockets).
func resolveDefaultSocketPath(_ string) (string, error) {
	return "", fmt.Errorf("%w: %s uses named pipes; connect with WithHCConnect or WithSSH", ErrUnsupportedPlatform, runtime.GOOS)
}

// probeUnixSocket always returns false on non-Unix platforms because direct
// Unix socket probing is unavailable.
func probeUnixSocket(_ context.Context, _ string) bool {
	return false
}

// dialRawUnix returns ErrUnsupportedPlatform on non-Unix systems.
func dialRawUnix(_ context.Context, _ string, _ bool) (net.Conn, error) {
	return nil, fmt.Errorf("%w: %s uses named pipes; connect with WithHCConnect or WithSSH", ErrUnsupportedPlatform, runtime.GOOS)
}

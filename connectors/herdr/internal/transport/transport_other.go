//go:build !unix

package transport

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// maxUnixSocketPath returns the conservative AF_UNIX path byte limit on
// non-Unix platforms (107 bytes on Windows).
func maxUnixSocketPath() int {
	return 107
}

// classifyUnixDialError maps dial errors on non-Unix platforms to the shared
// Unix socket sentinels when possible.
func classifyUnixDialError(path string, err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: %s: %w", ErrSocketNotFound, path, err)
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("%w: %s: %w", ErrSocketPermission, path, err)
	case strings.Contains(strings.ToLower(err.Error()), "refused"):
		return fmt.Errorf("%w: %s: %w", ErrSocketNotListening, path, err)
	default:
		return fmt.Errorf("herdrcore: dial unix socket %s: %w", path, err)
	}
}

// checkSocketOwner returns [ErrUnsupportedPlatform] on non-Unix systems where
// POSIX UID ownership checks are unavailable.
func checkSocketOwner(_ string) error {
	return fmt.Errorf("%w: socket owner check on %s", ErrUnsupportedPlatform, runtime.GOOS)
}

// verifyPeerOwner returns [ErrUnsupportedPlatform] on non-Unix systems.
func verifyPeerOwner(_ net.Conn) error {
	return fmt.Errorf("%w: peer owner check on %s", ErrUnsupportedPlatform, runtime.GOOS)
}

// configureProcessGroup is a no-op on non-Unix systems where POSIX process
// groups are unavailable.
func configureProcessGroup(_ *exec.Cmd) {}

// terminateProcessGroup falls back to killing the direct child on non-Unix
// systems.
func terminateProcessGroup(cmd *exec.Cmd, _ int) {
	killProcessGroup(cmd, 0)
}

// killProcessGroup kills the direct child process on non-Unix systems.
func killProcessGroup(cmd *exec.Cmd, _ int) {
	if cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}

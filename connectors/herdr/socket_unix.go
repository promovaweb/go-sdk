//go:build unix

package herdrcore

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

// resolveDefaultSocketPath implements herdr-core's Unix socket discovery order
// from docs/security.md: $XDG_RUNTIME_DIR/herdr-core/<session>.sock, then
// /run/user/<uid>/herdr-core/<session>.sock on Linux when that runtime dir
// exists, then the session state directory.
func resolveDefaultSocketPath(session string) (string, error) {
	return resolveDefaultSocketPathWith(session, os.Stat)
}

// resolveDefaultSocketPathWith resolves the default Unix socket path using
// statFn to check whether /run/user/<uid> exists.
func resolveDefaultSocketPathWith(session string, statFn func(string) (os.FileInfo, error)) (string, error) {
	sockName := session + ".sock"
	if xdgRuntime := strings.TrimSpace(os.Getenv(envXDGRuntimeDir)); xdgRuntime != "" && filepath.IsAbs(xdgRuntime) {
		return filepath.Join(xdgRuntime, "herdr-core", sockName), nil
	}
	if runtime.GOOS == "linux" {
		runUser := filepath.Join("/run/user", strconv.Itoa(os.Getuid()))
		if info, err := statFn(runUser); err == nil && info.IsDir() {
			return filepath.Join(runUser, "herdr-core", sockName), nil
		}
	}
	stateDir, err := stateDirForSession(session)
	if err != nil {
		return "", err
	}
	return filepath.Join(stateDir, sockName), nil
}

// probeUnixSocket tests whether a core is already accepting connections at
// socketPath without sending any RPC messages or starting a new core.
func probeUnixSocket(ctx context.Context, socketPath string) bool {
	if socketPath == "" || ctx.Err() != nil {
		return false
	}
	probeCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(probeCtx, "unix", socketPath)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// dialRawUnix opens a raw Unix domain socket connection to socketPath after
// validating path length and, when verifyOwner is true, socket ownership and
// parent directory permissions. Used for binary framed attach streams.
func dialRawUnix(ctx context.Context, socketPath string, verifyOwner bool) (net.Conn, error) {
	if strings.TrimSpace(socketPath) == "" {
		return nil, fmt.Errorf("%w: unix socket path is required", ErrInvalidParams)
	}
	maxLen := len(syscall.RawSockaddrUnix{}.Path) - 1
	if len(socketPath) > maxLen {
		return nil, fmt.Errorf("%w: %d bytes exceeds platform limit of %d", ErrSocketPathTooLong, len(socketPath), maxLen)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if verifyOwner {
		if err := transport.CheckSocketOwner(socketPath); err != nil {
			return nil, translateDialError(err, socketPath)
		}
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
	if err != nil {
		return nil, translateRawUnixDialError(socketPath, err)
	}
	return conn, nil
}

// translateRawUnixDialError maps raw Unix socket dial errors to package sentinels.
func translateRawUnixDialError(path string, err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOENT), errors.Is(err, syscall.ECONNREFUSED):
		return fmt.Errorf("%w at %s: %w", ErrCoreNotRunning, path, err)
	case errors.Is(err, os.ErrPermission), errors.Is(err, syscall.EACCES), errors.Is(err, syscall.EPERM):
		return fmt.Errorf("%w at %s: %w", ErrSocketPermission, path, err)
	default:
		return fmt.Errorf("herdrcore: connect %s: %w", path, err)
	}
}

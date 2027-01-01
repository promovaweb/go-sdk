package herdrcore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultSession is the default herdr-core session name used when HC_SESSION
// and WithSession are not specified.
const DefaultSession = "default"

// validateSessionName rejects empty names, whitespace, control characters, path
// separators, and traversal segments so session names can safely form socket
// filenames.
func validateSessionName(session string) error {
	if session == "" {
		return fmt.Errorf("%w: session name must not be empty", ErrInvalidParams)
	}
	if strings.ContainsAny(session, "/\\\x00") || session == "." || session == ".." || strings.Contains(session, "..") {
		return fmt.Errorf("%w: invalid session name %q", ErrInvalidParams, session)
	}
	for _, r := range session {
		if r <= 0x20 || r == 0x7f {
			return fmt.Errorf("%w: invalid session name %q", ErrInvalidParams, session)
		}
	}
	return nil
}

// ResolveSocketPath returns the default herdr-core Unix socket path for the
// given session using the standard herdr-core resolution rules:
//
//  1. If HC_SOCKET is set in the environment, its value is returned directly.
//  2. Session defaults to HC_SESSION if set, otherwise "default".
//  3. On Unix, uses $XDG_RUNTIME_DIR/herdr-core/<session>.sock when
//     XDG_RUNTIME_DIR is an absolute path.
//  4. Otherwise on Linux, uses /run/user/<uid>/herdr-core/<session>.sock if
//     /run/user/<uid> exists.
//  5. Otherwise falls back to $XDG_STATE_HOME/herdr-core/<session>/<session>.sock
//     (or $HOME/.local/state/herdr-core/<session>/<session>.sock).
//
// On Windows, ResolveSocketPath returns [ErrUnsupportedPlatform] because
// herdr-core uses named pipes rather than Unix sockets.
func ResolveSocketPath(session string) (string, error) {
	if sock := strings.TrimSpace(os.Getenv(envSocket)); sock != "" {
		return sock, nil
	}
	if session == "" {
		session = strings.TrimSpace(os.Getenv(envSession))
	}
	if session == "" {
		session = DefaultSession
	}
	if err := validateSessionName(session); err != nil {
		return "", err
	}
	return resolveDefaultSocketPath(session)
}

// resolveSocketPathForSession resolves the default Unix socket path for a
// specific session without consulting HC_SOCKET.
func resolveSocketPathForSession(session string) (string, error) {
	if session == "" {
		session = DefaultSession
	}
	if err := validateSessionName(session); err != nil {
		return "", err
	}
	return resolveDefaultSocketPath(session)
}

// stateDirForSession returns the Unix state directory for a herdr-core session
// following XDG_STATE_HOME or ~/.local/state.
func stateDirForSession(session string) (string, error) {
	if xdgState := strings.TrimSpace(os.Getenv(envXDGStateHome)); xdgState != "" && filepath.IsAbs(xdgState) {
		return filepath.Join(xdgState, "herdr-core", session), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("herdrcore: resolve home directory for state path: %w", err)
	}
	return filepath.Join(home, ".local", "state", "herdr-core", session), nil
}

//go:build unix

package transport

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// maxUnixSocketPath returns the maximum byte length allowed in sockaddr_un.Path
// on this Unix platform (excluding the trailing NUL byte).
func maxUnixSocketPath() int {
	return len(syscall.RawSockaddrUnix{}.Path) - 1
}

// classifyUnixDialError maps Unix domain socket dial errors to clear sentinel
// errors distinguishing missing path, non-listening socket, and permission
// denial.
func classifyUnixDialError(path string, err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOENT):
		return fmt.Errorf("%w: %s: %w", ErrSocketNotFound, path, err)
	case errors.Is(err, syscall.ECONNREFUSED):
		return fmt.Errorf("%w: %s: %w", ErrSocketNotListening, path, err)
	case errors.Is(err, os.ErrPermission), errors.Is(err, syscall.EACCES), errors.Is(err, syscall.EPERM):
		return fmt.Errorf("%w: %s: %w", ErrSocketPermission, path, err)
	default:
		return fmt.Errorf("herdrcore: dial unix socket %s: %w", path, err)
	}
}

// checkSocketOwner verifies via Lstat that path is a Unix domain socket (not a
// symlink or regular file), is owned by the current effective user, is not
// world-writable, and sits in a parent directory that other users cannot
// tamper with (allowing world-writable directories only when owned by root or
// the current user with the sticky bit set).
func checkSocketOwner(path string) error {
	return checkSocketOwnerWith(path, os.Lstat, os.Stat, os.Geteuid)
}

// checkSocketOwnerWith runs checkSocketOwner using injectable filesystem and
// UID lookups for deterministic security-check testing.
func checkSocketOwnerWith(
	path string,
	lstatFn func(string) (os.FileInfo, error),
	statFn func(string) (os.FileInfo, error),
	geteuidFn func() int,
) error {
	info, err := lstatFn(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %s: %w", ErrSocketNotFound, path, err)
		}
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w: %s: %w", ErrSocketPermission, path, err)
		}
		return fmt.Errorf("herdrcore: lstat unix socket %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s is a symbolic link", ErrSocketOwnerMismatch, path)
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("%w: %s is not a unix socket", ErrSocketOwnerMismatch, path)
	}
	if info.Mode().Perm()&0o002 != 0 {
		return fmt.Errorf("%w: %s is world-writable (%04o)", ErrSocketOwnerMismatch, path, info.Mode().Perm())
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("%w: cannot read owner of %s", ErrSocketOwnerMismatch, path)
	}
	// #nosec G115 -- os.Geteuid() is non-negative on Unix systems.
	euid := uint32(geteuidFn())
	if euid != stat.Uid {
		return fmt.Errorf("%w: %s is owned by uid %d, expected %d", ErrSocketOwnerMismatch, path, stat.Uid, euid)
	}

	// Verify the parent directory cannot be manipulated by other local users.
	dir := filepath.Dir(path)
	dirInfo, err := statFn(dir)
	if err != nil {
		return fmt.Errorf("herdrcore: stat parent directory %s: %w", dir, err)
	}
	dirStat, ok := dirInfo.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("%w: cannot read owner of directory %s", ErrSocketOwnerMismatch, dir)
	}
	if dirStat.Uid != euid && dirStat.Uid != 0 {
		return fmt.Errorf("%w: parent directory %s is owned by uid %d", ErrSocketOwnerMismatch, dir, dirStat.Uid)
	}
	if dirInfo.Mode().Perm()&0o022 != 0 && dirInfo.Mode()&os.ModeSticky == 0 {
		return fmt.Errorf("%w: parent directory %s is group- or world-writable without sticky bit (%04o)", ErrSocketOwnerMismatch, dir, dirInfo.Mode().Perm())
	}
	return nil
}

// configureProcessGroup places cmd in its own process group so staged shutdown
// terminates the child and every descendant it spawned.
func configureProcessGroup(cmd *exec.Cmd) {
	configureProcessGroupWith(cmd, syscall.Kill)
}

// configureProcessGroupWith configures cmd.SysProcAttr and cmd.Cancel using an
// injectable kill function for deterministic testing without signaling real
// unrelated PIDs.
func configureProcessGroupWith(cmd *exec.Cmd, killFn func(int, syscall.Signal) error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil || cmd.Process.Pid <= 0 {
			return nil
		}
		err := killFn(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

// terminateProcessGroup sends SIGTERM to the process group identified by pid.
func terminateProcessGroup(_ *exec.Cmd, pid int) {
	if pid <= 0 {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
}

// killProcessGroup sends SIGKILL to the process group identified by pid.
func killProcessGroup(_ *exec.Cmd, pid int) {
	if pid <= 0 {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
}

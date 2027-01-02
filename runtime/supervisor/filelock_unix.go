//go:build unix

package supervisor

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func lockFileExclusiveNonBlocking(f *os.File) error {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return fmt.Errorf("%w: %s", ErrLockHeld, f.Name())
		}
		return fmt.Errorf("supervisor: flock %q: %w", f.Name(), err)
	}
	return nil
}

func unlockFile(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_UN); err != nil {
		return fmt.Errorf("supervisor: funlock %q: %w", f.Name(), err)
	}
	return nil
}

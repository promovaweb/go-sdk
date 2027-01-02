//go:build !unix

package supervisor

import (
	"fmt"
	"os"
)

// On non-Unix platforms without syscall.Flock, TryAcquire uses an adjacent exclusive marker file
// alongside in-process tracking so stdlib-only builds compile cleanly everywhere without CGO.
func lockFileExclusiveNonBlocking(f *os.File) error {
	markerPath := f.Name() + ".lock"
	mf, err := os.OpenFile(markerPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("%w: %s", ErrLockHeld, f.Name())
		}
		return fmt.Errorf("supervisor: acquire lock marker %q: %w", markerPath, err)
	}
	_ = mf.Close()
	return nil
}

func unlockFile(f *os.File) error {
	markerPath := f.Name() + ".lock"
	if err := os.Remove(markerPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("supervisor: remove lock marker %q: %w", markerPath, err)
	}
	return nil
}

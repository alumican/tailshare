//go:build !windows

package state

import (
	"os"
	"syscall"
)

// Lock holds the state directory's lock until unlock is called, waiting for it if another tailshare
// has it. Shares take it while they choose a port and claim it, since tailscale serve --bg would
// replace another share's port without a word.
func Lock(dir string) (unlock func(), err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// The directory itself is locked, so there is no lock file to leave behind
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

//go:build windows

package state

import "os"

// Lock is not held on Windows: two shares that start at the same moment without --port could choose
// the same one there.
func Lock(dir string) (unlock func(), err error) {
	return func() {}, os.MkdirAll(dir, 0o755)
}

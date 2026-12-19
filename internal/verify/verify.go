// Package verify checks dumped files against camera sizes.
package verify

import (
	"fmt"
	"os"
)

// LocalSizeOK reports whether path exists and its size equals want.
func LocalSizeOK(path string, want uint64) (bool, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if fi.IsDir() {
		return false, fmt.Errorf("%s is a directory", path)
	}
	return uint64(fi.Size()) == want, nil
}

// Finalize moves tmp into dest after confirming tmp's size, then re-checks dest.
func Finalize(tmp, dest string, want uint64) error {
	fi, err := os.Stat(tmp)
	if err != nil {
		return fmt.Errorf("stat temp file: %w", err)
	}
	if uint64(fi.Size()) != want {
		return fmt.Errorf("temp size %d != expected %d", fi.Size(), want)
	}
	if err := os.Rename(tmp, dest); err != nil {
		return fmt.Errorf("rename into place: %w", err)
	}
	ok, err := LocalSizeOK(dest, want)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("destination size mismatch after rename: %s", dest)
	}
	return nil
}

// Package atomicfile replaces a file so that a crash leaves the old contents or
// the new, never a mixture (decisions 42 and 66): write a temporary file beside
// it, sync it, rename it over the target, and sync the directory.
package atomicfile

import (
	"os"
	"path/filepath"
)

// WriteFile replaces the file at path with data. The temporary file is created
// with mode 0600, so the result is readable by its owner only, with one
// exception: with tmp set, a file of that name that already exists keeps its
// mode, and the rename carries that mode to path.
// With tmp empty it writes through a uniquely named temporary file in the same
// directory, which suits writers in several processes. With tmp set it writes
// through the file of that name, which the caller must keep to one writer at a
// time, and which a crash leaves behind at most once. Either way the temporary
// file is removed if anything fails before the rename completes, and the
// directory is synced once the rename has.
func WriteFile(path string, data []byte, tmp string) error {
	var f *os.File
	var err error
	if tmp == "" {
		f, err = os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*") // mode 0600
	} else {
		f, err = os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	}
	if err != nil {
		return err
	}
	tmp = f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return SyncDir(filepath.Dir(path))
}

// SyncDir flushes the directory dir, so that a file created, renamed or removed
// in it survives a crash.
func SyncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

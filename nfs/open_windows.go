// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import (
	"os"
	"syscall"
)

// openShared opens path for reading and lets others rename, replace or delete
// it meanwhile, as they can on Unix. os.Open does not share the file for
// deletion, so a handle kept in the cache would block all three.
func openShared(path string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// openForRead opens path for one READ; release closes it. No handle is kept
// between reads: Windows refuses to rename a file over one that is open, even
// one shared for deletion, so a cached handle would stop an editor or
// re-encode from replacing a track a deck had lately read.
func (c *fileCache) openForRead(path string) (f *os.File, release func(), err error) {
	f, err = openShared(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { f.Close() }, nil
}

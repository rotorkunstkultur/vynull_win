// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package nfs

import "os"

// openShared opens path for reading; the file can be renamed, replaced or
// deleted while it is open.
func openShared(path string) (*os.File, error) { return os.Open(path) }

// openForRead returns path's cached open file for one READ; call release when
// done with it. The cache owns the file, so release does nothing.
func (c *fileCache) openForRead(path string) (f *os.File, release func(), err error) {
	f, err = c.get(path)
	return f, func() {}, err
}

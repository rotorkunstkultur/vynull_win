// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package nfs

import "path/filepath"

// childPath resolves a LOOKUP of name in the directory dir, and reports whether
// the result is inside the export root.
func childPath(root, dir, name string) (string, bool) {
	p := filepath.Join(dir, name)
	return p, within(root, p)
}

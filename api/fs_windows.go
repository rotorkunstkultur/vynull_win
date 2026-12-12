// SPDX-License-Identifier: GPL-3.0-or-later

package api

// systemRoots lists every drive letter's root. The caller drops the ones that
// don't exist or have no medium.
func systemRoots() []string {
	roots := make([]string, 0, 26)
	for d := 'A'; d <= 'Z'; d++ {
		roots = append(roots, string(d)+`:\`)
	}
	return roots
}

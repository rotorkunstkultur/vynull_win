// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package api

// systemRoots are the places removable and extra disks are mounted.
func systemRoots() []string {
	return []string{"/media", "/mnt", "/run/media"}
}

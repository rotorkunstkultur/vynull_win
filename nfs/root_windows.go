// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import "path/filepath"

// childPath resolves a LOOKUP of name in the directory dir, and reports whether
// the result is inside the export root.
//
// The root "/" (library mode, filepath.Clean'ed to `\`) stands for the whole
// machine, as it does on Linux. Windows has no single directory above its
// drives, so a single letter looked up in it is that drive: a deck asks for
// "/C/Music/a.mp3" as "C", "Music", "a.mp3".
func childPath(root, dir, name string) (string, bool) {
	if root == `\` {
		if dir == root && len(name) == 1 && filepath.VolumeName(name+":") != "" &&
			(name[0]|0x20) >= 'a' && (name[0]|0x20) <= 'z' {
			return name + `:\`, true
		}
		return filepath.Join(dir, name), true
	}
	p := filepath.Join(dir, name)
	return p, within(root, p)
}

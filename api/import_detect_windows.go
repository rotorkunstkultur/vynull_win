// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// documentsDirs lists the places Traktor's Documents folder can be: the one
// Windows reports, which may be redirected (OneDrive, another drive), and
// %USERPROFILE%\Documents, where an older collection may have stayed behind.
// A variable so tests can point it elsewhere.
var documentsDirs = func() []string {
	var dirs []string
	if d, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil {
		dirs = append(dirs, d)
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, "Documents"))
	}
	return dirs
}

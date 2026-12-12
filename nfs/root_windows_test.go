// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// substDrive makes dir a drive of its own for the length of the test and
// returns its name ("Z:"), so that the test needs no second disk.
func substDrive(t *testing.T, dir string) string {
	t.Helper()
	for l := 'Z'; l > 'C'; l-- {
		drive := string(l) + ":"
		if _, err := os.Stat(drive + `\`); err == nil {
			continue
		}
		if exec.Command("subst", drive, dir).Run() != nil {
			continue
		}
		t.Cleanup(func() {
			if out, err := exec.Command("subst", drive, "/d").CombinedOutput(); err != nil {
				t.Errorf("subst %s /d: %v: %s", drive, err, out)
			}
		})
		return drive
	}
	t.Fatal("no drive letter could be substituted")
	return ""
}

// TestReadFromTwoDrives reads files on two drives under the library-mode root
// by the paths a deck gets for them.
func TestReadFromTwoDrives(t *testing.T) {
	first := filepath.Join(t.TempDir(), "a.mp3")
	writeFile(t, first)
	second := t.TempDir()
	writeFile(t, filepath.Join(second, "Sets", "b.mp3"))
	drive := substDrive(t, second)

	c := testClient(t, "/")
	for _, path := range []string{deckForm(first), deckForm(drive + `\Sets\b.mp3`)} {
		if got, err := c.ReadFile("/C/", path); err != nil || string(got) != "audio" {
			t.Errorf("read %s: %q, %v", path, got, err)
		}
	}
	// A drive is its letter alone, and ".." does not lead from one to another.
	for _, path := range []string{drive + "/Sets/b.mp3", "/" + drive[:1] + "/../" + deckForm(first)} {
		if got, err := c.ReadFile("/C/", path); !notFound(err) {
			t.Errorf("read %s: %q, %v; want not found", path, got, err)
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Without a music dir a track on a network share is flagged, as no deck path
// can name it. No share is needed: the flag comes from the path alone.
func TestUnservableOnShare(t *testing.T) {
	db := filepath.Join(t.TempDir(), "library.json")
	lib := New()
	lib.SetDBPath(db)
	shares := []string{`\\nas\share\x.mp3`, "//nas/share/y.mp3", `\\?\C:\Music\z.mp3`}
	for _, p := range shares {
		lib.AddTrack(&Track{FilePath: p})
	}
	lib.AddTrack(&Track{FilePath: `C:\Music\a.mp3`})
	for _, tr := range lib.Tracks() {
		if want := tr.FilePath != `C:\Music\a.mp3`; tr.Unservable != want {
			t.Errorf("%s: Unservable = %v, want %v", tr.FilePath, tr.Unservable, want)
		}
	}
	lib.Close()

	// They are warned about again when the saved library is loaded.
	var logged bytes.Buffer
	log.SetOutput(&logged)
	lib = New()
	lib.SetDBPath(db)
	log.SetOutput(os.Stderr)
	defer lib.Close()
	if !strings.Contains(logged.String(), "3 track(s) on network shares") {
		t.Errorf("no warning after restart: %q", logged.String())
	}

	// Remapped to a mapped drive, the track can be loaded.
	lib.RemapPaths(`\\nas\share`, "Z:")
	for _, tr := range lib.Tracks() {
		if strings.HasPrefix(tr.FilePath, "Z:") && tr.Unservable {
			t.Errorf("%s: still flagged", tr.FilePath)
		}
	}
	if lib.TrackByPath(`Z:\x.mp3`) == nil {
		t.Error("share path was not remapped")
	}
}

// A music dir on a share is exported itself, so its tracks are served.
func TestServableInShareMusicDir(t *testing.T) {
	lib := New()
	lib.UseOverlay(filepath.Join(t.TempDir(), "edits.json"), `\\nas\share\music`)
	defer lib.Close()
	lib.AddTrack(&Track{FilePath: `\\nas\share\music\a.mp3`})
	lib.AddTrack(&Track{FilePath: `\\nas\share\other\b.mp3`})
	for _, tr := range lib.Tracks() {
		if want := strings.Contains(tr.FilePath, "other"); tr.Unservable != want {
			t.Errorf("%s: Unservable = %v, want %v", tr.FilePath, tr.Unservable, want)
		}
	}
}

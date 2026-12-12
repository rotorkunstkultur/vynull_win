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

// A track outside the music dir is flagged, however it gets there.
func TestUnservableOutsideMusicDir(t *testing.T) {
	music, other := t.TempDir(), t.TempDir()
	overlay := filepath.Join(t.TempDir(), "edits.json")
	in := filepath.Join(music, "a.mp3")
	out := filepath.Join(other, "x.mp3")

	build := func() *Library {
		lib := New()
		lib.AddTrack(&Track{FilePath: in})
		lib.UseOverlay(overlay, music)
		return lib
	}
	check := func(lib *Library, path string, want bool) {
		t.Helper()
		tr := lib.TrackByPath(path)
		if tr == nil {
			t.Fatalf("no track %s", path)
		}
		if tr.Unservable != want {
			t.Errorf("%s: Unservable = %v, want %v", path, tr.Unservable, want)
		}
	}

	lib := build()
	check(lib, in, false)
	lib.AddTrack(&Track{FilePath: out})
	check(lib, out, true)
	// A sibling whose name starts with the music dir's, and a drive path.
	for _, p := range []string{music + "2/b.mp3", "Q:/other/x.mp3"} {
		lib.AddTrackBulk(&Track{FilePath: p})
		check(lib, p, true)
	}
	lib.FinalizeBulk()
	lib.Close()

	// The added tracks are still flagged and warned about after a restart.
	var logged bytes.Buffer
	log.SetOutput(&logged)
	lib = build()
	log.SetOutput(os.Stderr)
	defer lib.Close()
	check(lib, out, true)
	if !strings.Contains(logged.String(), "3 track(s) outside the music dir") {
		t.Errorf("no warning after restart: %q", logged.String())
	}

	// The flag follows the path.
	moved := filepath.Join(music, "sub", "x.mp3")
	id := lib.TrackByPath(out).ID
	if err := lib.Update(id, func(tr *Track) error { tr.FilePath = moved; return nil }); err != nil {
		t.Fatal(err)
	}
	check(lib, moved, false)
	lib.RemapPaths(music, other)
	check(lib, filepath.Join(other, "sub", "x.mp3"), true)
}

// Without a music dir every track is served.
func TestServableInLibraryMode(t *testing.T) {
	lib := New()
	lib.AddTrack(&Track{FilePath: filepath.Join(t.TempDir(), "a.mp3")})
	if lib.Tracks()[0].Unservable {
		t.Error("flagged in library mode")
	}
}

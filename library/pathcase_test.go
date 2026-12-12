// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"runtime"
	"testing"
)

// Windows finds a file in any casing, so remap and dedup do too.
func TestDrivePathsIgnoreCase(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("drive paths are Windows only")
	}
	lib := New()
	id := lib.AddTrackBulk(&Track{FilePath: `Q:\New\Über.mp3`})

	if tr := lib.TrackByPath("q:/new/über.MP3"); tr == nil || tr.ID != id {
		t.Errorf("TrackByPath in another casing: %+v, want track %d", tr, id)
	}
	if n, _ := lib.RemapPaths("q:/new", "R:/Moved"); n != 1 {
		t.Fatalf("remapped %d tracks, want 1", n)
	}
	if got, want := lib.Track(id).FilePath, `R:/Moved\Über.mp3`; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if n, _ := lib.RemapImported(PathRemap{From: "r:/MOVED/", To: "S:/x/"}, nil); n != 1 {
		t.Errorf("import remap changed %d tracks, want 1", n)
	}
}

// A remap whose new prefix differs from the old one only in case still applies.
func TestRemapApplyChangesCase(t *testing.T) {
	remap := PathRemap{From: "q:/music", To: "Q:/Music"}
	if runtime.GOOS != "windows" {
		remap = PathRemap{From: "/music", To: "/Music"}
	}
	if got, want := remap.Apply(remap.From+"/a.mp3"), remap.To+"/a.mp3"; got != want {
		t.Errorf("Apply = %q, want %q", got, want)
	}
}

// Other paths, and every path outside Windows, keep their case.
func TestPathsKeepCase(t *testing.T) {
	lib := New()
	lib.AddTrackBulk(&Track{FilePath: "/Music/a.mp3"})
	if tr := lib.TrackByPath("/music/a.mp3"); tr != nil {
		t.Errorf("found %q in another casing", tr.FilePath)
	}
	if runtime.GOOS != "windows" {
		lib.AddTrackBulk(&Track{FilePath: "Q:/New/a.mp3"})
		if tr := lib.TrackByPath("q:/new/a.mp3"); tr != nil {
			t.Errorf("found %q in another casing", tr.FilePath)
		}
	}
}

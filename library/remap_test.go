// SPDX-License-Identifier: GPL-3.0-or-later

package library

import "testing"

// api's library-wide remap skips the tracks in Placed, so the master.db import
// has to report them too.
func TestMasterDBImportReportsPlacedTracks(t *testing.T) {
	lib := New()
	dump := &MasterDBDump{Tracks: []masterDBTrack{{ID: "1", FilePath: "/Music/sub/sub/a.mp3"}}}
	remap := PathRemap{From: "/Music/sub/", To: "/Music/"}
	bundle, err := importMasterDBDump(lib, dump, remap)
	if err != nil {
		t.Fatal(err)
	}
	lib.RemapImported(remap, bundle.Placed)
	if lib.TrackByPath("/Music/sub/a.mp3") == nil {
		t.Errorf("track moved twice: %q", lib.Tracks()[0].FilePath)
	}
}

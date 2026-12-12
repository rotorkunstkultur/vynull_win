// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestImportTraktorGridMarker(t *testing.T) {
	nml := filepath.Join(t.TempDir(), "collection.nml")
	// The first track has two grid markers, the earlier one on pad 1 with its
	// own tempo; the second has one without, on no pad; the third has none.
	data := `<NML VERSION="19"><COLLECTION ENTRIES="3">
<ENTRY TITLE="a"><LOCATION DIR="/:m/:" FILE="a.mp3"></LOCATION><TEMPO BPM="120"></TEMPO>
<CUE_V2 TYPE="4" START="9000" HOTCUE="-1"><GRID BPM="130"></GRID></CUE_V2>
<CUE_V2 NAME="AutoGrid" TYPE="4" START="250.5" HOTCUE="0"><GRID BPM="128.5"></GRID></CUE_V2></ENTRY>
<ENTRY TITLE="b"><LOCATION DIR="/:m/:" FILE="b.mp3"></LOCATION><TEMPO BPM="140"></TEMPO>
<CUE_V2 TYPE="4" START="0" HOTCUE="-1"></CUE_V2></ENTRY>
<ENTRY TITLE="c"><LOCATION DIR="/:m/:" FILE="c.mp3"></LOCATION><TEMPO BPM="100"></TEMPO></ENTRY>
</COLLECTION></NML>`
	if err := os.WriteFile(nml, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	lib := NewLibrary(nil, nil)
	bundle, err := importTraktorNML(lib, nml, PathRemap{})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][2]float64{
		"/m/a.mp3": {128.5, 250.5},
		"/m/b.mp3": {140, 0},
		"/m/c.mp3": {0, 0},
	} {
		tr := lib.TrackByPath(path)
		if tr == nil {
			t.Fatalf("%s not imported", path)
		}
		if got := [2]float64{tr.GridBPM, tr.GridAnchorMs}; got != want {
			t.Errorf("%s: grid = %v, want %v", path, got, want)
		}
	}
	if len(bundle.Cues) != 1 || bundle.Cues[0].HotCue != 1 || bundle.Cues[0].TimeMs != 251 {
		t.Errorf("cues = %+v, want only the pad 1 grid marker", bundle.Cues)
	}
}

func TestTraktorGridNonFinite(t *testing.T) {
	for _, c := range []struct {
		grid, tempo, start, want float64
	}{
		{math.NaN(), 120, 10, 120}, // the track's tempo stands in
		{math.Inf(1), 120, 10, 120},
		{0, math.NaN(), 10, 0},
		{128, 120, math.NaN(), 0},
		{128, 120, math.Inf(-1), 0},
	} {
		e := &traktorEntry{Tempo: traktorTempo{BPM: c.tempo}, Cues: []traktorCue{{Type: traktorCueTypeGrid, Start: c.start}}}
		e.Cues[0].Grid.BPM = c.grid
		if bpm, _ := traktorGrid(e); bpm != c.want {
			t.Errorf("grid %v, tempo %v, start %v: BPM %v, want %v", c.grid, c.tempo, c.start, bpm, c.want)
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package analysis

import (
	"encoding/binary"
	"math"
	"testing"
)

// detected is a result as our own analysis leaves it: 120 BPM over 10 s.
func detected() *Result {
	r := &Result{CacheVersion: cacheVersion, BPM: 120, Duration: 10, GridDetected: true, GridOffsetMs: GridOffset()}
	for t := 100.0; t < 10000; t += 500 {
		r.Beats = append(r.Beats, t)
	}
	return r
}

// checkGrid verifies r has the 128 BPM grid with a downbeat at 1000 ms.
func checkGrid(t *testing.T, r *Result) {
	t.Helper()
	const period = 60000.0 / 128
	if r == nil || r.BPM != 128 || len(r.Beats) < 4 {
		t.Fatalf("no library grid: %+v", r)
	}
	// 1000 ms is two beats after the first one, at 62.5 ms.
	if r.Beats[0] != 1000-2*period || r.DownbeatIndex != 2 || r.Beats[r.DownbeatIndex] != 1000 {
		t.Errorf("first beat %v, downbeat index %d", r.Beats[0], r.DownbeatIndex)
	}
	// The blob a deck gets: beat 3 first, beat 1 at 1000 ms.
	if len(r.BeatGrid) < 20+3*16 {
		t.Fatalf("beat grid blob is %d bytes", len(r.BeatGrid))
	}
	first := binary.LittleEndian.Uint16(r.BeatGrid[20:])
	num := binary.LittleEndian.Uint16(r.BeatGrid[20+2*16:])
	ms := binary.LittleEndian.Uint32(r.BeatGrid[20+2*16+4:])
	if first != 3 || num != 1 || ms != 1000 {
		t.Errorf("blob: first beat %d, third beat %d at %d ms", first, num, ms)
	}
}

func TestLibraryGrid(t *testing.T) {
	const path = "/m/a.mp3"
	dir := t.TempDir()
	var bpm float64
	locked := false
	open := func() *Store {
		s := NewStoreWithCache(dir)
		s.LibraryGrid = func(uint32) (float64, float64) { return bpm, 1000 }
		s.SetKeep(func(uint32) bool { return locked })
		s.SetPath(1, path)
		return s
	}

	// An import after the analysis reaches the stored and the cached result.
	s := open()
	s.Set(1, detected())
	held := s.Get(1)
	bpm = 128
	checkGrid(t, s.Get(1))
	if held.BPM != 120 {
		t.Error("a result a reader holds changed under it")
	}
	locked = true // the grid is in the cache, so a lock keeps it
	checkGrid(t, open().Get(1))
	locked = false

	// A later analysis gets it too, and its caller sees it.
	s.Invalidate(1)
	r := detected()
	if !s.SetIfAbsent(1, r) {
		t.Fatal("not stored")
	}
	checkGrid(t, r)
	if r.isImported() {
		t.Error("taken for a rekordbox import, so it would never be re-analyzed")
	}

	// A hand-edited grid wins.
	edited := s.Get(1).CopyForEdit()
	edited.BPM, edited.GridEdited = 125, true
	s.Set(1, edited)
	for _, got := range []*Result{s.Get(1), open().Get(1)} {
		if got.BPM != 125 {
			t.Errorf("edited grid replaced: BPM %v", got.BPM)
		}
	}

	// So does a locked track's.
	locked = true
	s.Set(1, detected())
	if got := s.Get(1); got.BPM != 120 {
		t.Errorf("locked grid replaced: BPM %v", got.BPM)
	}
}

func TestLibraryGridRejectsNonFinite(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, grid := range [][2]float64{{nan, 0}, {inf, 0}, {128, nan}, {128, inf}, {128, -inf}} {
		s := NewStore()
		s.LibraryGrid = func(uint32) (float64, float64) { return grid[0], grid[1] }
		s.Set(1, detected())
		if got := s.Get(1); got.BPM != 120 {
			t.Errorf("grid %v applied: BPM %v", grid, got.BPM)
		}
	}
}

func TestSetGridFractionalLastSecond(t *testing.T) {
	// A 10.9 s track, which Duration calls 10 s: exactly, and from a cache
	// entry that only has the old grid to go by.
	for name, r := range map[string]*Result{
		"exact length": {BPM: 120, Duration: 10, DurationMs: 10900},
		"old grid":     {BPM: 120, Duration: 10, Beats: []float64{100, 600, 10600}},
	} {
		setGrid(r, 120, 0)
		if last := r.Beats[len(r.Beats)-1]; last != 10500 {
			t.Errorf("%s: last beat at %v ms, want 10500", name, last)
		}
	}
}

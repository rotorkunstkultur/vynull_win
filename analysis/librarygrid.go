// SPDX-License-Identifier: GPL-3.0-or-later

package analysis

import "math"

// librarygrid.go applies the beat grid a track brought with it from an imported
// library (Store.LibraryGrid) to the track's analysis. It replaces a detected
// or rekordbox grid, but never one edited by hand or a locked track's.

// minGridBPM and maxGridBPM bound the tempo of an imported grid; outside them
// it is taken for garbage and ignored.
const (
	minGridBPM = 20
	maxGridBPM = 500
)

// pendingGrid returns the library grid r should get but doesn't have yet.
func (s *Store) pendingGrid(trackID uint32, r *Result) (bpm, anchorMs float64, ok bool) {
	if s.LibraryGrid == nil || r == nil || r.GridEdited || r.Duration == 0 {
		return 0, 0, false
	}
	bpm, anchorMs = s.LibraryGrid(trackID)
	// Written so that a NaN tempo fails too. An anchor that isn't finite would
	// give beats that never reach the end of the track.
	if !(bpm >= minGridBPM && bpm <= maxGridBPM) || math.IsNaN(anchorMs) || math.IsInf(anchorMs, 0) {
		return 0, 0, false
	}
	if bpm == r.LibraryGridBPM && anchorMs == r.LibraryGridAnchorMs {
		return 0, 0, false
	}
	return bpm, anchorMs, !s.keeps(trackID)
}

// setGrid replaces r's grid with a constant-tempo one that has a downbeat at
// anchorMs. Phrases keep their beat numbers, and their times where they have
// them.
func setGrid(r *Result, bpm, anchorMs float64) {
	// Phrases without times get them from the grid they were made on.
	if len(r.Phrases) > 0 && r.Phrases[0].EndMs <= 0 {
		ph := append([]Phrase(nil), r.Phrases...)
		SetPhraseTimes(ph, r.Beats, r.BPM)
		r.Phrases = ph
	}
	period := 60000 / bpm
	first := math.Mod(anchorMs, period)
	if first < 0 {
		first += period
	}
	// Without the exact length, Duration is rounded down to a second, so go at
	// least as far as the grid being replaced did.
	end, last := r.DurationMs, 0.0
	if end == 0 {
		end = float64(r.Duration) * 1000
		if n := len(r.Beats); n > 0 {
			last = r.Beats[n-1]
		}
	}
	var beats []float64
	for i := 0; ; i++ {
		t := first + float64(i)*period
		if t >= end && t > last {
			break
		}
		beats = append(beats, t)
	}
	anchor := int(math.Round((anchorMs - first) / period))
	r.BPM = bpm
	r.Beats = beats
	r.DownbeatIndex = ((anchor % 4) + 4) % 4
	r.LibraryGridBPM, r.LibraryGridAnchorMs = bpm, anchorMs
	// The grid is no longer ours to shift by the user grid offset.
	r.GridDetected, r.GridOffsetMs = false, 0
	regenerateGrid(r)
}

// align brings a stored result up to date with the track's library grid and the
// user grid offset. Readers may hold r, so a changed copy replaces it rather
// than mutating it.
func (s *Store) align(trackID uint32, r *Result) *Result {
	bpm, anchorMs, ok := s.pendingGrid(trackID, r)
	if !ok {
		return s.alignGridOffset(trackID, r)
	}
	c := *r
	setGrid(&c, bpm, anchorMs)
	s.mu.Lock()
	current := s.results[trackID] == r
	if current {
		s.results[trackID] = &c
	}
	s.mu.Unlock()
	// Saved at once: locking the track would otherwise leave the old grid in
	// the cache, to come back after a restart.
	if current {
		s.Save(trackID)
	}
	return &c
}

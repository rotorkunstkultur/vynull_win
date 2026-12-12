// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

func TestParseBPMRange(t *testing.T) {
	ok := []struct {
		in     string
		lo, hi float64
	}{
		{"160-185", 160, 185},
		{" 160 - 185 ", 160, 185},
		{"88.5-176", 88.5, 176},
	}
	for _, c := range ok {
		lo, hi, err := parseBPMRange(c.in)
		if err != nil {
			t.Errorf("parseBPMRange(%q) unexpected error: %v", c.in, err)
			continue
		}
		if lo != c.lo || hi != c.hi {
			t.Errorf("parseBPMRange(%q) = %g-%g, want %g-%g", c.in, lo, hi, c.lo, c.hi)
		}
	}

	bad := []string{
		"174",      // single value (not yet supported — must be a range)
		"185-160",  // inverted
		"160-160",  // zero width
		"0-185",    // non-positive bound
		"fast-185", // non-numeric
		"160-",     // missing upper
		"",         // empty
	}
	for _, in := range bad {
		if _, _, err := parseBPMRange(in); err == nil {
			t.Errorf("parseBPMRange(%q) = nil error, want an error", in)
		}
	}
}

func TestBrowseRootDefaults(t *testing.T) {
	for goos, want := range map[string]string{
		"linux":   "--music-dir, your home, /media, /mnt, /run/media",
		"windows": "--music-dir, your home, every drive",
	} {
		if got := browseRootDefaults(goos); got != want {
			t.Errorf("browseRootDefaults(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestCheckLeftoverArgs(t *testing.T) {
	if err := checkLeftoverArgs(nil); err != nil {
		t.Errorf("no arguments: unexpected error: %v", err)
	}
	err := checkLeftoverArgs([]string{"3", "--data-dir", "x"})
	if err == nil {
		t.Fatal("leftover arguments: want an error")
	}
	for _, want := range []string{`"3"`, "quotes", "spaces"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

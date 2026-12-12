// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"slices"
	"strings"
)

// PathRemap replaces a path prefix. An importer applies it to each path as it
// reads it, so that importing the same collection again finds the tracks the
// last import remapped. The zero value changes nothing.
type PathRemap struct{ From, To string }

// Apply returns path with the From prefix replaced by To. A path that is
// already under To stays as it is when To itself starts with From (e.g.
// "/Music" to "/Music2"), so that applying the remap twice is the same as
// applying it once.
func (r PathRemap) Apply(path string) string {
	key, from, to := pathKey(path), pathKey(r.From), pathKey(r.To)
	if from == "" || to == "" || !strings.HasPrefix(key, from) {
		return path
	}
	if len(to) > len(from) && strings.HasPrefix(to, from) && strings.HasPrefix(key, to) {
		return path
	}
	return r.To + path[len(r.From):]
}

// moveImported moves the tracks a collection was imported as without the remap
// to their remapped paths, so that the import then finds every track there.
// read holds the collection's paths.
//
// With a new prefix that is a parent of the old one, one entry's destination
// can be another's source. The shortest paths go first, so that a track has
// left a path before the entry that ends up there looks at it.
func (l *Library) moveImported(read []string, remap PathRemap) {
	read = slices.Clone(read)
	slices.SortStableFunc(read, func(a, b string) int { return len(a) - len(b) })
	claimed := map[*Track]bool{} // tracks an entry has at its destination
	for _, from := range read {
		to := remap.Apply(from)
		if to == from {
			continue
		}
		if t := l.TrackByPath(to); t != nil && !claimed[t] {
			claimed[t] = true
		} else if t := l.TrackByPath(from); t != nil && !claimed[t] {
			claimed[t] = true
			l.setPath(t, to)
		}
	}
}

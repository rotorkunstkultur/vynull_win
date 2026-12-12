// SPDX-License-Identifier: GPL-3.0-or-later

package library

import "strings"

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
	if strings.HasPrefix(to, from) && strings.HasPrefix(key, to) {
		return path
	}
	return r.To + path[len(r.From):]
}

// importMatch finds the track an import entry updates, and the path the entry
// gets if it is a new track. read is the path as the source collection has it;
// a track still stored under it (imported without the remap) matches too, and
// is reported as unmoved. placed holds the tracks this import has already put
// at their remapped path: such a track belongs to another entry, even if that
// path is the one read here.
func (l *Library) importMatch(read string, remap PathRemap, placed map[uint32]bool) (t *Track, path string, unmoved bool) {
	path = remap.Apply(read)
	t = l.TrackByPath(path)
	if t == nil && path != read {
		if old := l.TrackByPath(read); old != nil && !placed[old.ID] {
			return old, path, true
		}
	}
	return t, path, false
}

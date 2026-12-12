// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"path/filepath"

	"github.com/vynulldev/vynull/internal/dlog"
)

// A library over a music dir (see UseOverlay) is served to decks from that
// directory alone: the NFS server exports nothing else, so a track outside it
// cannot be loaded. Such a track is flagged Unservable.

// unservedReport counts the tracks flagged since the last warning.
type unservedReport struct {
	n     int
	first string // the first of them
}

// outside reports whether path lies outside dir.
func outside(dir, path string) bool {
	absDir, err1 := filepath.Abs(dir)
	absPath, err2 := filepath.Abs(path)
	if err1 != nil || err2 != nil {
		return true
	}
	rel, err := filepath.Rel(absDir, absPath)
	return err != nil || !filepath.IsLocal(rel)
}

// flagServableLocked sets t's Unservable flag from its path. Caller must hold
// l.mu.
func (l *Library) flagServableLocked(t *Track) {
	was := t.Unservable
	t.Unservable = l.servedDir != "" && t.FilePath != "" && outside(l.servedDir, t.FilePath)
	if t.Unservable && !was {
		if l.unserved.n == 0 {
			l.unserved.first = t.FilePath
		}
		l.unserved.n++
	}
}

// warnUnservable logs the tracks flagged since it last did, once for a whole
// batch.
func (l *Library) warnUnservable() {
	l.mu.Lock()
	r, dir := l.unserved, l.servedDir
	l.unserved = unservedReport{}
	l.mu.Unlock()
	if r.n > 0 {
		dlog.Warnf("library: %d track(s) outside the music dir %s cannot be loaded on decks, e.g. %s", r.n, dir, r.first)
	}
}

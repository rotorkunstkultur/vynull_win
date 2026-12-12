// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// newestTraktorCollection looks for <docs>/Native Instruments/Traktor*/collection.nml
// and returns the most recently written one, or "" if there is none. Every
// Traktor version keeps its own folder, so the modification time, not the
// version number, says which collection is in use.
func newestTraktorCollection(docDirs []string) string {
	var newest string
	var newestTime time.Time
	for _, docs := range docDirs {
		base := filepath.Join(docs, "Native Instruments")
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || !strings.HasPrefix(strings.ToLower(e.Name()), "traktor") {
				continue
			}
			p := filepath.Join(base, e.Name(), "collection.nml")
			fi, err := os.Stat(p)
			if err != nil || !fi.Mode().IsRegular() {
				continue
			}
			if newest == "" || fi.ModTime().After(newestTime) {
				newest, newestTime = p, fi.ModTime()
			}
		}
	}
	return newest
}

// handleImportDetect reports the collections found in their usual places, for
// the import dialog to offer. GET /api/import/detect. "nml" is "" when there is
// none.
func (s *Server) handleImportDetect(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, map[string]string{"nml": newestTraktorCollection(documentsDirs())})
}

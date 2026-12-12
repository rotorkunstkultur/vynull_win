// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vynulldev/vynull/library"
)

// Explorer's "Copy as path" puts double quotes around what it copies.
func TestImportQuotedPath(t *testing.T) {
	source := filepath.Join(t.TempDir(), "collection.nml")
	nml := `<NML VERSION="19"><COLLECTION ENTRIES="1">
<ENTRY TITLE="One"><LOCATION DIR="/:Old/:" FILE="one.mp3" VOLUME="Z:"></LOCATION></ENTRY>
</COLLECTION></NML>`
	if err := os.WriteFile(source, []byte(nml), 0o644); err != nil {
		t.Fatal(err)
	}

	s := &Server{Library: library.New()}
	body, _ := json.Marshal(map[string]string{
		"path":       `"` + source + `"`,
		"remap_from": `"Z:/Old/"`,
		"remap_to":   `"/new/"`,
	})
	w := httptest.NewRecorder()
	s.handleImportRekordbox(w, httptest.NewRequest(http.MethodPost, "/api/import/rekordbox", strings.NewReader(string(body))))
	if w.Code != http.StatusOK {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	tracks := s.Library.Tracks()
	if len(tracks) != 1 {
		t.Fatalf("got %d tracks, want 1", len(tracks))
	}
	if got := filepath.ToSlash(tracks[0].FilePath); got != "/new/one.mp3" {
		t.Errorf("track path = %q, want /new/one.mp3", got)
	}
}

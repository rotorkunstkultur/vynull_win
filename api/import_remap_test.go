// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vynulldev/vynull/library"
)

func TestImportTwiceWithRemapKeepsTracks(t *testing.T) {
	dir := t.TempDir()
	collections := map[string]string{
		"collection.nml": `<NML VERSION="19"><COLLECTION ENTRIES="2">
<ENTRY TITLE="One"><LOCATION DIR="/:Old/:" FILE="one.mp3" VOLUME="Z:"></LOCATION></ENTRY>
<ENTRY TITLE="Two"><LOCATION DIR="/:Old/:" FILE="two.mp3" VOLUME="Z:"></LOCATION></ENTRY>
</COLLECTION></NML>`,
		"rekordbox.xml": `<DJ_PLAYLISTS Version="1.0.0"><COLLECTION Entries="2">
<TRACK TrackID="1" Name="One" Location="file://localhost/Z:/Old/one.mp3"/>
<TRACK TrackID="2" Name="Two" Location="file://localhost/Z:/Old/two.mp3"/>
</COLLECTION></DJ_PLAYLISTS>`,
	}
	for name, content := range collections {
		source := filepath.Join(dir, name)
		if err := os.WriteFile(source, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			name, from, to string
			// plainFirst imports once without the remap before the two with it.
			plainFirst bool
		}{
			{name: "other prefix", from: "Z:/Old/", to: "/new/"},
			{name: "imported before without it", from: "Z:/Old/", to: "/new/", plainFirst: true},
			{name: "new prefix extends old", from: "Z:/Old", to: "Z:/Old2"},
			{name: "extends, imported before without it", from: "Z:/Old", to: "Z:/Old2", plainFirst: true},
		} {
			t.Run(name+"/"+c.name, func(t *testing.T) {
				s := &Server{Library: library.New()}
				run := func(from, to string) []string {
					t.Helper()
					body, _ := json.Marshal(map[string]string{"path": source, "remap_from": from, "remap_to": to})
					w := httptest.NewRecorder()
					s.handleImportRekordbox(w, httptest.NewRequest(http.MethodPost, "/api/import/rekordbox", strings.NewReader(string(body))))
					if w.Code != http.StatusOK {
						t.Fatalf("import: %d %s", w.Code, w.Body)
					}
					var got []string
					for _, tr := range s.Library.Tracks() {
						got = append(got, strings.TrimSpace(tr.Title)+" "+filepath.ToSlash(tr.FilePath))
					}
					slices.Sort(got)
					return got
				}
				ids := func() []uint32 {
					var out []uint32
					for _, tr := range s.Library.Tracks() {
						out = append(out, tr.ID)
					}
					slices.Sort(out)
					return out
				}

				if c.plainFirst {
					run("", "")
				}
				want := []string{"One " + c.to + pathTail(c.from) + "one.mp3", "Two " + c.to + pathTail(c.from) + "two.mp3"}
				if got := run(c.from, c.to); !slices.Equal(got, want) {
					t.Fatalf("first import: %q, want %q", got, want)
				}
				first := ids()
				if got := run(c.from, c.to); !slices.Equal(got, want) {
					t.Errorf("second import: %q, want %q", got, want)
				}
				if again := ids(); !slices.Equal(first, again) {
					t.Errorf("track IDs %v, then %v", first, again)
				}
			})
		}
	}
}

// A remap to a parent of its own prefix applies once: the imported
// ".../sub/sub/a.mp3" becomes ".../sub/a.mp3", not ".../a.mp3".
func TestImportWithRemapToParentAppliesOnce(t *testing.T) {
	source := filepath.Join(t.TempDir(), "collection.nml")
	nml := `<NML VERSION="19"><COLLECTION ENTRIES="2">
<ENTRY TITLE="Deep"><LOCATION DIR="/:Music/:sub/:sub/:" FILE="a.mp3"></LOCATION></ENTRY>
<ENTRY TITLE="Shallow"><LOCATION DIR="/:Music/:sub/:" FILE="a.mp3"></LOCATION></ENTRY>
</COLLECTION></NML>`
	if err := os.WriteFile(source, []byte(nml), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, plainFirst := range []bool{false, true} {
		s := &Server{Library: library.New()}
		want := map[string]string{"Deep": "/Music/sub/a.mp3", "Shallow": "/Music/a.mp3"}
		ids := map[string]uint32{}
		if plainFirst {
			body, _ := json.Marshal(map[string]string{"path": source})
			w := httptest.NewRecorder()
			s.handleImportRekordbox(w, httptest.NewRequest(http.MethodPost, "/api/import/rekordbox", strings.NewReader(string(body))))
			if w.Code != http.StatusOK {
				t.Fatalf("plain import: %d %s", w.Code, w.Body)
			}
			for _, tr := range s.Library.Tracks() {
				ids[tr.Title] = tr.ID
			}
		}
		for i := range 3 {
			body, _ := json.Marshal(map[string]string{"path": source, "remap_from": "/Music/sub/", "remap_to": "/Music/"})
			w := httptest.NewRecorder()
			s.handleImportRekordbox(w, httptest.NewRequest(http.MethodPost, "/api/import/rekordbox", strings.NewReader(string(body))))
			if w.Code != http.StatusOK {
				t.Fatalf("import: %d %s", w.Code, w.Body)
			}
			if n := len(s.Library.Tracks()); n != len(want) {
				t.Fatalf("import %d: %d tracks, want %d", i+1, n, len(want))
			}
			for _, tr := range s.Library.Tracks() {
				if got := filepath.ToSlash(tr.FilePath); got != want[tr.Title] {
					t.Errorf("import %d: %s at %q, want %q", i+1, tr.Title, got, want[tr.Title])
				}
				if id, ok := ids[tr.Title]; ok && id != tr.ID {
					t.Errorf("import %d: %s has ID %d, was %d", i+1, tr.Title, tr.ID, id)
				}
				ids[tr.Title] = tr.ID
			}
		}
	}
}

// pathTail is what follows the remapped prefix from in the test's "Z:/Old/x".
func pathTail(from string) string { return strings.TrimPrefix("Z:/Old/", from) }

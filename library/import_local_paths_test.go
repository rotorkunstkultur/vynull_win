// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRekordboxImportFindsLocalFiles imports a track whose file is on this
// machine, written the way rekordbox writes it ("C:/…" on Windows), and checks
// that it is playable without a path remap.
func TestRekordboxImportFindsLocalFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "My Music #1", "Ünïcode 100%")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "a & b + c.mp3")
	if err := os.WriteFile(file, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	slashed := filepath.ToSlash(file)

	importXML := func(t *testing.T, lib *Library) {
		// rekordbox writes "file://localhost/C:/…", percent-encoded.
		loc := (&url.URL{Scheme: "file", Host: "localhost", Path: "/" + strings.TrimPrefix(slashed, "/")}).String()
		loc = strings.ReplaceAll(loc, "&", "&amp;")
		xml := filepath.Join(t.TempDir(), "rekordbox.xml")
		doc := fmt.Sprintf(`<DJ_PLAYLISTS><COLLECTION Entries="1"><TRACK TrackID="1" Name="a" Location="%s"/></COLLECTION></DJ_PLAYLISTS>`, loc)
		if err := os.WriteFile(xml, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := ImportRekordboxXML(lib, xml); err != nil {
			t.Fatal(err)
		}
	}
	importDB := func(path, name string) func(*testing.T, *Library) {
		return func(t *testing.T, lib *Library) {
			dump := &MasterDBDump{Tracks: []masterDBTrack{{ID: "1", Title: "a", FilePath: path, FileName: name}}}
			if _, err := ImportMasterDBDump(lib, dump); err != nil {
				t.Fatal(err)
			}
		}
	}

	for name, imp := range map[string]func(*testing.T, *Library){
		"xml":                     importXML,
		"master.db full path":     importDB(slashed, filepath.Base(file)),
		"master.db folder + name": importDB(filepath.ToSlash(dir), filepath.Base(file)),
	} {
		t.Run(name, func(t *testing.T) {
			lib := New()
			imp(t, lib)
			if n := lib.RefreshMissing(); n != 0 {
				t.Errorf("%d track(s) missing", n)
			}
			// Found by the system's spelling of the path, as a file added
			// from disk would be.
			tr := lib.TrackByPath(file)
			if tr == nil {
				t.Fatalf("no track for %s: %+v", file, lib.Tracks())
			}
			if got, err := os.ReadFile(tr.FilePath); err != nil || string(got) != "audio" {
				t.Errorf("read %q: %q, %v", tr.FilePath, got, err)
			}
		})
	}
}

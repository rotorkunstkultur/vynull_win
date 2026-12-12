// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeCollection(t *testing.T, docs, version string, mod time.Time) string {
	t.Helper()
	p := filepath.Join(docs, "Native Instruments", version, "collection.nml")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("<NML/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNewestTraktorCollection(t *testing.T) {
	docs, redirected := t.TempDir(), t.TempDir()
	dirs := []string{docs, filepath.Join(docs, "missing"), redirected}
	if got := newestTraktorCollection(dirs); got != "" {
		t.Fatalf("empty folders: got %q", got)
	}
	now := time.Now()
	// The higher version number is the older file: the time decides.
	writeCollection(t, docs, "Traktor 4.0.1", now.Add(-48*time.Hour))
	want := writeCollection(t, docs, "Traktor 3.11.1", now.Add(-time.Hour))
	writeCollection(t, docs, "Maschine 2", now) // not Traktor
	// Traktor's own backups sit a level deeper and are not offered.
	writeCollection(t, docs, filepath.Join("Traktor 3.11.1", "Backup"), now)
	if got := newestTraktorCollection(dirs); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	want = writeCollection(t, redirected, "Traktor 4.1.0", now)
	if got := newestTraktorCollection(dirs); got != want {
		t.Fatalf("second Documents folder: got %q, want %q", got, want)
	}
}

func TestImportDetectEndpoint(t *testing.T) {
	docs := t.TempDir()
	want := writeCollection(t, docs, "Traktor 4.0.1", time.Now())
	old := documentsDirs
	documentsDirs = func() []string { return []string{docs} }
	t.Cleanup(func() { documentsDirs = old })

	rec := httptest.NewRecorder()
	(&Server{}).handleImportDetect(rec, httptest.NewRequest(http.MethodGet, "/api/import/detect", nil))
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || got["nml"] != want {
		t.Fatalf("status %d, body %s, want nml %q", rec.Code, rec.Body, want)
	}
}

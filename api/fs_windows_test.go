// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestHandleFSListDriveRoots(t *testing.T) {
	drive := os.Getenv("SystemDrive") + `\`
	s := &Server{}
	if roots := s.fsBrowseRoots(); !slices.Contains(roots, drive) {
		t.Fatalf("%s not among browse roots: %v", drive, roots)
	}

	list := func(path string) (parent string) {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/fs/list?path="+url.QueryEscape(path), nil)
		w := httptest.NewRecorder()
		s.handleFSList(w, req)
		if w.Code != 200 {
			t.Fatalf("list %s: code %d: %s", path, w.Code, w.Body)
		}
		var body struct{ Parent string }
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Parent
	}

	if parent := list(drive); parent != "" {
		t.Errorf("parent of %s = %q, want none", drive, parent)
	}
	// A folder under a drive is browsable and leads back up to the drive.
	windir := filepath.Join(drive, "Windows")
	if parent := list(windir); parent != drive {
		t.Errorf("parent of %s = %q, want %q", windir, parent, drive)
	}
}

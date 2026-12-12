// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// testClient returns a client wired to a server exporting root.
func testClient(t *testing.T, root string) *Client {
	t.Helper()
	srv := NewServer(root)
	// Before t.TempDir's cleanup: Windows cannot remove an open file.
	t.Cleanup(srv.files.closeAll)
	c := newClient(net.IPv4(127, 0, 0, 1), time.Second)
	c.transport = serverTransport(t, srv, &Portmapper{mountPort: mountPortNum, nfsPort: nfsPortNum})
	if err := c.resolvePorts(); err != nil {
		t.Fatal(err)
	}
	return c
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// deckForm is the path a deck gets for path in library mode: a Windows drive
// is its letter alone.
func deckForm(path string) string {
	p := filepath.ToSlash(path)
	if v := filepath.VolumeName(path); len(v) == 2 {
		p = "/" + v[:1] + p[2:]
	}
	return p
}

// TestReadByAbsolutePath reads a file under the library-mode root "/" by the
// path a deck gets for it: "/C/…/a.mp3" on Windows, "/…/a.mp3" elsewhere.
func TestReadByAbsolutePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Music", "a.mp3")
	writeFile(t, path)
	c := testClient(t, "/")
	deck := deckForm(path)
	if got, err := c.ReadFile("/C/", deck); err != nil || string(got) != "audio" {
		t.Errorf("read %s: %q, %v", deck, got, err)
	}
}

// TestExportRootSpellings reads a file under a root written the ways
// --music-dir can be.
func TestExportRootSpellings(t *testing.T) {
	// Under the package directory, so that it has a relative spelling.
	rel, err := os.MkdirTemp(".", "root")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(rel) })
	writeFile(t, filepath.Join(rel, "Album", "a.mp3"))
	abs, err := filepath.Abs(rel)
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{abs, abs + "/", filepath.ToSlash(abs), rel, "./" + rel + "/"} {
		if got, err := testClient(t, root).ReadFile("/C/", "Album/a.mp3"); err != nil || string(got) != "audio" {
			t.Errorf("root %q: %q, %v", root, got, err)
		}
	}
}

// TestLookupStaysInExportRoot checks that ".." does not leave the export root,
// including into a sibling whose name starts with the root's.
func TestLookupStaysInExportRoot(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "music", "a.mp3"))
	writeFile(t, filepath.Join(dir, "music2", "secret.mp3"))
	c := testClient(t, filepath.Join(dir, "music"))
	for _, path := range []string{"../music2/secret.mp3", "../music/a.mp3/../../music2/secret.mp3"} {
		if got, err := c.ReadFile("/C/", path); !notFound(err) {
			t.Errorf("read %s: %q, %v; want not found", path, got, err)
		}
	}
}

// TestLookupNames looks up names whose UTF-16LE form is a single code unit, a
// surrogate pair, or has no 0x00 byte to tell it from plain bytes.
func TestLookupNames(t *testing.T) {
	root := t.TempDir()
	paths := []string{"A", "A/b", "é", "中", "𝄞", "x/a𝄞.mp3", "日本/曲"}
	for _, p := range paths[1:] {
		writeFile(t, filepath.Join(root, filepath.FromSlash(p)))
	}
	c := testClient(t, root)
	for _, p := range paths[1:] {
		if got, err := c.ReadFile("/C/", p); err != nil || string(got) != "audio" {
			t.Errorf("read %q: %q, %v", p, got, err)
		}
	}
}

// TestLookupNameCandidates checks that a client sending plain bytes is still
// understood.
func TestLookupNameCandidates(t *testing.T) {
	for _, tc := range []struct {
		raw  []byte
		want []string
	}{
		{encodeUTF16LE("A"), []string{"A"}},
		{encodeUTF16LE("a𝄞"), []string{"a𝄞"}},
		{[]byte("a.mp3"), []string{"a.mp3"}},
		{[]byte("ab"), []string{"扡", "ab"}},
	} {
		if got := lookupNames(string(tc.raw)); !slices.Equal(got, tc.want) {
			t.Errorf("lookupNames(% x) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

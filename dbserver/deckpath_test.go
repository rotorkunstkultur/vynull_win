// SPDX-License-Identifier: GPL-3.0-or-later

package dbserver

import (
	"testing"

	"github.com/vynulldev/vynull/library"
	"github.com/vynulldev/vynull/proto"
)

// The path row of Play Song Info (0x2102) uses "/" and is relative to the
// export root: "/" in library mode, the directory under --music-dir. The
// Windows cases hold on every system.
func TestPlaySongInfoPath(t *testing.T) {
	for _, tc := range []struct {
		name, root, file, want string
	}{
		{"library mode, Windows", "/", `C:\Music\a.mp3`, "/C/Music/a.mp3"},
		{"music dir, Windows", `C:\Music`, `C:\Music\a.mp3`, "/a.mp3"},
		{"music dir, trailing separator", `C:\Music\`, `C:\Music\sub\a.mp3`, "/sub/a.mp3"},
		{"music dir is a drive", `C:\`, `C:\Music\a.mp3`, "/Music/a.mp3"},
		{"music dir, mixed separators", "C:/Music", `C:\Music\a.mp3`, "/a.mp3"},
		{"music dir, other case", `c:\music`, `C:\Music\a.mp3`, "/a.mp3"},
		{"beside the music dir", `C:\Music`, `C:\Music2\a.mp3`, "/C/Music2/a.mp3"},
		{"other drive", `C:\Music`, `D:\Music\a.mp3`, "/D/Music/a.mp3"},
		{"imported drive path", "/", "/Z:/Music/a.mp3", "/Z/Music/a.mp3"},
		{"imported drive path, no slash", "/", "C:/Music/a.mp3", "/C/Music/a.mp3"},
		{"library mode, Linux", "/", "/music/a.mp3", "/music/a.mp3"},
		{"music dir, Linux", "/music", "/music/a.mp3", "/a.mp3"},
		{"Linux names keep their case", "/Music", "/music/a.mp3", "/music/a.mp3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib := library.New()
			lib.AddTrack(&library.Track{ID: 1, Title: "A", FilePath: tc.file})
			h := &Handler{lib: lib, exportRoot: tc.root}
			h.Handle(&proto.DBMessage{TxID: 1, Type: 0x2102, Args: []proto.DBArg{proto.ArgI32(0x01020401), proto.ArgI32(1)}})
			if len(h.pendingItems) != 7 {
				t.Fatalf("%d rows, want 7", len(h.pendingItems))
			}
			if got := h.pendingItems[4].Label1; got != tc.want {
				t.Errorf("path row = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBaseNameWindowsPath(t *testing.T) {
	if got := baseName(`C:\Music\a.mp3`); got != "a.mp3" {
		t.Errorf("baseName = %q, want a.mp3", got)
	}
}

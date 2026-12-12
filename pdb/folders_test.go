// SPDX-License-Identifier: GPL-3.0-or-later

package pdb

import (
	"runtime"
	"slices"
	"testing"
)

func TestBuildFolderTreeRoots(t *testing.T) {
	cases := []struct {
		name, file  string
		windowsOnly bool // "\" is a legal file name character elsewhere
		want        []string
	}{
		{name: "absolute", file: "/home/dj/a.mp3", want: []string{"home", "dj"}},
		{name: "doubled leading slash", file: "//nas/music/a.mp3", want: []string{"nas", "music"}},
		{name: "drive, forward slashes", file: "C:/Music/a.mp3", want: []string{"C:", "Music"}},
		{name: "drive", file: `C:\Music\a.mp3`, windowsOnly: true, want: []string{"C:", "Music"}},
		{name: "share", file: `\\nas\music\a.mp3`, windowsOnly: true, want: []string{"nas", "music"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.windowsOnly && runtime.GOOS != "windows" {
				t.Skip("Windows paths")
			}
			fl := BuildFolderLookup([]*Track{{ID: 1, FilePath: c.file}})
			var got []string
			var id uint32
			for children := fl.ListDir(0); len(children) == 1; children = fl.ListDir(id) {
				id = children[0].ID
				got = append(got, children[0].Name)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("folders = %q, want %q", got, c.want)
			}
			if ids := fl.TrackIDs(id); !slices.Equal(ids, []uint32{1}) {
				t.Errorf("tracks in the deepest folder = %v, want [1]", ids)
			}
		})
	}
}

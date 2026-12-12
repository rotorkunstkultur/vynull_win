// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const sampleNML = `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<NML VERSION="19">
  <COLLECTION ENTRIES="2">
    <ENTRY MODIFIED_DATE="2024/1/2" TITLE="First Track" ARTIST="Alpha">
      <LOCATION DIR="/:Users/:me/:Music/:" FILE="first.mp3" VOLUME="Macintosh HD"></LOCATION>
      <ALBUM TITLE="Debut" TRACK="3"></ALBUM>
      <INFO BITRATE="320000" GENRE="Techno" COMMENT="hello" LABEL="Lbl" RANKING="204"
            PLAYTIME="360" IMPORT_DATE="2024/1/2" RELEASE_DATE="2020/5/1"
            FILESIZE="8192" PLAYCOUNT="7" KEY="Am"></INFO>
      <TEMPO BPM="128.000000" BPM_QUALITY="100.000000"></TEMPO>
      <MUSICAL_KEY VALUE="21"></MUSICAL_KEY>
      <CUE_V2 NAME="AutoGrid" TYPE="4" START="0.0" LEN="0.0" HOTCUE="-1"></CUE_V2>
      <CUE_V2 NAME="Intro" TYPE="0" START="1000.0" LEN="0.0" HOTCUE="0"></CUE_V2>
      <CUE_V2 NAME="Drop" TYPE="0" START="2000.4" LEN="0.0" HOTCUE="2"></CUE_V2>
      <CUE_V2 NAME="Mem" TYPE="0" START="5000.0" LEN="0.0" HOTCUE="-1"></CUE_V2>
      <CUE_V2 NAME="TheLoop" TYPE="5" START="8000.0" LEN="2000.0" HOTCUE="1"></CUE_V2>
      <CUE_V2 NAME="FadeIn" TYPE="1" START="9000.0" LEN="0.0" HOTCUE="-1"></CUE_V2>
    </ENTRY>
    <ENTRY TITLE="Second Track" ARTIST="Beta">
      <LOCATION DIR="/:Users/:me/:Music/:" FILE="second.flac" VOLUME="Macintosh HD"></LOCATION>
      <INFO GENRE="House" PLAYTIME="200"></INFO>
      <TEMPO BPM="124.500000"></TEMPO>
      <MUSICAL_KEY VALUE="0"></MUSICAL_KEY>
    </ENTRY>
  </COLLECTION>
  <PLAYLISTS>
    <NODE TYPE="FOLDER" NAME="$ROOT">
      <SUBNODES COUNT="2">
        <NODE TYPE="PLAYLIST" NAME="Warmup">
          <PLAYLIST ENTRIES="2" TYPE="LIST">
            <ENTRY><PRIMARYKEY TYPE="TRACK" KEY="Macintosh HD/:Users/:me/:Music/:first.mp3"></PRIMARYKEY></ENTRY>
            <ENTRY><PRIMARYKEY TYPE="TRACK" KEY="Macintosh HD/:Users/:me/:Music/:second.flac"></PRIMARYKEY></ENTRY>
          </PLAYLIST>
        </NODE>
        <NODE TYPE="FOLDER" NAME="Gigs">
          <SUBNODES COUNT="1">
            <NODE TYPE="PLAYLIST" NAME="Peak">
              <PLAYLIST ENTRIES="1" TYPE="LIST">
                <ENTRY><PRIMARYKEY TYPE="TRACK" KEY="Macintosh HD/:Users/:me/:Music/:first.mp3"></PRIMARYKEY></ENTRY>
              </PLAYLIST>
            </NODE>
          </SUBNODES>
        </NODE>
      </SUBNODES>
    </NODE>
  </PLAYLISTS>
</NML>`

func TestImportTraktorNML(t *testing.T) {
	dir := t.TempDir()
	nml := filepath.Join(dir, "collection.nml")
	if err := os.WriteFile(nml, []byte(sampleNML), 0o644); err != nil {
		t.Fatal(err)
	}

	lib := NewLibrary(nil, nil)
	bundle, err := ImportTraktorNML(lib, nml)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	res, playlists, tags, colors, cues := bundle.Result, bundle.Playlists, bundle.Tags, bundle.Colors, bundle.Cues
	if tags != nil || colors != nil {
		t.Errorf("expected nil tags/colors, got %v / %v", tags, colors)
	}
	if res.TracksTotal != 2 || res.TracksAdded != 2 {
		t.Errorf("counts: total=%d added=%d, want 2/2", res.TracksTotal, res.TracksAdded)
	}

	tr := lib.TrackByPath("/Users/me/Music/first.mp3")
	if tr == nil {
		t.Fatal("first.mp3 not imported at reconstructed path")
	}
	if tr.Title != "First Track" || tr.Artist != "Alpha" || tr.Album != "Debut" {
		t.Errorf("metadata: %q / %q / %q", tr.Title, tr.Artist, tr.Album)
	}
	if tr.BPM != 128.0 {
		t.Errorf("bpm=%v want 128", tr.BPM)
	}
	if tr.Key != "Am" { // INFO KEY wins over MUSICAL_KEY
		t.Errorf("key=%q want Am", tr.Key)
	}
	if tr.Rating != 4 { // 204/51
		t.Errorf("rating=%d want 4", tr.Rating)
	}
	if tr.Genre != "Techno" || tr.Label != "Lbl" || tr.PlayCount != 7 {
		t.Errorf("genre/label/playcount: %q/%q/%d", tr.Genre, tr.Label, tr.PlayCount)
	}
	if tr.Bitrate != 320 {
		t.Errorf("bitrate=%d want 320 kbps", tr.Bitrate)
	}
	if tr.Year != 2020 {
		t.Errorf("year=%d want 2020", tr.Year)
	}
	if tr.TrackNum != 3 {
		t.Errorf("tracknum=%d want 3", tr.TrackNum)
	}

	// Cues: the grid anchor (TYPE 4) and fade-in (TYPE 1 memory) are dropped;
	// the two hot cues, one memory cue, and one hot loop remain, in order.
	if len(cues) != 4 {
		t.Fatalf("cues=%d want 4: %+v", len(cues), cues)
	}
	want := []ImportedCue{
		{TrackID: tr.ID, HotCue: 1, TimeMs: 1000, LoopMs: -1, Comment: "Intro"},     // HOTCUE 0 → slot 1
		{TrackID: tr.ID, HotCue: 3, TimeMs: 2000, LoopMs: -1, Comment: "Drop"},      // 2000.4 rounds down
		{TrackID: tr.ID, HotCue: -1, TimeMs: 5000, LoopMs: -1, Comment: "Mem"},      // memory cue
		{TrackID: tr.ID, HotCue: 2, TimeMs: 8000, LoopMs: 2000, Comment: "TheLoop"}, // hot loop
	}
	for i, w := range want {
		if cues[i] != w {
			t.Errorf("cue[%d] = %+v, want %+v", i, cues[i], w)
		}
	}

	// Second track: no INFO KEY, so MUSICAL_KEY VALUE=0 → "C".
	tr2 := lib.TrackByPath("/Users/me/Music/second.flac")
	if tr2 == nil || tr2.Key != "C" || tr2.FileType != "flac" {
		t.Errorf("second track: %+v", tr2)
	}

	// Playlist tree: root has [Warmup(2 tracks), Gigs(folder → Peak(1 track))].
	if res.PlaylistsTotal != 2 {
		t.Errorf("playlists total=%d want 2", res.PlaylistsTotal)
	}
	if len(playlists) != 2 {
		t.Fatalf("top-level nodes=%d want 2", len(playlists))
	}
	warmup := playlists[0]
	if warmup.Name != "Warmup" || warmup.IsFolder || len(warmup.TrackIDs) != 2 {
		t.Errorf("warmup: %+v", warmup)
	}
	gigs := playlists[1]
	if gigs.Name != "Gigs" || !gigs.IsFolder || len(gigs.Children) != 1 {
		t.Fatalf("gigs: %+v", gigs)
	}
	peak := gigs.Children[0]
	if peak.Name != "Peak" || len(peak.TrackIDs) != 1 || peak.TrackIDs[0] != tr.ID {
		t.Errorf("peak: %+v (want 1 track = %d)", peak, tr.ID)
	}
}

// Traktor's text KEY can be in Open Key notation. It must be read as a key, and
// still win over MUSICAL_KEY.
func TestTraktorOpenKey(t *testing.T) {
	// Every Open Key value in wheel order, 1 to 12.
	major := []string{"C", "G", "D", "A", "E", "B", "Gb", "Db", "Ab", "Eb", "Bb", "F"}
	minor := []string{"Am", "Em", "Bm", "Gbm", "Dbm", "Abm", "Ebm", "Bbm", "Fm", "Cm", "Gm", "Dm"}
	want := map[string]string{
		"08m": "Bbm", "1D": "C", " 8m ": "Bbm",
		// Other notations and free text stay as they are.
		"Am": "Am", "8A": "8A", "13m": "13m", "0d": "0d",
	}
	for i := range major {
		want[fmt.Sprintf("%dd", i+1)] = major[i]
		want[fmt.Sprintf("%dm", i+1)] = minor[i]
	}
	for in, out := range want {
		e := &traktorEntry{Info: traktorInfo{Key: in}, MusicalKey: &traktorKey{Value: 2}}
		if got := traktorEntryToLibrary(e, "/a.mp3").Key; got != out {
			t.Errorf("KEY=%q: got %q, want %q", in, got, out)
		}
	}
}

func TestImportTraktorOpenKey(t *testing.T) {
	dir := t.TempDir()
	nml := filepath.Join(dir, "collection.nml")
	doc := `<NML VERSION="19"><COLLECTION ENTRIES="2">
		<ENTRY TITLE="Minor"><LOCATION DIR="/:m/:" FILE="a.mp3"></LOCATION>
			<INFO KEY="8m"></INFO><MUSICAL_KEY VALUE="21"></MUSICAL_KEY></ENTRY>
		<ENTRY TITLE="Major"><LOCATION DIR="/:m/:" FILE="b.mp3"></LOCATION>
			<INFO KEY="1d"></INFO></ENTRY>
	</COLLECTION></NML>`
	if err := os.WriteFile(nml, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	lib := NewLibrary(nil, nil)
	if _, err := ImportTraktorNML(lib, nml); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"/m/a.mp3": "Bbm", "/m/b.mp3": "C"} {
		tr := lib.TrackByPath(path)
		if tr == nil {
			t.Fatalf("%s not imported", path)
		}
		if tr.Key != want {
			t.Errorf("%s: key %q, want %q", path, tr.Key, want)
		}
	}
}

// A smart playlist has a search query instead of tracks. It must be reported as
// skipped, not imported as an empty playlist.
func TestImportTraktorSkipsSmartPlaylists(t *testing.T) {
	nml := filepath.Join(t.TempDir(), "collection.nml")
	smart := func(name string) string {
		return `<NODE TYPE="SMARTLIST" NAME="` + name + `"><SMARTLIST UUID="1">
			<SEARCH_EXPRESSION VERSION="1" QUERY="$GENRE % &quot;house&quot;"></SEARCH_EXPRESSION>
		</SMARTLIST></NODE>`
	}
	doc := `<NML VERSION="19"><COLLECTION ENTRIES="0"></COLLECTION><PLAYLISTS>
		<NODE TYPE="FOLDER" NAME="$ROOT"><SUBNODES COUNT="3">` + smart("House") + `
			<NODE TYPE="FOLDER" NAME="Gigs"><SUBNODES COUNT="2">` + smart("Recent") + `
				<NODE TYPE="PLAYLIST" NAME="Peak"><PLAYLIST ENTRIES="0"></PLAYLIST></NODE>
			</SUBNODES></NODE>
			<NODE TYPE="PLAYLIST" NAME="Warmup"><PLAYLIST ENTRIES="0"></PLAYLIST></NODE>
		</SUBNODES></NODE>
	</PLAYLISTS></NML>`
	if err := os.WriteFile(nml, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	bundle, err := importTraktorNML(NewLibrary(nil, nil), nml, PathRemap{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"House", "Gigs/Recent"}; !slices.Equal(bundle.Result.SmartPlaylistsSkipped, want) {
		t.Errorf("skipped=%q want %q", bundle.Result.SmartPlaylistsSkipped, want)
	}
	if bundle.Result.PlaylistsTotal != 2 {
		t.Errorf("playlists total=%d want 2", bundle.Result.PlaylistsTotal)
	}
	got := bundle.Playlists
	if len(got) != 2 || got[0].Name != "Gigs" || got[1].Name != "Warmup" {
		t.Fatalf("top-level nodes: %+v", got)
	}
	if kids := got[0].Children; len(kids) != 1 || kids[0].Name != "Peak" {
		t.Errorf("Gigs children: %+v", kids)
	}
}

// traktorNMLWith writes a collection with one entry per {volume, dir, file}.
func traktorNMLWith(t *testing.T, locs ...[3]string) string {
	t.Helper()
	doc := `<NML VERSION="19"><COLLECTION>`
	for _, l := range locs {
		doc += fmt.Sprintf(`<ENTRY><LOCATION VOLUME="%s" DIR="%s" FILE="%s"></LOCATION></ENTRY>`, l[0], l[1], l[2])
	}
	doc += `</COLLECTION></NML>`
	nml := filepath.Join(t.TempDir(), "collection.nml")
	if err := os.WriteFile(nml, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return nml
}

func trackPaths(lib *Library) []string {
	var out []string
	for _, tr := range lib.Tracks() {
		out = append(out, tr.FilePath)
	}
	slices.Sort(out)
	return out
}

// A macOS volume other than the boot volume is mounted under /Volumes.
func TestImportTraktorExternalVolume(t *testing.T) {
	nml := traktorNMLWith(t,
		[3]string{"USB", "/:Music/:", "a.mp3"},
		[3]string{"Macintosh HD", "/:Music/:", "b.mp3"},
		// A renamed boot volume is known by its home folders.
		[3]string{"System", "/:Users/:me/:", "c.mp3"},
		[3]string{"System", "/:Music/:", "d.mp3"},
		[3]string{"C:", "/:Music/:", "e.mp3"},
	)
	lib := NewLibrary(nil, nil)
	if _, err := ImportTraktorNML(lib, nml); err != nil {
		t.Fatal(err)
	}
	want := []string{"/Music/b.mp3", "/Music/d.mp3", "/Users/me/c.mp3", "/Volumes/USB/Music/a.mp3", "C:/Music/e.mp3"}
	if got := trackPaths(lib); !slices.Equal(got, want) {
		t.Errorf("paths %q, want %q", got, want)
	}
}

// Earlier imports dropped the volume name. Importing again moves those tracks
// instead of adding them a second time.
func TestImportTraktorExternalVolumeAgain(t *testing.T) {
	nml := traktorNMLWith(t, [3]string{"USB", "/:vynull-gone/:", "a.mp3"})
	for _, tc := range []struct {
		name, stored string
		remap        PathRemap
		want         string
	}{
		{"no remap", "/vynull-gone/a.mp3", PathRemap{}, "/Volumes/USB/vynull-gone/a.mp3"},
		{"remap without the volume", "D:/x/a.mp3", PathRemap{From: "/vynull-gone/", To: "D:/x/"}, "D:/x/a.mp3"},
		{"remap without the volume, after an import with it", "/Volumes/USB/vynull-gone/a.mp3", PathRemap{From: "/vynull-gone/", To: "D:/x/"}, "D:/x/a.mp3"},
		{"remap of both forms", "/vynull-gone/a.mp3", PathRemap{From: "/", To: "D:/"}, "D:/Volumes/USB/vynull-gone/a.mp3"},
		{"remap with the volume", "/vynull-gone/a.mp3", PathRemap{From: "/Volumes/USB/", To: "E:/"}, "E:/vynull-gone/a.mp3"},
	} {
		lib := NewLibrary(nil, nil)
		id := lib.AddTrack(&Track{FilePath: tc.stored})
		if _, err := importTraktorNML(lib, nml, tc.remap); err != nil {
			t.Fatal(err)
		}
		if tr := lib.TrackByPath(tc.want); tr == nil || tr.ID != id || len(lib.Tracks()) != 1 {
			t.Errorf("%s: paths %q, want only %q with the same ID", tc.name, trackPaths(lib), tc.want)
		}
	}
}

// A track whose file is where it was stored stays there, as does one that
// another entry has.
func TestImportTraktorExternalVolumeKeepsOtherTracks(t *testing.T) {
	// The temp dir is under Users on Windows, which would make its volume the
	// boot volume, so the paths are given to moveOthers directly.
	local := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(local, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	lib := NewLibrary(nil, nil)
	lib.AddTrack(&Track{FilePath: local})
	lib.moveOthers([]string{"/Volumes/USB/a.mp3"}, []string{local}, PathRemap{})
	if lib.TrackByPath(local) == nil {
		t.Errorf("a track with a file moved: %q", trackPaths(lib))
	}

	nml := traktorNMLWith(t,
		[3]string{"Macintosh HD", "/:vynull-gone/:", "b.mp3"},
		[3]string{"USB", "/:vynull-gone/:", "b.mp3"},
	)
	lib = NewLibrary(nil, nil)
	boot := lib.AddTrack(&Track{FilePath: "/vynull-gone/b.mp3"})
	if _, err := ImportTraktorNML(lib, nml); err != nil {
		t.Fatal(err)
	}
	if tr := lib.TrackByPath("/vynull-gone/b.mp3"); tr == nil || tr.ID != boot || len(lib.Tracks()) != 2 {
		t.Errorf("the boot volume's track moved: %q", trackPaths(lib))
	}
}

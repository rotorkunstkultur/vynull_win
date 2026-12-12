// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/vynulldev/vynull/internal/dlog"
)

// Traktor stores its whole library as a single XML file (collection.nml): a
// COLLECTION of ENTRY elements plus a nested PLAYLISTS tree. This importer
// mirrors ImportRekordboxXML — parse entries into library.Track, then walk the
// playlist node tree — so both importers share the same result shape and the
// api/imports.go dispatch can treat them uniformly.

type traktorNML struct {
	XMLName    xml.Name          `xml:"NML"`
	Version    int               `xml:"VERSION,attr"`
	Collection traktorCollection `xml:"COLLECTION"`
	Playlists  traktorPlaylists  `xml:"PLAYLISTS"`
}

type traktorCollection struct {
	Entries int            `xml:"ENTRIES,attr"`
	Tracks  []traktorEntry `xml:"ENTRY"`
}

type traktorEntry struct {
	Title      string          `xml:"TITLE,attr"`
	Artist     string          `xml:"ARTIST,attr"`
	Location   traktorLocation `xml:"LOCATION"`
	Album      traktorAlbum    `xml:"ALBUM"`
	Info       traktorInfo     `xml:"INFO"`
	Tempo      traktorTempo    `xml:"TEMPO"`
	MusicalKey *traktorKey     `xml:"MUSICAL_KEY"`
	Cues       []traktorCue    `xml:"CUE_V2"`
}

type traktorCue struct {
	Name   string  `xml:"NAME,attr"`
	Type   int     `xml:"TYPE,attr"`   // 0=cue 1=fade-in 2=fade-out 3=load 4=grid 5=loop
	Start  float64 `xml:"START,attr"`  // milliseconds
	Len    float64 `xml:"LEN,attr"`    // milliseconds (loop length)
	Hotcue int     `xml:"HOTCUE,attr"` // -1 = memory cue, else 0-7 hot-cue slot
	// Grid holds a grid marker's tempo, in collections that store it there.
	Grid struct {
		BPM float64 `xml:"BPM,attr"`
	} `xml:"GRID"`
}

const (
	traktorCueTypeCue  = 0
	traktorCueTypeGrid = 4
	traktorCueTypeLoop = 5
)

type traktorLocation struct {
	Dir    string `xml:"DIR,attr"`
	File   string `xml:"FILE,attr"`
	Volume string `xml:"VOLUME,attr"`
}

type traktorAlbum struct {
	Title string `xml:"TITLE,attr"`
	Track int    `xml:"TRACK,attr"`
}

type traktorInfo struct {
	Bitrate     int    `xml:"BITRATE,attr"` // bits/sec
	Genre       string `xml:"GENRE,attr"`
	Comment     string `xml:"COMMENT,attr"`
	Label       string `xml:"LABEL,attr"`
	Remixer     string `xml:"REMIXER,attr"`
	Key         string `xml:"KEY,attr"` // text key, e.g. "Am" or Open Key "1m" (may be empty)
	Playtime    int    `xml:"PLAYTIME,attr"`
	ImportDate  string `xml:"IMPORT_DATE,attr"`
	ReleaseDate string `xml:"RELEASE_DATE,attr"`
	Filesize    int64  `xml:"FILESIZE,attr"` // kilobytes
	Ranking     int    `xml:"RANKING,attr"`  // 0-255
	Playcount   int    `xml:"PLAYCOUNT,attr"`
}

type traktorTempo struct {
	BPM float64 `xml:"BPM,attr"`
}

type traktorKey struct {
	Value int `xml:"VALUE,attr"` // 0-23
}

type traktorPlaylists struct {
	Root traktorNode `xml:"NODE"`
}

type traktorNode struct {
	Type     string           `xml:"TYPE,attr"` // "FOLDER", "PLAYLIST" or "SMARTLIST"
	Name     string           `xml:"NAME,attr"`
	Subnodes []traktorNode    `xml:"SUBNODES>NODE"`
	Playlist *traktorPlaylist `xml:"PLAYLIST"`
}

type traktorPlaylist struct {
	Entries int                    `xml:"ENTRIES,attr"`
	Rows    []traktorPlaylistEntry `xml:"ENTRY"`
}

type traktorPlaylistEntry struct {
	PrimaryKey traktorPrimaryKey `xml:"PRIMARYKEY"`
}

type traktorPrimaryKey struct {
	Type string `xml:"TYPE,attr"` // "TRACK"
	Key  string `xml:"KEY,attr"`  // VOLUME+DIR+FILE location key
}

type traktorImporter struct{}

func (traktorImporter) Label() string           { return "Traktor NML" }
func (traktorImporter) Handles(p string) bool   { return hasExt(p, ".nml") }
func (traktorImporter) RequiresKey(string) bool { return false }

func (traktorImporter) Import(lib *Library, o ImportOptions) (*ImportBundle, error) {
	if !o.WantTracks {
		return &ImportBundle{}, nil
	}
	return importTraktorNML(lib, o.Path, o.Remap)
}

// ImportTraktorNML imports a Traktor collection.nml. Cues (hot cues, memory
// cues, and loops from CUE_V2) come back in the bundle's ImportedCue carrier
// the api/imports.go applier already consumes; Traktor has no MyTags or
// per-track colours, so the bundle's Tags/Colors are always nil.
func ImportTraktorNML(lib *Library, nmlPath string) (*ImportBundle, error) {
	return importTraktorNML(lib, nmlPath, PathRemap{})
}

func importTraktorNML(lib *Library, nmlPath string, remap PathRemap) (*ImportBundle, error) {
	data, err := os.ReadFile(nmlPath)
	if err != nil {
		return nil, fmt.Errorf("read nml: %w", err)
	}
	var doc traktorNML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse nml: %w", err)
	}
	dlog.Infof("import: Traktor NML v%d, %d entries declared",
		doc.Version, doc.Collection.Entries)

	res := &ImportResult{TracksTotal: len(doc.Collection.Tracks)}
	// Traktor playlists reference tracks by their location key (VOLUME+DIR+FILE
	// with Traktor's "/:" separators) rather than a numeric ID, so index by it.
	idMap := make(map[string]uint32, len(doc.Collection.Tracks))
	var cues []ImportedCue
	paths, others := traktorPaths(doc.Collection.Tracks, remap)
	lib.moveImported(paths, remap)
	lib.moveOthers(paths, others, remap)
	placed := map[uint32]bool{}
	for i := range doc.Collection.Tracks {
		t := &doc.Collection.Tracks[i]
		path := paths[i]
		if path == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("entry %q: empty LOCATION", t.Title))
			res.TracksSkipped++
			continue
		}
		path = remap.Apply(path)
		track := traktorEntryToLibrary(t, path)

		existing := lib.TrackByPath(path)
		var id uint32
		if existing != nil {
			lib.UpdateBulk(existing.ID, func(dst *Track) error { mergeTrack(dst, track); return nil })
			id = existing.ID
			res.TracksUpdated++
		} else {
			id = lib.AddTrackBulk(track)
			res.TracksAdded++
		}
		placed[id] = true
		idMap[traktorLocationKey(t.Location)] = id
		cues = append(cues, traktorCues(id, t.Cues)...)
	}

	// The root node is Traktor's "$ROOT" wrapper; import its children directly.
	imports := traktorNodesToImport(doc.Playlists.Root.Subnodes, "", idMap, res)
	if len(res.SmartPlaylistsSkipped) > 0 {
		dlog.Infof("import: skipped %d Traktor smart playlist(s), their search queries are not supported: %q",
			len(res.SmartPlaylistsSkipped), res.SmartPlaylistsSkipped)
	}
	res.PlaylistsTotal = countTraktorPlaylists(doc.Playlists.Root.Subnodes)

	lib.FinalizeBulk()
	return &ImportBundle{Result: res, Playlists: imports, Cues: cues, Placed: placed}, nil
}

// traktorGrid returns the tempo and position of a track's beat grid: its
// earliest grid marker, at the marker's own BPM or else the track's. The BPM is
// 0 if there is no marker, or no usable tempo or position.
func traktorGrid(t *traktorEntry) (bpm, anchorMs float64) {
	var first *traktorCue
	for i := range t.Cues {
		if c := &t.Cues[i]; c.Type == traktorCueTypeGrid && (first == nil || c.Start < first.Start) {
			first = c
		}
	}
	if first == nil {
		return 0, 0
	}
	bpm = first.Grid.BPM
	if !positiveFinite(bpm) {
		bpm = t.Tempo.BPM
	}
	// NaN and Inf parse as numbers, but the library can't be saved with them.
	if !positiveFinite(bpm) || math.IsNaN(first.Start) || math.IsInf(first.Start, 0) {
		return 0, 0
	}
	return bpm, first.Start
}

func positiveFinite(v float64) bool {
	return v > 0 && !math.IsInf(v, 1)
}

// traktorCues converts a track's CUE_V2 markers to the neutral ImportedCue
// carrier. Grid markers (TYPE 4, see traktorGrid) are cues only when they are
// on a hot cue pad; hot cues (HOTCUE
// 0-7) map to slots 1-8 to match the applier's convention, and memory markers
// are kept only when they are plain cues or loops (fade-in/out/load markers are
// skipped as clutter). Traktor CUE_V2 carries no per-cue colour.
func traktorCues(trackID uint32, cs []traktorCue) []ImportedCue {
	var out []ImportedCue
	for _, c := range cs {
		isHot := c.Hotcue >= 0 && c.Hotcue <= 7
		if !isHot && c.Type != traktorCueTypeCue && c.Type != traktorCueTypeLoop {
			continue
		}
		mc := ImportedCue{
			TrackID: trackID,
			HotCue:  -1,
			TimeMs:  uint32(c.Start + 0.5),
			LoopMs:  -1,
			Comment: c.Name,
		}
		if isHot {
			mc.HotCue = c.Hotcue + 1
		}
		if c.Type == traktorCueTypeLoop && c.Len > 0 {
			mc.LoopMs = int32(c.Len + 0.5)
		}
		out = append(out, mc)
	}
	return out
}

// traktorLocationKey rebuilds the collection key Traktor uses in playlist
// PRIMARYKEY entries: VOLUME + DIR + FILE, keeping the raw "/:" separators.
func traktorLocationKey(loc traktorLocation) string {
	return loc.Volume + loc.Dir + loc.File
}

var winDriveRe = regexp.MustCompile(`^[A-Za-z]:$`)

// traktorLocationToPath converts a Traktor LOCATION to a filesystem path.
// Traktor encodes the directory with "/:" as the separator (e.g.
// "/:Users/:me/:Music/:"); the real path is that with "/:" → "/" plus FILE. A
// Windows drive volume ("C:") is prepended, and a volume in external, a macOS
// drive other than the boot drive, is under /Volumes. The boot volume is left
// off (its paths are already absolute under "/"). Returns "" if there is no
// file component.
func traktorLocationToPath(loc traktorLocation, external map[string]bool) string {
	if loc.File == "" {
		return ""
	}
	path := strings.ReplaceAll(loc.Dir, "/:", "/") + loc.File
	switch {
	case winDriveRe.MatchString(loc.Volume):
		path = loc.Volume + path
	case external[loc.Volume]:
		path = "/Volumes/" + loc.Volume + path
	}
	return path
}

// traktorExternalVolumes returns the macOS volumes in a collection that are not
// the boot volume. The NML doesn't say which one that is, so a volume counts as
// the boot volume if it has the default name or holds home folders.
func traktorExternalVolumes(entries []traktorEntry) map[string]bool {
	boot := map[string]bool{"": true, "Macintosh HD": true}
	for i := range entries {
		if loc := entries[i].Location; strings.HasPrefix(loc.Dir, "/:Users/:") {
			boot[loc.Volume] = true
		}
	}
	external := map[string]bool{}
	for i := range entries {
		// A "\\" volume is a Windows network share.
		if v := entries[i].Location.Volume; !boot[v] && !winDriveRe.MatchString(v) && !strings.HasPrefix(v, `\`) {
			external[v] = true
		}
	}
	return external
}

// traktorPaths returns the path of each entry, before the remap. An entry on an
// external volume can also be stored under a second path, which others has: the
// one without "/Volumes/<name>", as earlier imports wrote it. A remap written
// for that form still applies: the two then change places.
func traktorPaths(entries []traktorEntry, remap PathRemap) (paths, others []string) {
	external := traktorExternalVolumes(entries)
	paths = make([]string, len(entries))
	others = make([]string, len(entries))
	for i := range entries {
		loc := entries[i].Location
		path := traktorLocationToPath(loc, external)
		if external[loc.Volume] && path != "" {
			other := traktorLocationToPath(loc, nil)
			if remap.Apply(path) == path && remap.Apply(other) != other {
				path, other = other, path
			}
			others[i] = other
		}
		paths[i] = path
	}
	return paths, others
}

// moveOthers moves the tracks stored under an entry's second path to where this
// import puts the entry, so that it finds them. A track stays if another entry
// has its path. One without "/Volumes/<name>" also stays if its file exists, as
// it may not be from the external volume. paths and others are as traktorPaths
// returns them.
func (l *Library) moveOthers(paths, others []string, remap PathRemap) {
	claimed := map[*Track]bool{}
	for _, path := range paths {
		if t := l.TrackByPath(remap.Apply(path)); t != nil {
			claimed[t] = true
		}
	}
	for i, other := range others {
		if other == "" {
			continue
		}
		to := remap.Apply(paths[i])
		if l.TrackByPath(to) != nil {
			continue
		}
		// The earlier import may have had this remap, or none.
		t := l.TrackByPath(remap.Apply(other))
		if t == nil {
			t = l.TrackByPath(other)
		}
		if t == nil || claimed[t] {
			continue
		}
		if !strings.HasPrefix(other, "/Volumes/") {
			if _, err := os.Stat(t.FilePath); !errors.Is(err, fs.ErrNotExist) {
				continue
			}
		}
		claimed[t] = true
		l.setPath(t, to)
	}
}

func traktorEntryToLibrary(t *traktorEntry, path string) *Track {
	ft := fileTypeOrExt(path)
	dateAdded, _ := time.Parse("2006/1/2", t.Info.ImportDate)
	if dateAdded.IsZero() {
		dateAdded = time.Now()
	}
	year := 0
	if rd, err := time.Parse("2006/1/2", t.Info.ReleaseDate); err == nil {
		year = rd.Year()
	}
	key := t.Info.Key
	if name := openKeyName(key); name != "" {
		key = name
	}
	if key == "" && t.MusicalKey != nil {
		key = traktorKeyName(t.MusicalKey.Value)
	}
	gridBPM, gridAnchor := traktorGrid(t)
	return &Track{
		GridBPM:      gridBPM,
		GridAnchorMs: gridAnchor,

		Title:     t.Title,
		Artist:    t.Artist,
		Album:     t.Album.Title,
		Genre:     t.Info.Genre,
		Duration:  DurationSec(time.Duration(t.Info.Playtime) * time.Second),
		BPM:       t.Tempo.BPM,
		Key:       key,
		Rating:    uint8(t.Info.Ranking / 51), // Traktor 0-255 → 0-5 stars
		Year:      year,
		TrackNum:  t.Album.Track,
		FilePath:  path,
		FileType:  ft,
		FileSize:  t.Info.Filesize * 1024, // Traktor stores kilobytes
		Comment:   t.Info.Comment,
		Label:     t.Info.Label,
		Remixer:   t.Info.Remixer,
		DateAdded: dateAdded,
		Bitrate:   t.Info.Bitrate / 1000, // Traktor stores bits/sec → kbps
		PlayCount: t.Info.Playcount,
	}
}

// traktorKeyNames maps Traktor's MUSICAL_KEY VALUE (0-23) to standard notation:
// 0-11 are the chromatic major keys from C, 12-23 the chromatic minor keys.
var traktorKeyNames = [24]string{
	"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B",
	"Cm", "Dbm", "Dm", "Ebm", "Em", "Fm", "Gbm", "Gm", "Abm", "Am", "Bbm", "Bm",
}

func traktorKeyName(v int) string {
	if v < 0 || v >= len(traktorKeyNames) {
		return ""
	}
	return traktorKeyNames[v]
}

var openKeyRe = regexp.MustCompile(`^0?([1-9]|1[0-2])([dDmM])$`)

// openKeyName converts an Open Key value ("1d" to "12d" major, "1m" to "12m"
// minor) to the standard name the rest of the app understands. 1d is C and 1m
// is Am, and each step up is a fifth. Returns "" for anything else.
func openKeyName(s string) string {
	m := openKeyRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ""
	}
	n, _ := strconv.Atoi(m[1])
	root, ring := 0, 0 // C, major
	if strings.EqualFold(m[2], "m") {
		root, ring = 9, 12 // A, minor
	}
	return traktorKeyNames[ring+(root+7*(n-1))%12]
}

// isTraktorSmartlist reports whether a node is a smart playlist. It holds a
// search query instead of entries, and the query language isn't translated.
func isTraktorSmartlist(n *traktorNode) bool {
	return strings.EqualFold(n.Type, "SMARTLIST")
}

// traktorNodesToImport converts sibling folders and playlists. Smart playlists
// are left out rather than imported as empty ones, and are added to res under
// their folder path, which is prefix.
func traktorNodesToImport(nodes []traktorNode, prefix string, idMap map[string]uint32, res *ImportResult) []PlaylistImport {
	var out []PlaylistImport
	for i := range nodes {
		n := &nodes[i]
		if isTraktorSmartlist(n) {
			res.SmartPlaylistsSkipped = append(res.SmartPlaylistsSkipped, prefix+n.Name)
			continue
		}
		pi := PlaylistImport{Name: n.Name}
		if strings.EqualFold(n.Type, "FOLDER") {
			pi.IsFolder = true
			pi.Children = traktorNodesToImport(n.Subnodes, prefix+n.Name+"/", idMap, res)
		} else if n.Playlist != nil {
			for _, e := range n.Playlist.Rows {
				if id, ok := idMap[e.PrimaryKey.Key]; ok {
					pi.TrackIDs = append(pi.TrackIDs, id)
				}
			}
		}
		out = append(out, pi)
	}
	return out
}

func countTraktorPlaylists(nodes []traktorNode) int {
	n := 0
	for i := range nodes {
		if strings.EqualFold(nodes[i].Type, "FOLDER") {
			n += countTraktorPlaylists(nodes[i].Subnodes)
		} else if !isTraktorSmartlist(&nodes[i]) {
			n++
		}
	}
	return n
}

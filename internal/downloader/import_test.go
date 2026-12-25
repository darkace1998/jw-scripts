package downloader

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/darkace1998/jw-scripts/internal/api"
	"github.com/darkace1998/jw-scripts/internal/config"
)

func writeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func dirNames(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return strings.Join(names, " ")
}

func TestDownloadAllWithoutDownloadOnlyCopiesLocalFiles(t *testing.T) {
	srv, requests := rangeServer(t, content)
	importDir := t.TempDir()
	writeFiles(t, importDir, "a.mp3", "b.mp3")
	dir := t.TempDir()
	data := []*api.Category{{Contents: []interface{}{
		&api.Media{Filename: "a.mp3", LocalPath: filepath.Join(importDir, "a.mp3")},
		&api.Media{Filename: "Title.mp3", URL: srv.URL + "/b.mp3", CopyFrom: filepath.Join(importDir, "b.mp3")},
		&api.Media{Filename: "remote.mp3", URL: srv.URL + "/remote.mp3"},
	}}}

	if err := DownloadAll(&config.Settings{WorkDir: dir, Quiet: 2}, data); err != nil {
		t.Fatal(err)
	}
	if got := dirNames(t, dir); got != "Title.mp3 a.mp3" {
		t.Errorf("files = %q", got)
	}
	if requests.Load() != 0 {
		t.Error("nothing should be downloaded without --download")
	}
}

func TestDownloadAllNFOForSharedStem(t *testing.T) {
	dir := t.TempDir()
	// "Disk" only has its video on disk, "Index" only in the index
	writeFiles(t, dir, "Song.mp3", "song.mp4", "Disk.mp3", "Disk.mp4", "Index.mp3", "Alone.mp3")
	media := func(name string) *api.Media { return &api.Media{Name: name, Filename: name} }
	data := []*api.Category{{
		Contents: []interface{}{media("Song.mp3"), media("song.mp4"), media("Disk.mp3"), media("Index.mp3"), media("Alone.mp3")},
		Unlisted: []*api.Media{media("Index.mp4")},
	}}

	if err := DownloadAll(&config.Settings{WorkDir: dir, Quiet: 2, WriteMetadata: true}, data); err != nil {
		t.Fatal(err)
	}
	want := "Alone.mp3 Alone.nfo Disk.mp3 Disk.mp3.nfo Disk.mp4 Index.mp3 Index.mp3.nfo Song.mp3 Song.mp3.nfo song.mp4 song.nfo"
	if got := dirNames(t, dir); got != want {
		t.Errorf("files = %q\nwant    %q", got, want)
	}
}

func TestRemoveMediaFileKeepsSidecarsOfOtherFiles(t *testing.T) {
	cases := []struct {
		name, remove string
		files        []string
		want         string
	}{
		{"video with audio of the same stem", "v.mp4",
			[]string{"v.mp4", "v.vtt", "v.nfo", "V.mp3", "V.mp3.nfo"}, "V.mp3 V.mp3.nfo"},
		{"audio with video of the same stem", "v.mp3",
			[]string{"v.mp3", "v.mp3.nfo", "v.mp4", "v.vtt", "v.nfo"}, "v.mp4 v.nfo v.vtt"},
		{"video with another video of the same stem", "v.mp4",
			[]string{"v.mp4", "v.m4v", "v.vtt", "v.nfo"}, "v.m4v v.nfo v.vtt"},
		{"single audio with shared NFO", "v.mp3",
			[]string{"v.mp3", "v.mp3.nfo", "v.nfo", "v.vtt"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tc.files...)
			if err := removeMediaFile(dir, tc.remove); err != nil {
				t.Fatal(err)
			}
			if got := dirNames(t, dir); got != tc.want {
				t.Errorf("files = %q, want %q", got, tc.want)
			}
		})
	}
}

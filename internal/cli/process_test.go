package cli

import (
	"crypto/md5" // #nosec G501 - test checksums match the API format
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/darkace1998/jw-scripts/internal/api"
	"github.com/darkace1998/jw-scripts/internal/config"
)

// local has the same length as "downloaded"
const local = "local file"

// importRun runs Process with one indexed video and one imported file with the
// same basename, and returns the files of the library.
func importRun(t *testing.T, s *config.Settings, m *api.Media, unlisted bool) (files map[string]string, playlist string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("downloaded"))
	}))
	t.Cleanup(srv.Close)

	s.ImportDir, s.WorkDir, s.SubDir, s.Quiet = t.TempDir(), t.TempDir(), "lib", 2
	if err := os.WriteFile(filepath.Join(s.ImportDir, "Clip_R720P.mp4"), []byte(local), 0o600); err != nil {
		t.Fatal(err)
	}
	m.URL = srv.URL + "/clip_r720P.mp4"
	m.Name, m.Date = "Indexed Title", 1700000000
	err := Process(s, func() ([]*api.Category, error) {
		cat := &api.Category{Key: "Cat", Name: "Category"}
		if unlisted {
			cat.Unlisted = []*api.Media{m}
		} else {
			cat.Contents = []interface{}{m}
		}
		data := []*api.Category{cat}
		api.AssignFilenames(s, data)
		return data, nil
	})
	if err != nil {
		t.Fatalf("Process() returned error: %v", err)
	}

	files = make(map[string]string)
	entries, err := os.ReadDir(filepath.Join(s.WorkDir, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		b, err := os.ReadFile(filepath.Join(s.WorkDir, "lib", entry.Name())) // #nosec G304 - test temp dir
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(b)
	}
	if s.Mode != "" {
		b, err := os.ReadFile(filepath.Join(s.WorkDir, "playlist.m3u")) // #nosec G304 - test temp dir
		if err != nil {
			t.Fatal(err)
		}
		playlist = string(b)
	}
	return files, playlist
}

func names(files map[string]string) string {
	var result []string
	for name := range files {
		result = append(result, name)
	}
	sort.Strings(result)
	return strings.Join(result, ", ")
}

func TestProcessImportSatisfiesIndexedItem(t *testing.T) {
	for _, friendly := range []bool{false, true} {
		want := "clip_r720P"
		if friendly {
			want = "Indexed Title"
		}
		s := &config.Settings{Download: true, FriendlyFilenames: friendly, WriteMetadata: true, Mode: "m3u"}
		m := &api.Media{Size: int64(len(local))}
		files, playlist := importRun(t, s, m, false)

		if got := names(files); got != want+".mp4, "+want+".nfo" || files[want+".mp4"] != local {
			t.Errorf("friendly=%v: files = %q", friendly, got)
		}
		nfo := files[want+".nfo"]
		for _, part := range []string{"<title>Indexed Title</title>", "<genre>Category</genre>", m.URL, "<premiered>2023-11-14"} {
			if !strings.Contains(nfo, part) {
				t.Errorf("NFO lacks %s:\n%s", part, nfo)
			}
		}
		if strings.Count(playlist, "#EXTINF") != 1 {
			t.Errorf("item listed twice:\n%s", playlist)
		}
	}
}

func TestProcessImportOfUnlistedItemGetsItsName(t *testing.T) {
	s := &config.Settings{FriendlyFilenames: true, Mode: "m3u"}
	files, playlist := importRun(t, s, &api.Media{Size: int64(len(local))}, true)

	if got := names(files); got != "Indexed Title.mp4" {
		t.Errorf("files = %q", got)
	}
	if strings.Count(playlist, "#EXTINF") != 1 {
		t.Errorf("unexpected playlist:\n%s", playlist)
	}
}

func TestProcessImportDifferentFile(t *testing.T) {
	sum := md5.Sum([]byte("downloaded")) // #nosec G401 - test checksum
	downloaded := hex.EncodeToString(sum[:])
	cases := []struct {
		name  string
		media api.Media
		s     config.Settings
	}{
		{"other size", api.Media{}, config.Settings{Download: true}},
		// Same size as the local file, so only the checksum differs
		{"other checksum", api.Media{Size: int64(len(local)), MD5: downloaded}, config.Settings{Download: true, Checksums: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files, _ := importRun(t, &tc.s, &tc.media, false)
			if files["Clip_R720P.mp4"] != local || files["clip_r720P (1).mp4"] != "downloaded" {
				t.Errorf("files = %v", files)
			}
		})
	}
}

func TestProcessImportWithoutDownloadFlag(t *testing.T) {
	files, _ := importRun(t, &config.Settings{}, &api.Media{Size: 1}, false)
	if len(files) != 1 || files["Clip_R720P.mp4"] != local {
		t.Errorf("files = %v", files)
	}
}

func TestProcessWritesMetadataWithoutDownloadFlag(t *testing.T) {
	s := &config.Settings{WorkDir: t.TempDir(), Quiet: 2, WriteMetadata: true}
	if err := os.WriteFile(filepath.Join(s.WorkDir, "a.mp4"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := Process(s, func() ([]*api.Category, error) {
		return []*api.Category{{Contents: []interface{}{&api.Media{Name: "A", Filename: "a.mp4"}}}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.WorkDir, "a.nfo")); err != nil {
		t.Errorf("no NFO written: %v", err)
	}
}

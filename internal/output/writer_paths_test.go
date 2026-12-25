package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/darkace1998/jw-scripts/internal/api"
	"github.com/darkace1998/jw-scripts/internal/config"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	// #nosec G304 - test temp dir
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func localData(filenames ...string) []*api.Category {
	cat := &api.Category{Key: "A"}
	for _, f := range filenames {
		cat.Contents = append(cat.Contents, &api.Media{Name: "V", Filename: f, URL: "http://x/v.mp4"})
	}
	return []*api.Category{cat}
}

func TestValidateSort(t *testing.T) {
	for _, order := range []string{"", "newest", "oldest", "name", "random"} {
		if err := ValidateSort(order); err != nil {
			t.Errorf("ValidateSort(%q) = %v", order, err)
		}
	}
	for _, order := range []string{"date", "Newest", "title"} {
		if err := ValidateSort(order); err == nil || !strings.Contains(err.Error(), "newest, oldest, random") {
			t.Errorf("ValidateSort(%q) = %v, want error listing the orders", order, err)
		}
	}
}

func TestPlaylistDirectoryIsCreated(t *testing.T) {
	for _, output := range []string{"playlist.m3u", filepath.Join("sub", "list.m3u")} {
		workDir := filepath.Join(t.TempDir(), "music")
		s := &config.Settings{Quiet: 2, WorkDir: workDir, Mode: "m3u", OutputFilename: output, Append: true}
		if err := CreateOutput(s, makeData("https://example.com/a.mp4")); err != nil {
			t.Fatalf("CreateOutput(%s): %v", output, err)
		}
		if !strings.Contains(readFile(t, filepath.Join(workDir, output)), "a.mp4") {
			t.Errorf("%s: entry missing", output)
		}
	}
}

func TestRunAndStdoutPathsWorkFromCurrentDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, filepath.Join("lib", "jwb-E", "x.mp4"), "")
	writeFile(t, "-x.mp4", "")

	for _, mode := range []string{"run", "stdout"} {
		for _, tc := range []struct{ workDir, subDir, file, want string }{
			{"lib", "jwb-E", "x.mp4", filepath.Join("lib", "jwb-E", "x.mp4")},
			{".", "", "-x.mp4", "./-x.mp4"},
		} {
			s := &config.Settings{Mode: mode, WorkDir: tc.workDir, SubDir: tc.subDir}
			got := mediaSource(s, &api.Media{Filename: tc.file, URL: "http://x/v.mp4"})
			if got != tc.want {
				t.Errorf("%s: got %q, want %q", mode, got, tc.want)
			}
		}
	}
}

func TestCommandWriterKeepsCommandSlice(t *testing.T) {
	command := make([]string, 2, 8)
	command[0] = filepath.Join(t.TempDir(), "no-such-player")
	command[1] = "--flag"

	w := NewCommandWriter(&config.Settings{Command: command})
	w.Add(PlaylistEntry{Source: "x.mp4"})
	if err := w.Dump(); err == nil {
		t.Fatal("expected an error for a missing player")
	}
	if got := command[:3][2]; got != "" {
		t.Errorf("Dump wrote %q into the command's backing array", got)
	}
}

func TestHTMLLinksAreEncoded(t *testing.T) {
	dir := t.TempDir()
	names := []string{"Why Study the Bible?.mp4", "a#b 100%.mp4", "Psalm 1: A & B.mp4"}
	for _, name := range names {
		writeFile(t, filepath.Join(dir, name), "")
	}
	data := localData(names...)
	data[0].Contents = append(data[0].Contents, &api.Media{Name: "R", URL: "https://example.com/r.mp4?a=1&b=%20"})
	s := &config.Settings{Quiet: 2, WorkDir: dir, Mode: "html", OutputFilename: "p.html"}
	if err := CreateOutput(s, data); err != nil {
		t.Fatal(err)
	}
	s.Append = true
	if err := CreateOutput(s, data); err != nil {
		t.Fatal(err)
	}

	got := readFile(t, filepath.Join(dir, "p.html"))
	for _, href := range []string{
		`href="Why%20Study%20the%20Bible%3F.mp4"`,
		`href="a%23b%20100%25.mp4"`,
		`href="./Psalm%201:%20A%20&amp;%20B.mp4"`,
		`href="https://example.com/r.mp4?a=1&amp;b=%20"`,
	} {
		if n := strings.Count(got, href); n != 1 {
			t.Errorf("%s appears %d times, want 1:\n%s", href, n, got)
		}
	}
	if n := strings.Count(got, "<a "); n != 4 {
		t.Errorf("appending the same entries gave %d links, want 4:\n%s", n, got)
	}
}

func TestHTMLAppendRecognisesOldRawLinks(t *testing.T) {
	dir := t.TempDir()
	// Literal %, a non-breaking space (%q wrote \u00a0) and a backslash (%q doubled it)
	names := []string{"100%25 sure?.mp4", "a\u00a0b & c.mp4"}
	old := `<a href="100%25 sure?.mp4">V</a><br>` + "\n" +
		`<a href="a\u00a0b &amp; c.mp4">V</a><br>` + "\n"
	if filepath.Separator == '/' {
		names = append(names, `back\slash.mp4`)
		old += `<a href="back\\slash.mp4">V</a><br>` + "\n"
	}
	for _, name := range names {
		writeFile(t, filepath.Join(dir, name), "")
	}
	writeFile(t, filepath.Join(dir, "p.html"),
		"<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"/></head><body>\n"+old+"</body></html>\n")

	s := &config.Settings{Quiet: 2, WorkDir: dir, Mode: "html", OutputFilename: "p.html", Append: true}
	if err := CreateOutput(s, localData(names...)); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(dir, "p.html"))
	if n := strings.Count(got, "<a "); n != len(names) {
		t.Errorf("got %d links, want %d:\n%s", n, len(names), got)
	}
}

func TestAppendToFileWithoutFinalNewline(t *testing.T) {
	const head = "<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"/></head><body>\n"
	const link = "<a href=\"https://example.com/b.mp4\">Video A</a><br>\n"
	for _, tc := range []struct{ mode, old, want string }{
		{"txt", "old.mp4", "old.mp4\nhttps://example.com/b.mp4\n"},
		{"m3u", "#EXTM3U", "#EXTM3U\n#EXTINF:0, Video A\nhttps://example.com/b.mp4\n"},
		{"html", head + "<p>mine</p>", head + "<p>mine</p>\n" + link + "</body></html>\n"},
		{"html", head + "</body></html>", head + link + "</body></html>\n"},
	} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "p"), tc.old)
		s := &config.Settings{Quiet: 2, WorkDir: dir, Mode: tc.mode, OutputFilename: "p", Append: true}
		if err := CreateOutput(s, makeData("https://example.com/b.mp4")); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, filepath.Join(dir, "p")); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.mode, got, tc.want)
		}
	}
}

func TestCleanSymlinksKeepsLinkedDataDirectory(t *testing.T) {
	dir := t.TempDir()
	disk := t.TempDir()
	dataDir := filepath.Join(dir, "jwb-E")
	if err := os.Symlink(disk, dataDir); err != nil {
		t.Skipf("cannot create symlinks in this environment: %v", err)
	}
	writeFile(t, filepath.Join(disk, "Old", "keep.txt"), "")
	stale := filepath.Join(disk, "Old", "stale.mp4")
	if err := os.Symlink("../gone.mp4", stale); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(dir, "Old Name")
	if err := os.Symlink(filepath.Join("jwb-E", "Old"), home); err != nil {
		t.Fatal(err)
	}

	s := &config.Settings{Quiet: 2, WorkDir: dir, SubDir: "jwb-E", Mode: "filesystem", CleanAllSymlinks: true}
	if err := CreateOutput(s, []*api.Category{{Key: "New", Name: "New"}}); err != nil {
		t.Fatal(err)
	}

	if target, err := os.Readlink(dataDir); err != nil || target != disk {
		t.Errorf("data directory link was replaced: %q, %v", target, err)
	}
	for _, link := range []string{stale, home} {
		if _, err := os.Lstat(link); !os.IsNotExist(err) {
			t.Errorf("expected %s to be removed", link)
		}
	}
}

func checkLink(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.Readlink(path)
	if err != nil {
		t.Errorf("missing link %s: %v", path, err)
	} else if got != filepath.FromSlash(want) {
		t.Errorf("%s points to %q, want %q", path, got, want)
	}
}

func TestFilesystemListsItemsWithTheSameName(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.mp4", "b.mp4", "c.mp4"} {
		writeFile(t, filepath.Join(dir, "jwb-E", f), "")
	}
	media := func(file string) *api.Media { return &api.Media{Filename: file, FriendlyName: "Song.mp4"} }
	data := []*api.Category{
		{Key: "A", Name: "Vol. 1", Home: true, Contents: []interface{}{
			media("a.mp4"), media("b.mp4"), media("a.mp4"),
			&api.Category{Key: "S1", Name: "No. 1"},
			&api.Category{Key: "S2", Name: "No. 1"},
		}},
		{Key: "B", Name: "Vol. 1", Home: true},
	}
	s := &config.Settings{Quiet: 2, WorkDir: dir, SubDir: "jwb-E", Mode: "filesystem"}
	if err := CreateOutput(s, data); err != nil {
		t.Skipf("cannot create symlinks in this environment: %v", err)
	}

	cat := filepath.Join(dir, "jwb-E", "A")
	check := func() {
		t.Helper()
		checkLink(t, filepath.Join(cat, "Song.mp4"), "../a.mp4")
		checkLink(t, filepath.Join(cat, "Song (1).mp4"), "../b.mp4")
		checkLink(t, filepath.Join(cat, "No. 1"), "../S1")
		checkLink(t, filepath.Join(cat, "No. 1 (1)"), "../S2")
		checkLink(t, filepath.Join(dir, "Vol. 1"), "jwb-E/A")
		checkLink(t, filepath.Join(dir, "Vol. 1 (1)"), "jwb-E/B")
		if entries, err := os.ReadDir(cat); err != nil || len(entries) != 4 {
			t.Errorf("expected 4 links, got %v (%v)", entries, err)
		}
	}
	check()
	if err := CreateOutput(s, data); err != nil {
		t.Fatal(err)
	}
	check()

	// A dangling link is replaced instead of being numbered around
	if err := os.Remove(filepath.Join(cat, "Song.mp4")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../gone.mp4", filepath.Join(cat, "Song.mp4")); err != nil {
		t.Fatal(err)
	}
	if err := CreateOutput(s, data); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestFilesystemShortensLongNames(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.mp4", "b.mp4"} {
		writeFile(t, filepath.Join(dir, "jwb-E", f), "")
	}
	// 2-byte runes, so that the byte limit falls inside one
	long := strings.Repeat("é", 200) + ".mp4"
	data := []*api.Category{{Key: "A", Contents: []interface{}{
		&api.Media{Filename: "a.mp4", FriendlyName: long},
		&api.Media{Filename: "b.mp4", FriendlyName: long},
	}}}
	s := &config.Settings{Quiet: 2, WorkDir: dir, SubDir: "jwb-E", Mode: "filesystem"}
	if err := CreateOutput(s, data); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(filepath.Join(dir, "jwb-E", "A"))
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 links, got %v (%v)", entries, err)
	}
	for _, e := range entries {
		if len(e.Name()) > 255 || !utf8.ValidString(e.Name()) || filepath.Ext(e.Name()) != ".mp4" {
			t.Errorf("bad link name (%d bytes): %q", len(e.Name()), e.Name())
		}
	}
}

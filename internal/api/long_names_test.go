package api

import (
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/darkace1998/jw-scripts/internal/config"
)

// checkName checks that name can be downloaded (with ".part" added).
func checkName(t *testing.T, name, ext string) {
	t.Helper()
	if len(name) > 250 || !utf8.ValidString(name) || filepath.Ext(name) != ext {
		t.Errorf("unusable name of %d bytes: %q", len(name), name)
	}
	stem := strings.TrimSuffix(name, ext)
	if strings.TrimRight(stem, ". ") != stem {
		t.Errorf("name has a trailing dot or space: %q", name)
	}
}

func TestLongFriendlyNamesAreShortened(t *testing.T) {
	title := strings.Repeat("ქართული ", 40) // 3 bytes per letter
	a := &Media{Name: title, URL: "https://x/a.mp4", SubtitleURL: "https://x/a.vtt", Date: 1}
	b := &Media{Name: title, URL: "https://x/b.mp4", Date: 2}
	AssignFilenames(&config.Settings{FriendlyFilenames: true}, []*Category{{Contents: []interface{}{a, b}}})

	for _, m := range []*Media{a, b} {
		checkName(t, m.Filename, ".mp4")
		checkName(t, m.FriendlyName, ".mp4")
		if len(m.Filename) < 200 {
			t.Errorf("shortened too much: %d bytes", len(m.Filename))
		}
	}
	checkName(t, a.SubtitleFilename, ".vtt")
	if a.Filename == b.Filename {
		t.Error("expected different names")
	}
}

func TestShortNamesAreUnchanged(t *testing.T) {
	name := strings.Repeat("a", 246) + ".mp4" // 250 bytes
	if got := FormatFilename(name, true); got != name {
		t.Errorf("a name of 250 bytes changed to %q", got)
	}
	used := map[string]bool{strings.Repeat("a", 242) + ".mp4": true}
	want := strings.Repeat("a", 242) + " (1).mp4" // 250 bytes
	if got := makeUniqueFilename(strings.Repeat("a", 242)+".mp4", used); got != want {
		t.Errorf("makeUniqueFilename() = %q, want %q", got, want)
	}

	// The suffix must fit too
	used = map[string]bool{name: true}
	got := makeUniqueFilename(name, used)
	checkName(t, got, ".mp4")
	if !strings.HasSuffix(got, " (1).mp4") {
		t.Errorf("makeUniqueFilename() = %q", got)
	}
}

func TestFormatFilenameShortensDirectoryNames(t *testing.T) {
	// A dot inside a long title is not an extension
	title := "Part 1. " + strings.Repeat("ไทย", 40)
	got := FormatFilename(title, false)
	if len(got) > 250 || len(got) < 200 || !utf8.ValidString(got) || !strings.HasPrefix(title, got) {
		t.Errorf("FormatFilename() = %d bytes: %q", len(got), got)
	}
	if got := FormatFilename(strings.Repeat("a", 239)+". "+strings.Repeat("b", 30), false); got != strings.Repeat("a", 239) {
		t.Errorf("trailing dot not removed: %q", got)
	}
}

func TestAssignFilenamesShortensLongImportNames(t *testing.T) {
	// Too long to be copied via a ".part" file
	long := func(c string) *Media {
		return &Media{Filename: strings.Repeat("a", 247) + c + ".mp3", LocalPath: "/import/" + c}
	}
	a, b := long("b"), long("c")
	data := []*Category{{Contents: []interface{}{a, b}}}
	AssignFilenames(&config.Settings{}, data)
	first, second := a.Filename, b.Filename
	AssignFilenames(&config.Settings{}, data)

	checkName(t, a.Filename, ".mp3")
	checkName(t, b.Filename, ".mp3")
	if a.Filename == b.Filename || a.Filename != first || b.Filename != second {
		t.Errorf("unexpected names %q and %q", a.Filename, b.Filename)
	}
}

// A long name whose only dot is near the start has no extension to keep.
func TestMakeUniqueFilenameLongNameWithEarlyDot(t *testing.T) {
	name := "1. " + strings.Repeat("a", maxNameBytes-3)
	used := map[string]bool{}
	first := makeUniqueFilename(name, used)
	second := makeUniqueFilename(name, used)
	if first != name {
		t.Errorf("first name changed to %q", first)
	}
	if second == first || len(second) > maxNameBytes || !strings.HasSuffix(second, " (1)") {
		t.Errorf("second name = %q (%d bytes)", second, len(second))
	}
}

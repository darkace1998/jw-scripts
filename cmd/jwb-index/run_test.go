package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/darkace1998/jw-scripts/internal/config"
)

func TestOfflineImport(t *testing.T) {
	importDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(importDir, "a.mp4"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &config.Settings{ImportDir: importDir, WorkDir: t.TempDir(), Lang: "E", IncludeCategories: []string{"VideoOnDemand"}}
	if !offlineImport(s) {
		t.Fatal("expected an offline import")
	}

	// Indexing announces every category it requests
	stderr, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = stderr
	err = run(s)
	os.Stderr = old
	if err != nil {
		t.Fatalf("run() returned error: %v", err)
	}
	if out, _ := os.ReadFile(stderr.Name()); strings.Contains(string(out), "indexing:") {
		t.Errorf("an offline import must not index:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(s.WorkDir, "jwb-E", "a.mp4")); err != nil {
		t.Errorf("file not imported: %v", err)
	}
	for _, other := range []config.Settings{{Download: true}, {DownloadSubtitles: true}, {Mode: "txt"}, {WriteMetadata: true}} {
		other.ImportDir = importDir
		if offlineImport(&other) {
			t.Errorf("%+v needs the index", other)
		}
	}
}

func TestRunValidatesFlags(t *testing.T) {
	// --metadata alone is enough; the invalid --sort stops before indexing
	err := run(&config.Settings{WriteMetadata: true, Sort: "bogus", Quiet: 2})
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected the sort order to be rejected, got %v", err)
	}
}

func TestSetDateRange(t *testing.T) {
	now := time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC).Unix() - 1
	since := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC).Unix()
	cases := []struct {
		name     string
		since    string
		latest   bool
		min, max int64
	}{
		{"neither", "", false, 0, 0},
		{"since", "2020-01-02", false, since, 0},
		{"latest", "", true, time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC).Unix(), end},
		{"since with latest", "2020-01-02", true, since, end},
	}
	for _, tc := range cases {
		s := &config.Settings{Latest: tc.latest, Quiet: 2}
		if err := setDateRange(s, tc.since, now); err != nil {
			t.Fatal(err)
		}
		if s.MinDate != tc.min || s.MaxDate != tc.max {
			t.Errorf("%s: range %d-%d, want %d-%d", tc.name, s.MinDate, s.MaxDate, tc.min, tc.max)
		}
	}
}

func TestFlagErrorPrintedOnce(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "--no-such-flag").CombinedOutput()
	if err == nil || strings.Count(string(out), "unknown flag") != 1 {
		t.Errorf("expected one error message, got %v:\n%s", err, out)
	}
}

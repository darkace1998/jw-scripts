package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/darkace1998/jw-scripts/internal/config"
)

func TestExcludeAppliesToRequestedCategories(t *testing.T) {
	got, err := includedCategories([]string{"A", JWBroadcastingCategory, "B"}, []string{JWBroadcastingCategory, "B"})
	if err != nil || !slices.Equal(got, []string{"A"}) {
		t.Errorf("includedCategories() = %v, %v", got, err)
	}

	err = run(&config.Settings{Download: true, Quiet: 2, WorkDir: t.TempDir(),
		IncludeCategories: []string{"A"}, ExcludeCategories: []string{"A"}})
	if err == nil || !strings.Contains(err.Error(), "--exclude") {
		t.Errorf("expected an error when nothing is left, got %v", err)
	}
}

func TestRunValidatesFlags(t *testing.T) {
	// --metadata alone is enough; the invalid --sort stops before indexing
	err := run(&config.Settings{WriteMetadata: true, Sort: "bogus", Quiet: 2})
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected the sort order to be rejected, got %v", err)
	}
}

func TestFlagErrorPrintedOnce(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "--no-such-flag").CombinedOutput()
	if err == nil || strings.Count(string(out), "unknown flag") != 1 {
		t.Errorf("expected one error message, got %v:\n%s", err, out)
	}
}

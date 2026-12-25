package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/darkace1998/jw-scripts/internal/config"
)

// mediaByURL returns the listed media of data by URL.
func mediaByURL(data []*Category) map[string]*Media {
	result := make(map[string]*Media)
	for _, cat := range data {
		for _, item := range cat.Contents {
			if m, ok := item.(*Media); ok {
				result[m.URL] = m
			}
		}
	}
	return result
}

func TestParseBroadcastingDateFilterKeepsNames(t *testing.T) {
	const category = `{"category":{"key":"Root","name":"Root","media":[
{"title":"Video","primaryCategory":"Root","firstPublished":"2020-01-01T00:00:00Z","files":[{"progressiveDownloadURL":"https://x/old.mp4","label":"720p"}]},
{"title":"Video","primaryCategory":"Root","firstPublished":"2024-01-01T00:00:00Z","files":[{"progressiveDownloadURL":"https://x/new.mp4","label":"720p"}]}]}}`
	srv := fakeMediator(t, map[string]string{"Root": category})
	minDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC).Unix()

	for _, update := range []bool{false, true} {
		s := &config.Settings{Lang: "E", Quiet: 2, Quality: 720, FriendlyFilenames: true,
			MinDate: minDate, Update: update, IncludeCategories: []string{"Root"}}
		data, err := testClient(srv, s).ParseBroadcasting()
		if err != nil {
			t.Fatal(err)
		}
		// Callers assign names again on combined results
		AssignFilenames(s, data)

		media := mediaByURL(data)
		if len(media) != 1 {
			t.Fatalf("update=%v: media outside the date range must not be listed, got %v", update, media)
		}
		if got := media["https://x/new.mp4"].Filename; got != "Video (1).mp4" {
			t.Errorf("update=%v: Filename = %q, want the name it has without a date filter", update, got)
		}
	}
}

func TestParseBroadcastingUpdateWithoutResults(t *testing.T) {
	srv := fakeMediator(t, map[string]string{"Root": rootCategory, "Sub": subCategory})
	s := &config.Settings{Lang: "E", Quiet: 2, MinDate: time.Now().Unix(), Update: true, IncludeCategories: []string{"Root"}}

	data, err := testClient(srv, s).ParseBroadcasting()
	if err != nil || len(data) != 0 {
		t.Errorf("expected no categories, got %v, %v", data, err)
	}
}

func TestParseBroadcastingUpdateNamesCategories(t *testing.T) {
	// "Later" is the primary category of a video and is visited after it;
	// "Listed" is only known from a subcategory list.
	const root = `{"category":{"key":"Root","name":"Root","subcategories":[{"key":"Later","name":"Later Name"},{"key":"Listed","name":"Listed Name"}],
"media":[{"title":"A","primaryCategory":"Later","files":[{"progressiveDownloadURL":"https://x/a.mp4","label":"720p"}]},
{"title":"B","primaryCategory":"Listed","files":[{"progressiveDownloadURL":"https://x/b.mp4","label":"720p"}]},
{"title":"C","primaryCategory":"Root","files":[{"progressiveDownloadURL":"https://x/c.mp4","label":"720p"}]}]}}`
	srv := fakeMediator(t, map[string]string{"Root": root, "Later": `{"category":{"key":"Later","name":"Later Name"}}`})
	s := &config.Settings{Lang: "E", Quiet: 2, Quality: 720, Update: true, IncludeCategories: []string{"Root"}}

	data, err := testClient(srv, s).ParseBroadcasting()
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]string)
	for _, cat := range data {
		got[cat.Key] = cat.Name
	}
	want := map[string]string{"Root": "Root", "Later": "Later Name", "Listed": "Listed Name"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("category names = %v, want %v", got, want)
	}
}

func TestGetBroadcastingMP3sDateFilterKeepsNames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pub") != fmt.Sprintf("jwb-%d", jwbIssue(time.Now())) {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `{"files":{"E":{"MP3":[
			{"title":"Program","file":{"url":"https://x/old.mp3","modifiedDatetime":"2020-01-01 10:00:00"},"track":1},
			{"title":"Program","file":{"url":"https://x/new.mp3","modifiedDatetime":"2024-01-01 10:00:00"},"track":2}]}}}`)
	}))
	t.Cleanup(srv.Close)
	s := &config.Settings{Lang: "E", Quiet: 2, FriendlyFilenames: true, MinDate: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC).Unix()}

	data, err := testClient(srv, s).GetBroadcastingMP3s()
	if err != nil {
		t.Fatal(err)
	}
	media := mediaByURL(data)
	if len(media) != 1 || media["https://x/new.mp3"].Filename != "Program (1).mp3" {
		t.Errorf("unexpected media: %v", media)
	}
}

func TestGetBroadcastingMP3sIssueRange(t *testing.T) {
	// jwb-143 is November and jwb-144 December 2026
	for issue, month := range map[int]time.Time{
		1:   time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC),
		143: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
		144: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	} {
		if got := jwbIssue(month); got != issue {
			t.Errorf("jwbIssue(%s) = %d, want %d", month.Format("2006-01"), got, issue)
		}
	}

	var mu sync.Mutex
	requested := make(map[string]bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requested[r.URL.Query().Get("pub")] = true
		mu.Unlock()
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	now := time.Now()
	if _, err := testClient(srv, &config.Settings{Lang: "E", Quiet: 2}).GetBroadcastingMP3s(); err != nil {
		t.Fatal(err)
	}

	current := (now.Year()-2015)*12 + int(now.Month())
	if len(requested) != 38 || !requested[fmt.Sprintf("jwb-%d", current+1)] || !requested[fmt.Sprintf("jwb-%d", current-36)] {
		t.Errorf("want issues %d to %d, got %d requests: %v", current-36, current+1, len(requested), requested)
	}
}

func TestGetBestVideoAboveLimit(t *testing.T) {
	file := func(label string, subtitled bool) File {
		return File{ProgressiveDownloadURL: fmt.Sprintf("%s-%v", label, subtitled), Label: label, Subtitled: subtitled}
	}
	testCases := []struct {
		name    string
		files   []File
		quality int
		subs    bool
		want    string
	}{
		{"lowest above the limit", []File{file("720p", false), file("240p", false), file("480p", false)}, 100, false, "240p-false"},
		{"subtitle preference first", []File{file("240p", false), file("720p", true), file("480p", true)}, 100, true, "480p-true"},
		{"numeric before unknown", []File{file("", false), file("720p", false)}, 100, false, "720p-false"},
		{"unknown with preferred subtitles", []File{file("720p", false), file("HD", true)}, 100, true, "HD-true"},
		{"only unknown", []File{file("HD", false), file("SD", false)}, 100, false, "HD-false"},
		{"something fits", []File{file("1080p", true), file("240p", false)}, 240, true, "240p-false"},
	}
	for _, tc := range testCases {
		got := getBestVideo(tc.files, tc.quality, tc.subs)
		if got == nil || got.ProgressiveDownloadURL != tc.want {
			t.Errorf("%s: got %+v, want %s", tc.name, got, tc.want)
		}
	}
}

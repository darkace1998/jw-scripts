package importer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/darkace1998/jw-scripts/internal/api"
	"github.com/darkace1998/jw-scripts/internal/config"
	"github.com/darkace1998/jw-scripts/internal/downloader"
)

// fileKey identifies a media file by its name (ignoring case) and size.
type fileKey struct {
	name string
	size int64
}

// Merge adds the imported media (as returned by Scan) to the indexed data.
//
// An imported file is the same file as an indexed item when its name matches
// the basename of the item's URL and both have the same size (and, with
// --checksum, the same MD5). The item is then copied from that file instead of
// being downloaded (Media.CopyFrom), and the file is not imported a second
// time under its own name.
func Merge(s *config.Settings, data, imported []*api.Category) []*api.Category {
	files := make(map[fileKey]*api.Media)
	for _, cat := range imported {
		for _, item := range cat.Contents {
			if m, ok := item.(*api.Media); ok && m.Size > 0 {
				files[fileKey{strings.ToLower(m.Filename), m.Size}] = m
			}
		}
	}

	// An item listed in several categories is only verified once
	verified := make(map[[2]string]bool)
	same := func(m *api.Media, path string) bool {
		if !s.Checksums || m.MD5 == "" {
			return true
		}
		key := [2]string{path, m.MD5}
		ok, done := verified[key]
		if !done {
			ok = sameContent(s, m, path)
			verified[key] = ok
		}
		return ok
	}

	matched := make(map[fileKey]bool)
	listed := make(map[fileKey]bool)
	match := func(m *api.Media) (fileKey, bool) {
		if m.LocalPath != "" || m.URL == "" || m.Size <= 0 {
			return fileKey{}, false
		}
		key := fileKey{strings.ToLower(filepath.Base(m.URL)), m.Size}
		file := files[key]
		if file == nil || !same(m, file.LocalPath) {
			return key, false
		}
		m.CopyFrom = file.LocalPath
		matched[key] = true
		return key, true
	}
	for _, cat := range data {
		for _, item := range cat.Contents {
			if m, ok := item.(*api.Media); ok {
				if key, ok := match(m); ok {
					listed[key] = true
				}
			}
		}
	}

	// A file matching only an item outside the date range stays in the list
	// of imported media, but as that item, so that it gets the same name as
	// without a date filter.
	replacement := make(map[fileKey]*api.Media)
	for _, cat := range data {
		for _, m := range cat.Unlisted {
			if key, ok := match(m); ok && !listed[key] {
				clone := *m
				replacement[key] = &clone
			}
		}
	}

	for _, cat := range imported {
		var contents []interface{}
		for _, item := range cat.Contents {
			if m, ok := item.(*api.Media); ok {
				key := fileKey{strings.ToLower(m.Filename), m.Size}
				if matched[key] {
					if r := replacement[key]; r != nil {
						contents = append(contents, r)
						delete(replacement, key)
					}
					continue
				}
			}
			contents = append(contents, item)
		}
		cat.Contents = contents
		if len(contents) > 0 {
			data = append(data, cat)
		}
	}
	return data
}

// sameContent compares the MD5 checksum of an imported file with that of an
// indexed item of the same name and size.
func sameContent(s *config.Settings, m *api.Media, path string) bool {
	ok, err := downloader.CheckMD5(path, m.MD5)
	if s.Quiet < 2 {
		switch {
		case err != nil:
			fmt.Fprintf(os.Stderr, "could not verify %s: %v\n", path, err)
		case !ok:
			fmt.Fprintf(os.Stderr, "checksum mismatch, not used for %s: %s\n", m.Name, path)
		}
	}
	return err == nil && ok
}

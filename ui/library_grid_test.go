package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"

	"aimimd/internal/session"
	"aimimd/internal/workspace"
)

func libraryNames(list []*workspace.Entry) []string {
	out := make([]string, len(list))
	for i, e := range list {
		out[i] = e.Name
	}
	return out
}

func TestLibraryMetricsStayStableWithinAColumn(t *testing.T) {
	a := libraryMetricsFor(1000)
	b := libraryMetricsFor(1010)
	if a != b {
		t.Fatalf("metrics changed within a column: %+v vs %+v", a, b)
	}
	c := libraryMetricsFor(1400)
	if c == a {
		t.Fatalf("metrics did not change across columns: %+v", c)
	}
}

func TestSortLibraryEntries(t *testing.T) {
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	dir := filepath.Clean("w/dir")
	a := filepath.Clean("w/a.md")
	b := filepath.Clean("w/b.md")
	entries := []*workspace.Entry{
		{Name: "b.md", DisplayName: "Beta", Path: b, ModTime: base.Add(2 * time.Hour), CreatedAt: base.Add(time.Hour)},
		{Name: "a.md", DisplayName: "Alpha", Path: a, ModTime: base, CreatedAt: base},
		{Name: "dir", DisplayName: "dir", Path: dir, IsDir: true, ModTime: base.Add(time.Hour), CreatedAt: base.Add(3 * time.Hour)},
	}

	cases := []struct {
		name     string
		settings session.Settings
		opened   map[string]int64
		want     []string
	}{
		{
			name:     "manual keeps scan order with folders first",
			settings: session.Settings{LibrarySort: "manual", LibraryFoldersFirst: true},
			want:     []string{"dir", "b.md", "a.md"},
		},
		{
			name:     "modified newest first",
			settings: session.Settings{LibrarySort: "modified"},
			want:     []string{"b.md", "dir", "a.md"},
		},
		{
			name:     "created newest first",
			settings: session.Settings{LibrarySort: "created"},
			want:     []string{"dir", "b.md", "a.md"},
		},
		{
			name:     "title ascending",
			settings: session.Settings{LibrarySort: "title"},
			want:     []string{"a.md", "b.md", "dir"},
		},
		{
			name:     "visited newest first",
			settings: session.Settings{LibrarySort: "visited"},
			opened:   map[string]int64{a: 100, b: 200, dir: 150},
			want:     []string{"b.md", "dir", "a.md"},
		},
		{
			name:     "pinned beats the sort key",
			settings: session.Settings{LibrarySort: "modified", Pinned: []string{a}},
			want:     []string{"a.md", "b.md", "dir"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := libraryNames(sortLibraryEntries(entries, tc.settings, tc.opened))
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("order = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestThumbnailDocCapsBlocksAndDropsFrontmatter(t *testing.T) {
	src := "---\ntitle: x\n---\n\n" + strings.Repeat("## Heading\n\nBody text.\n\n", 30)
	doc := thumbnailDoc(src)
	if len(doc.Blocks) != thumbBlocks {
		t.Fatalf("blocks = %d, want %d", len(doc.Blocks), thumbBlocks)
	}
	for _, b := range doc.Blocks {
		if c, ok := b.(textview.Custom); ok && c.Name == "frontmatter" {
			t.Fatal("frontmatter block survived the thumbnail clip")
		}
	}
}

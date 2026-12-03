package ui

import (
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"

	"aimimd/internal/workspace"
)

// thumbBlocks caps how much of a document a library card preview renders.
const thumbBlocks = 24

// thumbDoc is a parsed document head a library card draws. empty caches files
// that have no renderable blocks so they are not re-read on every redraw.
type thumbDoc struct {
	doc   textview.Document
	empty bool
}

// ThumbFor returns the parsed card thumbnail for entry, scheduling an
// asynchronous bounded head read the first time it is asked for.
func (st *AppState) ThumbFor(entry *workspace.Entry) (textview.Document, bool) {
	_ = st.ThumbVersion.Get()
	if entry == nil || entry.IsDir {
		return textview.Document{}, false
	}
	key := thumbKey(entry)
	if val, ok := st.thumbCache.Load(key); ok {
		td := val.(thumbDoc)
		if td.empty {
			return textview.Document{}, false
		}
		return td.doc, true
	}
	if _, loading := st.thumbInFlight.LoadOrStore(key, true); !loading {
		path := entry.Path
		go func() {
			defer st.thumbInFlight.Delete(key)
			head, err := workspace.ReadHead(path, 16*1024)
			if err != nil {
				return
			}
			doc := thumbnailDoc(head)
			entryVal := thumbDoc{doc: doc, empty: len(doc.Blocks) == 0}
			// shortcut: a full cache is dropped whole rather than aged out,
			// which only costs a re-read of the visible cards.
			if atomic.AddInt64(&st.thumbCount, 1) > 400 {
				st.thumbCache.Clear()
				atomic.StoreInt64(&st.thumbCount, 1)
			}
			st.thumbCache.Store(key, entryVal)
			if !entryVal.empty {
				st.CX.Post(func() {
					st.ThumbVersion.Update(func(n int) int { return n + 1 })
				})
			}
		}()
	}
	return textview.Document{}, false
}

// thumbnailDoc parses a document head into at most thumbBlocks blocks,
// dropping the frontmatter card the filename already covers.
func thumbnailDoc(head string) textview.Document {
	if i := strings.LastIndexByte(head, '\n'); i > 0 {
		head = head[:i+1]
	}
	doc := textview.ParseWith(head, textview.Options{
		NoMath:      true,
		NoAlerts:    false,
		Frontmatter: true,
	})
	out := make([]textview.Block, 0, thumbBlocks)
	for _, b := range doc.Blocks {
		if c, ok := b.(textview.Custom); ok && c.Name == "frontmatter" {
			continue
		}
		if len(out) >= thumbBlocks {
			break
		}
		out = append(out, b)
	}
	doc.Blocks = out
	doc.Footnotes = nil
	return doc
}

func (st *AppState) invalidateThumb(path string) {
	clean := strings.ToLower(filepath.Clean(path))
	st.thumbCache.Range(func(k, _ any) bool {
		if ks, ok := k.(string); ok && strings.HasPrefix(ks, clean+"|") {
			st.thumbCache.Delete(k)
		}
		return true
	})
	st.ThumbVersion.Update(func(n int) int { return n + 1 })
}

func thumbKey(e *workspace.Entry) string {
	return strings.ToLower(filepath.Clean(e.Path)) + "|" + e.ModTime.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(e.Size, 10)
}

// clearPreviewCaches drops per-file previews and image sizes when the library
// root changes; they rebuild on demand and otherwise grow for the session.
func (st *AppState) clearPreviewCaches() {
	st.thumbCache.Clear()
	st.thumbInFlight.Clear()
	atomic.StoreInt64(&st.thumbCount, 0)
	st.imageSizes.Clear()
	st.svgMu.Lock()
	st.svgEntries = nil
	st.svgMu.Unlock()
}

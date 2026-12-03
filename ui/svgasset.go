package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	svgAssetLimit   = 2 << 20
	svgAssetTimeout = 10 * time.Second
)

// svgEntry is one SVG source's load state, shared by every row that shows it.
type svgEntry struct {
	doc     *core.SVG
	failed  bool
	signal  *core.Signal[*core.SVG]
	started bool
}

// isSVGSource reports sources likely to be an SVG: the platform image decoder
// draws an SVG's shapes but no text, so a badge loses the label that makes it
// readable and SVGView is used instead.
func isSVGSource(src string) bool {
	lower := strings.ToLower(src)
	if i := strings.IndexAny(lower, "?#"); i >= 0 {
		lower = lower[:i]
	}
	if strings.HasSuffix(lower, ".svg") || strings.HasSuffix(lower, ".svgz") {
		return true
	}
	u, err := url.Parse(src)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "img.shields.io", "shields.io", "badgen.net", "awesomensgo.dev", "badge.fury.io":
		return true
	}
	return false
}

// svgFor returns the parsed document for src, starting one background load on
// first use. Until it arrives, or when it failed, the caller falls back to the
// raster image.
func (st *AppState) svgFor(src string) (doc *core.SVG, signal *core.Signal[*core.SVG], failed bool) {
	st.svgMu.Lock()
	defer st.svgMu.Unlock()
	if st.svgEntries == nil {
		st.svgEntries = map[string]*svgEntry{}
	}
	e := st.svgEntries[src]
	if e == nil {
		// Tie the cached signal to the app scope so virtualized list rows
		// scrolling off-screen never dispose a shared entry's signal.
		e = &svgEntry{signal: core.NewSignal(st.CX, (*core.SVG)(nil))}
		st.svgEntries[src] = e
	}
	if e.started || e.doc != nil || e.failed {
		return e.doc, e.signal, e.failed
	}
	e.started = true
	go func() {
		doc, err := loadSVG(src)
		st.svgMu.Lock()
		if err != nil {
			e.failed = true
		} else {
			e.doc = doc
		}
		st.svgMu.Unlock()
		if err == nil {
			st.CX.Post(func() { e.signal.Set(doc) })
		}
	}()
	return e.doc, e.signal, e.failed
}

// svgDoc returns a loaded SVG document, without starting a load.
func (st *AppState) svgDoc(src string) *core.SVG {
	st.svgMu.Lock()
	defer st.svgMu.Unlock()
	if e := st.svgEntries[src]; e != nil {
		return e.doc
	}
	return nil
}

// loadSVG reads a local file or fetches an http(s) source, bounded in size and
// time, and parses it.
func loadSVG(src string) (doc *core.SVG, err error) {
	// Documents come from the network, so a parser panic stays a failed load.
	defer func() {
		if r := recover(); r != nil {
			doc, err = nil, fmt.Errorf("svg: parser panicked: %v", r)
		}
	}()
	var data []byte
	if u, err := url.Parse(src); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		ctx, cancel := context.WithTimeout(context.Background(), svgAssetTimeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "AimiMD")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("svg: %s: %s", src, resp.Status)
		}
		data, err = io.ReadAll(io.LimitReader(resp.Body, svgAssetLimit+1))
		if err != nil {
			return nil, err
		}
	} else if u, err := url.Parse(src); err == nil && u.Scheme == "file" {
		data, err = readSVGFile(fileURLPath(u))
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		data, err = readSVGFile(src)
		if err != nil {
			return nil, err
		}
	}
	if len(data) > svgAssetLimit {
		return nil, errors.New("svg: document too large")
	}
	if !bytes.Contains(data, []byte("<svg")) && !bytes.Contains(data, []byte("<SVG")) {
		return nil, errors.New("svg: not an SVG document")
	}
	return core.ParseSVG(data)
}

func readSVGFile(path string) ([]byte, error) {
	if info, err := os.Stat(path); err == nil && info.Size() > svgAssetLimit {
		return nil, errors.New("svg: document too large")
	}
	return os.ReadFile(path)
}

// fileURLPath turns a file: URL's path into a local one, dropping the leading
// slash Windows file URLs keep before the drive letter.
func fileURLPath(u *url.URL) string {
	p := filepath.FromSlash(u.Path)
	if len(p) > 2 && p[0] == filepath.Separator && p[2] == ':' {
		return p[1:]
	}
	return p
}

// svgImage draws the document as vectors, text included, sized by the document
// and kept inside the reading column.
func (st *AppState) svgImage(doc *core.SVG, im textview.Image, src string) core.Node {
	w, h := doc.Size()
	s := core.Style{Width: core.Pt(w), Height: core.Pt(h), MaxWidth: core.Pct(100)}
	if w > 0 && h > 0 {
		s.AspectRatio = float32(w / h)
	}
	return core.SVGView{
		SVG:   doc,
		Label: im.Alt,
		Style: s,
		OnPress: func(core.PressEvent) {
			st.OpenImage(src, im.Alt)
		},
		TestID: "preview-svg",
	}
}

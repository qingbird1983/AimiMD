package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/export"
	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// InsertImages copies picked pictures into the document's assets folder and
// inserts their Markdown links at the editor's caret or selection.
func (st *AppState) InsertImages() {
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" || st.Page.GetUntracked() != PageDocument {
		return
	}
	tr := locales.For(st.CX)
	if st.DocReadOnly.GetUntracked() {
		st.ShowError(tr.InsertImagesUnavailable())
		return
	}
	if st.TranslateMode.GetUntracked() || st.effectiveViewMode() == session.ViewRead {
		st.Toaster.Show(nsui.ToastContent{
			Type:     nsui.ToastInfo,
			Title:    tr.InsertImagesReadOnly(),
			Duration: 3 * time.Second,
		})
		return
	}
	docPath := doc.Path
	st.CX.PickFiles(core.PickFilesOptions{
		Title:     tr.InsertImages(),
		Types:     []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg"},
		TypesName: "Images",
	}, func(files []core.File, err error) {
		if err != nil {
			st.ShowError(tr.ErrInsertImage(err.Error()))
			return
		}
		sources := make([]string, 0, len(files))
		for _, f := range files {
			if f.Path != "" {
				sources = append(sources, f.Path)
			}
		}
		if len(sources) == 0 {
			return
		}
		cur := st.Doc.GetUntracked()
		if cur == nil || !strings.EqualFold(filepath.Clean(cur.Path), filepath.Clean(docPath)) {
			return
		}
		go func() {
			rel, err := workspace.ImportImages(docPath, sources)
			st.CX.Post(func() {
				if err != nil {
					st.ShowError(tr.ErrInsertImage(err.Error()))
					return
				}
				cur := st.Doc.GetUntracked()
				if cur == nil || !strings.EqualFold(filepath.Clean(cur.Path), filepath.Clean(docPath)) {
					return
				}
				st.EditorRef.Insert(imageMarkdown(rel))
				st.EditorRef.Focus()
			})
		}()
	})
}

func imageMarkdown(paths []string) string {
	var b strings.Builder
	b.WriteString("\n\n")
	for i, rel := range paths {
		if i > 0 {
			b.WriteByte('\n')
		}
		name := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		name = strings.ReplaceAll(name, "]", `\]`)
		target := rel
		if strings.ContainsAny(target, " ()<>") {
			target = "<" + target + ">"
		}
		fmt.Fprintf(&b, "![%s](%s)", name, target)
	}
	b.WriteString("\n\n")
	return b.String()
}

// ExportHTML writes the active document as one HTML file whose pictures are
// embedded, then offers to reveal it in Explorer.
func (st *AppState) ExportHTML() {
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" {
		return
	}
	source := doc.Text
	docPath := doc.Path
	title := strings.TrimSuffix(filepath.Base(docPath), filepath.Ext(docPath))
	lang := "zh-CN"
	if st.Settings.GetUntracked().Language == "en" {
		lang = "en"
	}
	go func() {
		data, err := export.Render(source, docPath, title, export.Options{Lang: lang})
		st.CX.Post(func() {
			tr := locales.For(st.CX)
			if err != nil {
				st.ShowError(tr.ErrSaveFile(err.Error()))
				return
			}
			st.CX.SaveFile(core.SaveOptions{
				Name:  title + ".html",
				MIME:  "text/html",
				Start: filepath.Dir(docPath),
				Data:  data,
			}, func(saved bool, path string, err error) {
				if err != nil {
					st.ShowError(tr.ErrSaveFile(err.Error()))
					return
				}
				if !saved || path == "" {
					return
				}
				toast := nsui.ToastContent{
					Type:        nsui.ToastSuccess,
					Title:       tr.ExportedHTML(),
					Description: path,
					Duration:    5 * time.Second,
				}
				if desktop.IsAvailable(st.CX) {
					toast.Action = tr.RevealInExplorer()
					toast.OnAction = func() { desktop.RevealFile(st.CX, path, nil) }
				}
				st.Toaster.Show(toast)
			})
		})
	}()
}

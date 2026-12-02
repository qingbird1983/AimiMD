package ui

import (
	beditor "github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	nseditor "github.com/nsgo-dev/nsgo/ui/editor"

	"aimimd/internal/session"
	"aimimd/locales"
)

// EditorPane renders the Markdown source editor bound to AppState.
// Only editor configuration signals trigger a remount; text edits flow through
// controlled Value/OnChange without rebuilding the editor view.
func EditorPane(cx *core.Scope, st *AppState) core.Node {
	type editorConfig struct {
		lineNumbers bool
		softWrap    bool
		fontSize    int
		readOnly    bool
	}
	cfg := core.NewMemo(cx, func() editorConfig {
		s := st.Settings.Get()
		return editorConfig{
			lineNumbers: s.EditorLineNumbers,
			softWrap:    s.EditorSoftWrap,
			fontSize:    s.EditorFontSize,
			readOnly:    st.DocReadOnly.Get(),
		}
	})

	searchSpec := func() beditor.Search {
		if !st.FindOpen.Get() {
			return beditor.Search{}
		}
		if st.Settings.Get().ViewMode == session.ViewRead {
			return beditor.Search{}
		}
		return beditor.Search{
			Query:         st.FindQuery.Get(),
			CaseSensitive: st.FindCase.Get(),
			WholeWord:     st.FindWholeWord.Get(),
			Regex:         st.FindRegex.Get(),
			InSelection:   st.FindInSelection.Get(),
		}
	}

	return core.View{
		TestID: "editor-pane",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				c := cfg.Get()
				fontSize := core.Points(c.fontSize)
				lineHeight := core.Points(float64(c.fontSize) * 1.6)
				return nseditor.Editor{
					TestID:        "doc-editor",
					Label:         locales.For(cx).EditorLabel(),
					Language:      "markdown",
					SoftWrap:      c.softWrap,
					NoLineNumbers: !c.lineNumbers,
					ReadOnly:      c.readOnly,
					FontSize:      fontSize,
					LineHeight:    lineHeight,
					Value:         st.DocText.Get,
					OnChange:      st.OnEditorChange,
					Ref:           &st.EditorRef,
					Search:        searchSpec,
					OnSearchChange: func(res beditor.SearchResult) {
						st.EditorSearchHits.Set(res)
					},
					OnSelectionChange: st.OnEditorSelection,
					OnFocus: func() {
						st.editorFocused = true
					},
					OnBlur: func() {
						st.editorFocused = false
					},
					OnFindWithSelection: func(sel string) {
						if sel != "" {
							st.FindQuery.Set(sel)
						}
						st.OpenFind(false)
					},
					ScrollBeyondLastLine: 6,
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						MinHeight:  core.Pt(0),
					},
				}
			}),
		},
	}
}

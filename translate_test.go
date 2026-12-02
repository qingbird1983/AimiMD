package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"aimimd/internal/session"
	appui "aimimd/ui"
)

func TestTranslateReadingLayerAndCache(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		prompt := req.Messages[len(req.Messages)-1].Content
		content := "译文"
		switch {
		case strings.Contains(prompt, "# Async Rust"):
			content = "# 异步 Rust"
		case strings.Contains(prompt, "tokio::spawn"):
			content = "在运行时里使用 `tokio::spawn` 和 `WebSocket`。"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]any{"content": content},
			}},
		})
	}))
	defer srv.Close()

	st, app := startDesktopApp(t, nil)
	dir := t.TempDir()
	docPath := filepath.Join(dir, "translation.md")
	_, file, _, _ := runtime.Caller(0)
	src, err := os.ReadFile(filepath.Join(filepath.Dir(file), "docs/fixtures/translation-syntax.md"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := os.WriteFile(docPath, src, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	settled(app, func() { st.OpenDocument(docPath) })
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) {
			s.ViewMode = session.ViewEdit
			s.TranslateEngine = "llm"
			s.TranslateBaseURL = srv.URL
			s.TranslateModel = "test-model"
			s.TranslateAPIKey = "test-key"
		})
	})
	app.Find("id:editor-pane")

	settled(app, st.RequestTranslate)
	app.WaitFor("id:translate-pane", time.Second)
	waitTranslation(t, app, st)

	if app.Exists("id:editor-pane") {
		t.Error("the editor must not stay mounted in translation mode")
	}
	if !st.TranslateMode.GetUntracked() {
		t.Fatal("translation mode did not start")
	}
	heads := st.TranslatedHeadings.GetUntracked()
	if len(heads) == 0 || heads[0].Title != "异步 Rust" {
		t.Fatalf("outline was not translated: %+v", heads)
	}
	sent := atomic.LoadInt32(&calls)
	if sent == 0 {
		t.Fatal("no translation request was sent")
	}

	// Leaving restores the source editor.
	settled(app, st.ExitTranslate)
	app.Find("id:editor-pane")

	// Re-entering reads every block from cache: no new request.
	settled(app, st.RequestTranslate)
	app.WaitFor("id:translate-pane", time.Second)
	waitTranslation(t, app, st)
	if got := atomic.LoadInt32(&calls); got != sent {
		t.Errorf("cached read sent %d requests, want %d", got, sent)
	}
}

func waitTranslation(t *testing.T, app *nsgotest.App, st *appui.AppState) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		app.Settle()
		if !st.TranslateBusy.GetUntracked() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("translation did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

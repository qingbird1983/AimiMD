package main

import (
	"testing"

	"aimimd/internal/session"
)

// TestTranslateSettingsEngineSwitch checks the engine tabs and the rows they
// reveal: free shows the free-source picker, LLM shows endpoint/model/key.
func TestTranslateSettingsEngineSwitch(t *testing.T) {
	st, app := startDesktopApp(t, nil)

	settled(app, func() {
		st.SettingsTab.Set("translation")
		st.OpenSettings()
	})
	app.Find("id:set-translate-engine")
	app.Find("id:set-translate-free-provider")
	if app.Exists("id:set-translate-base-url") {
		t.Error("LLM endpoint row should be hidden while the free engine is active")
	}

	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.TranslateEngine = "llm" })
	})
	app.Find("id:set-translate-base-url")
	app.Find("id:set-translate-model")
	app.Find("id:set-translate-api-key")
	if app.Exists("id:set-translate-free-provider") {
		t.Error("free-source row should be hidden while the LLM engine is active")
	}
}

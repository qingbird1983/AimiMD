package session

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// SchemaVersion is incremented whenever persisted settings or session
	// structures require migration.
	SchemaVersion = 1

	SettingsKey = "aimimd.settings.v1"
	SessionKey  = "aimimd.session.v1"
	WindowKey   = "aimimd.window.v1"

	maxRecentWorkspaces = 10
	maxDocStates        = 100
	maxPinned           = 200
	maxOpened           = 2000
)

// ThemeMode controls light, dark, or system-following appearance.
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

// ViewMode controls the document area layout.
type ViewMode string

const (
	ViewRead  ViewMode = "read"
	ViewSplit ViewMode = "split"
	ViewEdit  ViewMode = "edit"
)

// Settings holds user-configurable application preferences.
type Settings struct {
	Version                  int       `json:"version"`
	Theme                    ThemeMode `json:"theme"`
	Language                 string    `json:"language"`
	ViewMode                 ViewMode  `json:"viewMode"`
	PageWidth                int       `json:"pageWidth"`                // 0 means full width; default 720
	FontSize                 int       `json:"fontSize"`                 // reading font size in pt; default 15
	LineHeight               float64   `json:"lineHeight"`               // line height multiplier; default 1.85 (~28pt at 15pt)
	ShowOutline              bool      `json:"showOutline"`              // left outline drawer in document view
	ShowSidebar              bool      `json:"showSidebar"`              // left workspace sidebar
	SidebarWidth             float64   `json:"sidebarWidth"`             // default 240
	SidebarMaterial          bool      `json:"sidebarMaterial"`          // frosted glass / acrylic window material
	SidebarGlassTransparency int       `json:"sidebarGlassTransparency"` // 0 (opaque) .. 100 (most transparent); default 35
	WorkspaceRoots           []string  `json:"workspaceRoots"`           // folders shown as top-level project trees
	EditorLineNumbers        bool      `json:"editorLineNumbers"`        // default false
	EditorSoftWrap           bool      `json:"editorSoftWrap"`           // default true
	EditorFontSize           int       `json:"editorFontSize"`           // default 14
	AutoSave                 bool      `json:"autoSave"`                 // default true
	AutoSaveDelayMs          int       `json:"autoSaveDelayMs"`          // default 1000
	TranslateBaseURL         string    `json:"translateBaseURL"`         // empty means the built-in default
	TranslateModel           string    `json:"translateModel"`           // empty means the built-in default
	TranslateAPIKey          string    `json:"translateAPIKey"`          // local plain text; env vars override
	TranslateEngine          string    `json:"translateEngine"`          // "free" (default) or "llm"
	TranslateFreeProvider    string    `json:"translateFreeProvider"`    // "google" (default), "microsoft", "yandex", "iciba"
	LibraryView              string    `json:"libraryView"`              // "grid" (default) or "list"
	LibrarySort              string    `json:"librarySort"`              // "manual" (default), "visited", "modified", "created", "title"
	LibraryFoldersFirst      bool      `json:"libraryFoldersFirst"`      // folders before files in the library
	Pinned                   []string  `json:"pinned"`                   // absolute paths kept above the rest
}

// WindowState remembers the last window frame and maximized state.
type WindowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximized bool `json:"maximized"`
}

// DecodeWindow parses a stored window state, falling back to zero.
func DecodeWindow(raw string) WindowState {
	var w WindowState
	if strings.TrimSpace(raw) == "" {
		return w
	}
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		return WindowState{}
	}
	return w
}

// EncodeWindow serializes a window state.
func EncodeWindow(w WindowState) (string, error) {
	b, err := json.Marshal(w)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DocPosition remembers where the user left off in a document.
type DocPosition struct {
	CursorLine  int   `json:"cursorLine"`
	CursorCol   int   `json:"cursorCol"`
	TopBlock    int   `json:"topBlock"`
	UpdatedUnix int64 `json:"updatedUnix"`
}

// Session holds workspace and reading state restored across launches.
type Session struct {
	Version          int                    `json:"version"`
	RecentWorkspaces []string               `json:"recentWorkspaces"`
	LastWorkspace    string                 `json:"lastWorkspace"`
	LastFolder       string                 `json:"lastFolder"`
	LastDocument     string                 `json:"lastDocument"`
	InDocument       bool                   `json:"inDocument"`
	DocStates        map[string]DocPosition `json:"docStates"`
	Opened           map[string]int64       `json:"opened"` // path -> unix seconds of the last in-app open
}

// DefaultSettings returns Quiet.md-aligned initial defaults.
func DefaultSettings() Settings {
	return Settings{
		Version:                  SchemaVersion,
		Theme:                    ThemeSystem,
		Language:                 "zh-Hans",
		ViewMode:                 ViewRead,
		PageWidth:                720,
		FontSize:                 15,
		LineHeight:               1.85,
		ShowOutline:              true,
		ShowSidebar:              true,
		SidebarWidth:             260,
		SidebarMaterial:          true,
		SidebarGlassTransparency: 35,
		WorkspaceRoots:           nil,
		EditorLineNumbers:        false,
		EditorSoftWrap:           true,
		EditorFontSize:           14,
		AutoSave:                 true,
		AutoSaveDelayMs:          1000,
		TranslateEngine:          "free",
		TranslateFreeProvider:    "google",
		LibraryView:              "grid",
		LibrarySort:              "manual",
		LibraryFoldersFirst:      true,
	}
}

// Normalize clamps out-of-range values and fills missing defaults.
func (s *Settings) Normalize() {
	def := DefaultSettings()
	s.Version = SchemaVersion
	switch s.Theme {
	case ThemeSystem, ThemeLight, ThemeDark:
	default:
		s.Theme = def.Theme
	}
	if s.Language != "zh-Hans" && s.Language != "en" {
		s.Language = def.Language
	}
	switch s.ViewMode {
	case ViewRead, ViewSplit, ViewEdit:
	default:
		s.ViewMode = def.ViewMode
	}
	if s.PageWidth != 0 && (s.PageWidth < 520 || s.PageWidth > 1200) {
		s.PageWidth = def.PageWidth
	}
	if s.FontSize < 12 || s.FontSize > 26 {
		s.FontSize = def.FontSize
	}
	if s.LineHeight < 1.2 || s.LineHeight > 2.6 {
		s.LineHeight = def.LineHeight
	}
	if s.SidebarWidth < 220 || s.SidebarWidth > 420 {
		s.SidebarWidth = def.SidebarWidth
	}
	if s.SidebarGlassTransparency < 0 {
		s.SidebarGlassTransparency = 0
	} else if s.SidebarGlassTransparency > 100 {
		s.SidebarGlassTransparency = 100
	}
	if s.EditorFontSize < 11 || s.EditorFontSize > 24 {
		s.EditorFontSize = def.EditorFontSize
	}
	if s.AutoSaveDelayMs < 300 || s.AutoSaveDelayMs > 10000 {
		s.AutoSaveDelayMs = def.AutoSaveDelayMs
	}
	s.TranslateBaseURL = strings.TrimSpace(s.TranslateBaseURL)
	s.TranslateModel = strings.TrimSpace(s.TranslateModel)
	s.TranslateAPIKey = strings.TrimSpace(s.TranslateAPIKey)
	switch s.TranslateEngine {
	case "free", "llm":
	default:
		s.TranslateEngine = "free"
	}
	switch s.TranslateFreeProvider {
	case "google", "microsoft", "yandex", "iciba":
	default:
		s.TranslateFreeProvider = "google"
	}
	switch s.LibraryView {
	case "grid", "list":
	default:
		s.LibraryView = def.LibraryView
	}
	switch s.LibrarySort {
	case "manual", "visited", "modified", "created", "title":
	default:
		s.LibrarySort = def.LibrarySort
	}
	if len(s.Pinned) > 0 {
		s.Pinned = dedupePaths(s.Pinned, maxPinned)
	} else {
		s.Pinned = nil
	}
}

// DecodeSettings parses stored JSON, falling back cleanly to defaults.
func DecodeSettings(raw string) Settings {
	s := DefaultSettings()
	if strings.TrimSpace(raw) == "" {
		return s
	}
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return DefaultSettings()
	}
	s.Normalize()
	return s
}

// EncodeSettings serializes s to JSON.
func EncodeSettings(s Settings) (string, error) {
	s.Normalize()
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DefaultSession returns an empty session with initialized maps.
func DefaultSession() Session {
	return Session{
		Version:   SchemaVersion,
		DocStates: make(map[string]DocPosition),
		Opened:    make(map[string]int64),
	}
}

// DecodeSession parses stored JSON, falling back cleanly to an empty session.
func DecodeSession(raw string) Session {
	s := DefaultSession()
	if strings.TrimSpace(raw) == "" {
		return s
	}
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return DefaultSession()
	}
	s.Normalize()
	return s
}

// EncodeSession serializes s to JSON.
func EncodeSession(s Session) (string, error) {
	s.Normalize()
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Normalize ensures invariants on lists and maps.
func (s *Session) Normalize() {
	s.Version = SchemaVersion
	if s.DocStates == nil {
		s.DocStates = make(map[string]DocPosition)
	}
	if s.Opened == nil {
		s.Opened = make(map[string]int64)
	}
	s.RecentWorkspaces = dedupePaths(s.RecentWorkspaces, maxRecentWorkspaces)
	if len(s.DocStates) > maxDocStates {
		trimDocStates(s.DocStates, maxDocStates)
	}
	if len(s.Opened) > maxOpened {
		trimOpened(s.Opened, maxOpened)
	}
}

// PushRecentWorkspace moves path to the front of RecentWorkspaces.
func (s *Session) PushRecentWorkspace(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	clean := filepath.Clean(path)
	next := make([]string, 0, len(s.RecentWorkspaces)+1)
	next = append(next, clean)
	next = append(next, s.RecentWorkspaces...)
	s.RecentWorkspaces = dedupePaths(next, maxRecentWorkspaces)
	s.LastWorkspace = clean
}

// SetDocPosition stores cursor and scroll state for path.
func (s *Session) SetDocPosition(path string, pos DocPosition) {
	if strings.TrimSpace(path) == "" {
		return
	}
	if s.DocStates == nil {
		s.DocStates = make(map[string]DocPosition)
	}
	s.DocStates[filepath.Clean(path)] = pos
	if len(s.DocStates) > maxDocStates {
		trimDocStates(s.DocStates, maxDocStates)
	}
}

// GetDocPosition looks up stored cursor and scroll state for path.
func (s *Session) GetDocPosition(path string) (DocPosition, bool) {
	if s.DocStates == nil || strings.TrimSpace(path) == "" {
		return DocPosition{}, false
	}
	pos, ok := s.DocStates[filepath.Clean(path)]
	return pos, ok
}

// RecordDocumentOpened remembers that path was last opened in the app at unix.
func (s *Session) RecordDocumentOpened(path string, unix int64) {
	if strings.TrimSpace(path) == "" {
		return
	}
	if s.Opened == nil {
		s.Opened = make(map[string]int64)
	}
	s.Opened[filepath.Clean(path)] = unix
	if len(s.Opened) > maxOpened {
		trimOpened(s.Opened, maxOpened)
	}
}

// DocumentOpened reports when path was last opened in the app.
func (s *Session) DocumentOpened(path string) (int64, bool) {
	if s.Opened == nil || strings.TrimSpace(path) == "" {
		return 0, false
	}
	at, ok := s.Opened[filepath.Clean(path)]
	return at, ok
}

// ClearOpened forgets every recorded document opening time.
func (s *Session) ClearOpened() {
	s.Opened = make(map[string]int64)
}

// trimOpened keeps the limit most recently opened entries.
func trimOpened(m map[string]int64, limit int) {
	type entry struct {
		path string
		at   int64
	}
	all := make([]entry, 0, len(m))
	for path, at := range m {
		all = append(all, entry{path, at})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at > all[j].at })
	for _, old := range all[limit:] {
		delete(m, old.path)
	}
}

func dedupePaths(in []string, limit int) []string {
	out := make([]string, 0, min(len(in), limit))
	seen := make(map[string]struct{}, len(in))
	for _, p := range in {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		clean := filepath.Clean(trimmed)
		key := strings.ToLower(clean)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, clean)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func trimDocStates(m map[string]DocPosition, limit int) {
	for len(m) > limit {
		var oldestKey string
		var oldestTime int64
		first := true
		for k, v := range m {
			if first || v.UpdatedUnix < oldestTime {
				oldestKey = k
				oldestTime = v.UpdatedUnix
				first = false
			}
		}
		delete(m, oldestKey)
	}
}

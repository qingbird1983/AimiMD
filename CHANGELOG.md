# Changelog

All notable changes to AimiMD will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.4.4] - 2026-12-07

### Changed
- **Reading progress ring**: the 2pt bar that sat under the top bar in Read and Split views is now a small ring with a percentage at the top bar's right end, next to the window buttons, so the frameless top bar reads as one strip again. Edit mode still hides it.
- **NSGo 0.5.0**: the framework upgrades from the 0.4.1 nightly to NSGo 0.5.0 — mouse-wheel notches glide smoothly on Windows, and a dialog closes on the first Escape even when a field inside holds the focus. Formulas and Mermaid diagrams now render through NSGo's own formula and diagram modules with the same look.

### Fixed
- Mermaid blocks whose info string carries parameters (such as <code>```mermaid title=x</code>) render as diagrams instead of falling back to code highlighting.

## [0.4.3] - 2026-12-03

### Added
- **Quick open**: `Ctrl+P` opens a palette with the ten most recently opened documents first, then the commands and every Markdown file in the opened projects; typing filters by name and path.
- **Command palette**: `Ctrl+K` lists the actions that can run now, with their shortcuts, in file/view/tool/app groups.
- **Library search**: `Ctrl+Shift+F` searches the current project's Markdown content and jumps to the matching line from the result; UTF-16 files are decoded, large files are skipped, and a search can be cancelled by typing again.
- **Recent documents**: the File menu lists the last ten opened documents, and Settings clears that history.
- **Reading progress**: a quiet 2pt line at the top of Read and Split views shows how far the document has been read.
- **Insert images**: pick pictures from disk, copy them into the document's `assets/` folder with a unique name, and insert `![name](assets/name)` at the editor's caret or selection. Read mode asks for Split or Edit first; files over 10 MiB are refused.
- **Export HTML**: write the active document as one self-contained `.html` file — styles inline, YAML front matter as the reading page's table, local pictures embedded as data URIs (up to 10 MiB total), missing or oversized pictures left as relative links. The success toast offers to show the file in Explorer.
- `Ctrl+P`, `Ctrl+K` and `Ctrl+Shift+F` in the shortcuts dialog.

### Changed
- "Save As" adopts the file the platform already wrote instead of encoding and writing the target a second time.

### Fixed
- The expanded-folder map is bounded, so a long session no longer keeps every folder it has ever opened.

## [0.4.2] - 2026-12-03

### Fixed
- **SVG badges keep their labels**: badges and other SVG pictures draw through the platform SVG view, so text that the image rasterizer drops (`release`, `v0.4.1`, `License`, `Go`) is readable; the document gains the labels and the badge row reads on one line.
- **Screenshot tables fit the page**: pictures inside a table are scaled to their column instead of widening the table past the reading column.
- **Table and rule styling**: tables draw their frame, header background, row separators and cell padding, and thematic breaks render a visible line again.
- **Title bar drag**: the toast layer no longer sits across the top of the window, so the whole 48pt title bar drags and double-clicks to maximize; toasts now appear at the bottom.
- **Front matter**: YAML headers render as a two-column table in document order, with field names in a quiet left column and nested keys such as `metadata` kept under their section instead of scattered into the card.

## [0.4.1] - 2026-12-03

### Added
- **Library grid**: document cards draw a real miniature of their first 24 blocks, with headings, lists, code, tables and pictures laid out at card scale. Folder cards are drawn from Quiet.md's own paths: a plate whose top-left tab rises into a slant, the first document's real miniature on a sheet inside, and a glass front whose top steps down from a raised left part, see-through at the top so the sheet shows and near-opaque where the title, item count, new-document and more buttons sit.
- **Spring hover**: hovering a card lifts it and frees its sheets with damped springs; reduced motion snaps straight to the target.
- **Layout menu**: switch the library between grid and list, sort by manual order, last visit, modified, created or title, and keep folders first. Every choice persists.
- **List view**: title, modified, created and last visited columns, with the current entry highlighted.
- **Entry actions**: new child document, open in the system app, duplicate, move to another folder, reveal, pin, rename and trash.
- **Recent visits**: opening a document records the time in the session, feeding the last-visited column and sort.
- **Responsive cards**: every card keeps Quiet.md's 5:6 portrait proportion at any column count, with the type scale following the column tier.

## [0.4.0] - 2026-12-03

### Added
- **Picture lightbox**: click any picture in the reading page to open it over the document. The wheel zooms around the pointer between 25% and 400%, a touchpad pans, dragging moves a zoomed picture within its edges, and a double click switches between fitting the window and the picture's own size. Escape or a click outside closes it; a quiet caption shows the alt text and the zoom.
- **Picture placeholder**: a picture that is missing or fails to load shows a bordered card with its name and document-relative path instead of blank space.
- **Code block copy**: every fenced code block in Read, Split and translated views has a copy button that reports itself done for a moment; the editor keeps its own copying.
- **Link history**: heading anchors, footnotes, footnote returns and `.md` links now remember where you were. `Alt+Left` returns to that reading place before it goes up a folder; opening a document from the sidebar, library or dialog starts a fresh trail.
- **Inline math**: `$...$` formulas now typeset inside paragraphs, alongside the display blocks that already rendered. If NSGo ever regresses its canvas commits, the plan's fallback is the readable TeX style.
- **Translation cache cap**: the cache keeps 5000 entries and drops the oldest 500 by last use, so long-term use no longer grows without bound. Clearing it from Settings still works.

### Changed
- README download names follow the current release.

### Known limitations
- Lightbox panning is bounded to the picture's edges, so a zoomed picture cannot be parked away from the centre with empty space around it.
- The lightbox shows one picture at a time: no gallery, rotation or saving.

## [0.3.0] - 2026-12-03

### Added
- **In-app updates**: About now has Check for Updates. Direct Windows builds use WinSparkle and the EdDSA-signed appcast published beside each release, so a newer installer can be downloaded and run from the app.
- **Document translation**: translate a whole foreign-language document into Simplified Chinese with a key-free endpoint by default — Google, Microsoft, Yandex or Kingsoft (爱词霸), switchable in Settings — or switch to any OpenAI-compatible LLM (DeepSeek preconfigured) for higher quality, one top-level block at a time. Finished blocks appear immediately; code, math, diagrams, images and front matter stay untouched.
- The free engines read the Windows system proxy, protect GitHub alert markers from translation, and fall back to the configured LLM for the rest of a run when they fail. Google is the default because it preserves Markdown best; Microsoft and Yandex rewrite some punctuation.
- Translation starts on the first click, with no confirmation dialog. Settings shows the free-source picker on the free engine and the endpoint/model/key rows only on the LLM engine.
- Translation is a read-only reading layer: it never writes to the file, and returning to the source restores the previous view mode and scroll position. The outline follows translated headings.
- Block-level cache keyed by engine, source text, model, language and prompt version, so only changed blocks are sent again and free/LLM results never mix. Clear it from Settings.
- Translation settings: engine (free/LLM), endpoint, model, API key, test connection and cache clearing. `AIIMD_TRANSLATE_BASE_URL`, `AIIMD_TRANSLATE_MODEL` and `AIIMD_TRANSLATE_API_KEY` override the LLM fields.
- `Ctrl+T` and a toolbar button toggle translation; the first click starts immediately.
- Translation progress (`done/total`) and the failed-block retry sit left of the translate button; the translated page carries only the document.
- Toasts now appear at the top center, and every icon button uses the same tooltip bubble.
- DeepSeek defaults follow the current official API: base URL `https://api.deepseek.com` (no `/v1`), model `deepseek-flash`; thinking mode is disabled explicitly so translation output is not spent on reasoning.
- `docs/fixtures/translation-syntax.md` as the translation fixture, covered by `TestTranslateReadingLayerAndCache`.

### Known limitations
- The API key is stored in plain text in local settings; environment variables avoid keeping it on disk.
- Blocks are translated without surrounding paragraphs; only the document and section titles provide context.
- The cache has no automatic eviction yet; clear it from Settings.

## [0.2.0] - 2026-12-02

### Added
- **Reading completeness**: display math (`$$...$$`) rendered with NSGo's formula engine; Mermaid diagrams; GitHub-style alerts (`> [!NOTE]` and kin); referenced footnotes with superscript links and an end-notes section; YAML front matter shown as an info card; `==highlight==`; document-relative images; in-app opening of `.md` links and `#anchor` scrolling, with external links handed to the system browser.
- `docs/fixtures/reading-syntax.md` as the fixed reading fixture, covered by `TestReadingSyntaxFixture`.
- Equations, Mermaid diagrams and images are centered in the reading column instead of left-aligned.
- Sidebar context menu: duplicate a file or folder, move it into another folder, and copy its path, alongside new file/folder, reveal, rename and delete.
- Multi-project sidebar: every opened folder is a top-level tree. Drag folders or Markdown files from Explorer onto the sidebar to add a tree or open a document.
- Sidebar header open-folder, open-file and refresh buttons; project-root context menu to open, reveal, create files/folders, refresh, copy the path or remove the tree.
- Sidebar rows follow Quiet.md's rhythm: 30pt rows, 9pt corners, 14pt indent and 18pt glyphs; project roots read as headings with an always-visible chevron.
- Row actions stay hidden until hover: folders show `+` and `…`, documents show `…`; `…` and the right-click menu share one item list.
- The tree and library list only folders that hold a Markdown file somewhere below them, so empty folders and folders with only unsupported files no longer appear.
- Each project's scan is cached in storage and shown on the next launch, then refreshed in the background; removing a project drops its cache.
- The window restores its last size, position and maximized state, saved while it is moved or resized.
- Sidebar scrolling is per project: each expanded project has its own scroll area below its root heading, so scrolling one tree leaves the others in place.
- Project roots start collapsed when a workspace is opened; navigating into one expands it.
- The sidebar resize band is 9pt wide and shows a 2×20 grip that follows the pointer while hovered or dragged.
- One quiet scrollbar style for the whole app: 6pt thumb, 1pt from the edge, 16% text color (26% hover, 34% active).

### Changed
- NSGo `v0.4.0` → `v0.4.1-nightly.20261201`: fixes the Windows painter crash on empty damage areas; `FlexShrink` migrated to `core.Shrink(...)`.
- Folder rows show their glyph at rest; hovering the row swaps the same slot to the collapse/expand chevron. Sidebar default width is now 260 (minimum 220).

### Fixed
- Sidebar folding across multiple projects: rows are keyed by their path, so collapsing a folder no longer leaves stale rows or pushes deeper levels into the wrong parent. Opening a second folder keeps the first tree's open levels, and a project root now folds on the first click.
- Sidebar spacing: project roots sit 2pt apart, and a root's chevron follows its name instead of being pushed right by the row-action padding; row glyphs also sit closer to their names. The first level under a project no longer indents, while deeper levels keep the 14pt step.

### Known limitations
- Inline math still shows its TeX source: `nsui.TextView`'s formula canvas trips NSGo's incremental commit check while scrolling. Display math and Mermaid render outside the text view and work.
- Images that fail to load show blank space (no placeholder yet).

## [0.1.0] - 2026-12-02

### Added
- **Native Desktop Shell**: Frameless two-pane desktop UI built with Go and NSGo v0.4.0 (no Electron, no WebView), featuring Windows 11 rounded corners, native snap-layout title bar drag, custom matched window control icons, and translucent Acrylic sidebar material with real-time transparency adjustment (`0%`–`100%`).
- **Folder-as-Library Navigation**: Resizable file tree sidebar, breadcrumb navigation, and a virtualized card grid showing folder sleeves and miniature Markdown document previews; supports creating, renaming, revealing in Explorer, and moving files/folders to the Recycle Bin.
- **Three Distraction-Free View Modes**: Seamless switching (`Ctrl+\`) between **Read**, **Split** (synchronized editor & preview), and **Edit** modes without tab clutter.
- **Markdown Reading & Editing**:
  - Virtualized block-level Markdown preview powered by Goldmark and Chroma syntax highlighting.
  - Left document heading outline with active section tracking and jump navigation.
  - Configurable reading font size, reading column width (`640` / `720` / `880` / Full), and line height (`1.6` / `1.85` / `2.1`).
  - Source editor with line numbers, soft wrap, configurable font size, and edit-mode status bar (save status, cursor position, word count, encoding, and line ending).
- **Inline Find & Replace**: Non-overlapping inline search bar supporting case-sensitive, whole-word, regex, and selection-only options across Read, Split, and Edit views.
- **Safe Local File Handling**:
  - Preserves original text encoding (`UTF-8`, `UTF-8 BOM`, `UTF-16 LE`, `UTF-16 BE`) and line endings (`LF` / `CRLF`).
  - Opens unrecognized encodings in read-only mode to prevent accidental corruption.
  - Debounced auto-save (~1s after typing stops) plus external disk-change detection and conflict resolution dialog (Overwrite, Discard & Reload, or Save Copy).
- **Themes & Localization**:
  - Pure-white light theme, neutral dark theme, and automatic system theme following.
  - Built-in **简体中文** and **English** UI languages with live switching.
- **Settings & Session Persistence**: Centered categorized settings screen with instant search and persistent workspace/recent-library/window-preference restore across launches.

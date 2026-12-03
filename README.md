<div align="center">

<img src="assets/Icon.png" alt="AimiMD" width="84" height="84" />

# AimiMD

**A quiet, native local-first Markdown reader and editor.**

English | [简体中文](README.zh-CN.md)

[![Release](https://img.shields.io/github/v/release/qingbird1983/AimiMD?style=flat-square)](https://github.com/qingbird1983/AimiMD/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-0078D6?style=flat-square)](https://github.com/qingbird1983/AimiMD/releases)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/aimimd)

</div>

---

AimiMD is a fast, distraction-free desktop Markdown reader and editor built with **Go** and **[NSGo](https://github.com/nsgo-dev/nsgo) v0.4.0** — rendered natively with no Electron and no WebView. Plain Markdown files stay on your disk, with no accounts and no cloud lock-in.

## Screenshots

| Light Reading Mode | Dark Reading Mode |
| :---: | :---: |
| ![Light Reading Mode](docs/screenshots/read-light.png) | ![Dark Reading Mode](docs/screenshots/read-dark.png) |

| Split Editor & Live Preview | Folder Library Card Grid |
| :---: | :---: |
| ![Split Mode](docs/screenshots/split-light.png) | ![Library Card Grid](docs/screenshots/library-light.png) |

<p align="center">
  <img src="docs/screenshots/settings-appearance.png" alt="Settings and Acrylic Transparency" width="760" />
</p>

## Features

- **Native Desktop Craftsmanship**: Frameless two-pane desktop window with Windows 11 rounded corners, full-width draggable title bar, custom icon-matched window controls, pure-white light reading canvas, neutral dark theme, and translucent Windows 11 Acrylic sidebar with a real-time transparency slider (`0%`–`100%`).
- **Folder-as-Library**: Open any local folder as a workspace. Browse via a resizable file tree, breadcrumb bar, or virtualized card grid with document previews and folder sleeves. Create, rename, reveal in Explorer, or move items to the Recycle Bin directly.
- **Quick Open & Library Search**: `Ctrl+P` jumps to a document by name across all opened projects, with the ten most recent documents first; `Ctrl+K` runs commands; `Ctrl+Shift+F` searches the current project's content and opens the matching line.
- **Images & Sharing**: inserting a picture copies it into the document's `assets/` folder and writes a relative link; exporting HTML produces one self-contained file with local pictures embedded, ready to print to PDF from a browser.
- **Read / Split / Edit Modes**: Switch cleanly between calm full-width reading, side-by-side editing with live preview, and source-only editing (`Ctrl+\`) without tab clutter.
- **Readable Typography & Outline**: Virtualized Goldmark + Chroma syntax-highlighted preview, left heading outline with active section indicator, and customizable font size, column width (`640` / `720` / `880` / Full), and line height (`1.6` / `1.85` / `2.1`).
- **Inline Find & Replace**: Non-overlapping search strip across Read, Split, and Edit modes supporting case sensitivity, whole-word, regular expressions, and selection-only search.
- **Lossless Local File Safety**:
  - Preserves original file encodings (`UTF-8`, `UTF-8 BOM`, `UTF-16 LE`, `UTF-16 BE`) and line endings (`LF` / `CRLF`).
  - Opens unrecognized encodings in read-only mode to avoid accidental corruption.
  - Debounced auto-save (~1s idle) with external file-change detection and conflict protection (Overwrite, Discard & Reload, or Save Copy).
- **Document Translation**: Translate a whole foreign-language document into Simplified Chinese with a key-free endpoint by default — Google, Microsoft, Yandex or Kingsoft, switchable in Settings — or switch to any OpenAI-compatible LLM (DeepSeek preconfigured) when you need higher quality. Blocks finish one at a time; code and math stay untouched, and results are cached by source text and engine so reopening a document sends nothing. If the free engine fails and an LLM key is configured, the run falls back to the LLM automatically. The translated view is read-only and never writes to the file, and the outline follows the translated headings.
- **Reading Comforts**: Click any picture for a lightbox with wheel zoom, drag to pan and a double click that fits it; copy a code block in one click; inline math renders inside paragraphs; and after following a link, `Alt+Left` returns to the reading place you left, or up a folder when there is none.
- **Bilingual Interface**: Live switching between **English** and **简体中文**.

## Download & Install (Windows x64)

### Option 1: GitHub Releases

Download from the [Releases](https://github.com/qingbird1983/AimiMD/releases) page:

- **Installer**: `aimimd-0.4.3-windows-x64-setup.exe` (recommended)
- **Portable Archive**: `aimimd-0.4.3-windows-x64-portable.zip` (unzip and run `AimiMD.exe`)

### Option 2: PowerShell One-Liner

```powershell
irm https://github.com/qingbird1983/AimiMD/releases/latest/download/install.ps1 | iex
```

> **Note**: Windows 11 is recommended for translucent Acrylic sidebar backdrop and rounded window corners. The app also runs cleanly on Windows 10 with a solid neutral sidebar fallback.

## Keyboard Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `Ctrl+O` | Open Markdown file |
| `Ctrl+Shift+O` | Open folder (library) |
| `Ctrl+N` | New Markdown document |
| `Ctrl+P` | Quick open a document |
| `Ctrl+K` | Command palette |
| `Ctrl+Shift+F` | Search the library's content |
| `Ctrl+S` | Save |
| `Ctrl+Shift+S` | Save as… |
| `Ctrl+\` | Cycle view mode (Read / Split / Edit) |
| `Ctrl+T` | Translate the document / back to source |
| `Alt+Left` | Back to the last reading place after a link, or to the parent folder |
| `Ctrl+F` | Find |
| `Ctrl+H` | Find and replace |
| `F3` / `Shift+F3` | Next / previous search match |
| `Ctrl+,` | Toggle Settings |
| `Esc` | Close Find bar or exit Settings |

## Development

### Prerequisites

- Go `1.27+` (manages the NSGo CLI automatically via Go `tool` directive in `go.mod`)

### Common Commands

```bash
# Run in native desktop development mode
go tool nsgo dev

# Regenerate localized string catalog after editing locales/*.yaml
go tool nsgo i18n

# Run catalog validation and Go vet
go tool nsgo check

# Run unit & headless UI tests
go tool nsgo test ./...

# Run native Windows rendering & visual snapshot tests
go tool nsgo test -target windows ./...

# Build Windows x64 executable and installer into dist/
go tool nsgo build -target windows_x64

# A published release also needs the update signing key, or no appcast is written:
# NSGO_UPDATES_KEY=... go tool nsgo build -target windows_x64 -release-notes docs/release-notes-<version>.md
# Upload the setup, portable zip and appcast-<target>.xml to the GitHub release.
```

## Project Layout

```text
AimiMD/
├── app.go                 # Application entry point, shortcuts, menu & lifecycle
├── window_windows.go      # Windows DWM rounded corners & caption drag integration
├── theme.json             # Light (pure white) and Dark neutral color palettes
├── nsgo.yaml              # NSGo app metadata, file associations & release config
├── assets/                # Application icon
├── docs/                  # Design notes and UI screenshots
├── locales/               # English & Simplified Chinese localization catalogs
├── internal/
│   ├── document/          # Encoding/EOL-preserving file I/O & conflict detection
│   ├── markdown/          # Block splitting, heading outline & word counting
│   ├── session/           # Persistent user settings & recent workspace state
│   ├── translate/         # OpenAI-compatible client, block filtering & translation cache
│   └── workspace/         # Folder tree scanning, breadcrumbs & CRUD operations
└── ui/                    # Native shell, sidebar, library grid, preview, editor & settings
```

See [docs/design/phase-1-markdown-editor.md](docs/design/phase-1-markdown-editor.md) for the initial architecture and design notes.

## License

Released under the [MIT License](LICENSE).

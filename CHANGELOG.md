# Changelog

All notable changes to AimiMD will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

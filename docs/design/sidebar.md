# Sidebar design

Status: implemented in 0.2.0. Layout and interaction follow Quiet.md
`src/sidebar.rs`; the implementation stays with AimiMD's Go + NSGo codebase.

## Structure

```
┌ sidebar ───────────────────────────┐
│ [hide]              [folder][file][refresh] │
│                                     │
│ 001                            ⌄    │  project heading
│   ▸ guides                    + …   │  folder
│   ▸ notes                           │
│   ▤ README                    …     │  document
│   ▤ 待办清单                        │
│                                     │
│ ⚙ 设置                              │
└─────────────────────────────────────┘
```

- **Header**: hide-sidebar on the left; open folder, open file and refresh on
  the right. The empty middle is a window drag area.
- **Tree**: every opened or dropped folder is a top-level project. There is no
  `App › library` switcher; the project root is its own heading. Only folders
  with a Markdown file somewhere below them are listed, at every depth. Each
  project's rows scroll in their own area under the heading, so scrolling one
  project leaves the others in place.
- **Footer**: one settings row, with the same geometry as a tree row.

## Rows

| Kind | At rest | Hover | Row actions |
| --- | --- | --- | --- |
| Project root | Name in semibold, no folder glyph, chevron always visible | Same | `…` (project menu) |
| Folder | Folder / folder-open glyph | Glyph becomes the disclosure chevron | `+` (new document), `…` |
| Document | File glyph | Unchanged | `…` |

- Clicking a root or folder name opens that folder; clicking its glyph/chevron
  only folds it.
- `…` and right-click open the same menu. Folder `+` opens the new-document
  prompt directly.
- Row actions float at the right end and fade in with row hover. The name
  reserves room for them so it is never covered.
- Selection is a full-row pill, shared by the current folder and the current
  document.

## Geometry

| Measure | Value |
| --- | --- |
| Sidebar outer inset | 14 |
| Row height / corner / gap | 30 / 9 / 1 |
| Indent per level | 14 |
| Glyph / chevron | 18 / 12 |
| Project heading height | 34 (6 above, 28 label) |
| Group gap | 16 |
| Sidebar width | 260 default, 220–420 |
| Header action button | 26 × 26, gap 2 |
| Footer row | same as a tree row |
| Scrollbar | 8pt rail, 6pt thumb, 1pt from the edge |
| Resize band / grip | 9pt hit area, 2×20 grip at the pointer |

## Empty state

With no project open the tree shows a short hint: *No projects yet — open a
folder, or drop one here.* The header's open-folder button is the entry point;
dropping a folder adds it as a project.

## Behaviors

- Dropping a folder from Explorer adds a project tree; dropping a Markdown file
  opens the document.
- Project menu: open, reveal, new document/folder, refresh, copy path, remove
  from sidebar.
- File menu: new document/folder, duplicate, move to, copy path, reveal,
  rename, move to Trash.
- A project root starts collapsed; opening the workspace or navigating into it
  expands it. Collapsing it is remembered for the session.

## Deferred

- Dragging rows inside the tree to move them (Quiet.md supports it).
- Multi-select and batch actions.
- Pinned section.

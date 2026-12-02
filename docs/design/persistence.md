# Persistence

All application state lives in NSGo's key-value storage, so a launch restores
it without a separate config file.

| Data | Key | Written | Restored |
| --- | --- | --- | --- |
| Settings | `aimimd.settings.v1` | on change | immediately |
| Session (last workspace, folder, document, cursor) | `aimimd.session.v1` | on navigation and edits | immediately |
| Window frame + maximized | `aimimd.window.v1` | 300 ms after a move/resize, and when the window leaves the foreground | before the first frame |
| Project scan | `aimimd.tree.v1.<sha1(root)>` | after every scan | first, before the background refresh |

## Project scan cache

- The cache stores the pruned tree that the sidebar and library use: folders
  without Markdown are not in it.
- A launch shows the cached trees immediately, then rescans the active project
  after 150 ms. Its result replaces the tree and the cache.
- A missing or unreadable cache falls back to a blocking scan.
- Removing a project in the sidebar removes its cache entry.
- Other projects' cached trees are refreshed when they are opened, when the
  window regains focus, or from the project's refresh action.

`internal/workspace/cache.go` owns the encoding, the key, and rebuilding the
path index after decode. `ui/state.go` owns when a cache is read or written.

## Window

`session.WindowState` stores the last normal frame (the frame is not updated
while maximized) and the maximized flag. It is written on a 300 ms debounce and
when the window leaves the foreground, so dragging does not write on every
pixel. `desktop.SetWindowFrame` and `desktop.SetMaximized` apply it before the
window first shows.

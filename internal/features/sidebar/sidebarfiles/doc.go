// Package sidebarfiles is the native Go implementation of the official
// workspace-file sidebar, @deepseek-ai/dsh-client-ui-sidebar-files
// (.research/upstream/dsh-full/packages/client/ui-sidebar-files).
//
// The official package is a React plugin. This package keeps its four layers
// apart, exactly as the sources do:
//
//   - Tree input derivation. LevelsOf and OrderOf group the caller's flat
//     entries under their parent keys, add the directories the paths imply,
//     and order one drawn level (FileTree.tsx:140-193). WorkspaceEntries,
//     WorkspaceDirectories, SearchDirectories and FailureLine turn one pane's
//     listed levels into that input (workspace-tree.ts).
//   - Visible rows. VisibleRows walks the levels and the expansion set and
//     returns the rows a drawing shows, notes included, as plain data
//     (FileTree.tsx:220-299).
//   - Search. Search rules and their stored form come from search-rules.ts;
//     BuildSearchTree draws the Host's matches as a tree and MatchRanges
//     locates the query in a name (search-tree.ts).
//   - Pane state. store.go holds one record per right-Sidebar pane: expansion,
//     level states, the navigator's width and the pane's search. Its read
//     helpers are ChildPath, LocateFile, RelativeFileOf and NavigatorGeometry
//     (store.ts).
//
// Drawing lives in render.go and takes Deps: the directory listing, its
// change notifications, opening a file, the icon set, the current theme, and
// a redraw request. It imports no package of the application shell, so the
// native window and the tests draw the same rows. Controller keeps one
// session's pane listing through Deps.List and Deps.Watch (face.ts).
//
// Row metrics follow FileTree.module.css: a 30px row built from the 5px 10px
// action inset around 20px of text, a 6px gap between glyph and name, a 22px
// indent per level (16px + 6px), a 16px glyph, an 8px corner radius, and the
// 3px 10px, 12px note line.
//
// WIRING.md states what the application shell calls and what it must provide.
package sidebarfiles

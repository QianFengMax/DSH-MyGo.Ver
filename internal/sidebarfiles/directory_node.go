package sidebarfiles

import "sort"

// DirectoryNode is one open directory and its active child nodes
// (directory-node.ts:1-15).
//
// The official class also owns the reads, the watches, and their lifetimes.
// The native client keeps that I/O in the shell, which drives the same shape
// through Deps.List and Deps.Watch; this type owns the part a tree needs to be
// correct: which children are open, which expansion preferences a pending
// listing restores, whether a change rereads the directory automatically, and
// which children a new listing closes.
type DirectoryNode struct {
	// Path is the absolute path of the directory.
	Path string
	// Children are the open direct-child directories, keyed by absolute path.
	Children map[string]*DirectoryNode
	// Automatic says a change rereads this directory without ending its
	// subscription (directory-node.ts:14,92-96).
	Automatic bool
	// Restore holds the expansion preferences a pending listing restores
	// (directory-node.ts:22,54-57).
	Restore []string
	// Dirty says the directory has been invalidated since its last read
	// (directory-node.ts:12,98-103).
	Dirty bool
	// Initialized says the directory's first listing settled
	// (directory-node.ts:13,121-122).
	Initialized bool
}

// NewDirectoryNode returns an open directory node with no children.
func NewDirectoryNode(path string) *DirectoryNode {
	return &DirectoryNode{Path: path, Automatic: true, Children: map[string]*DirectoryNode{}}
}

// Find returns an active node in this subtree, or nil when that directory is
// closed (directory-node.ts:36-48).
// OpenPaths lists every open child directory's absolute path, parents before
// children, so a refresh rereads them in the order the face's refreshTree
// walks (directory-node.ts:105-108).
func (n *DirectoryNode) OpenPaths() []string {
	paths := []string{}
	var walk func(node *DirectoryNode)
	walk = func(node *DirectoryNode) {
		for path, child := range node.Children {
			paths = append(paths, path)
			walk(child)
		}
	}
	walk(n)
	sort.Strings(paths)
	return paths
}
func (n *DirectoryNode) Find(path string) *DirectoryNode {
	if n.Path == path {
		return n
	}
	for _, child := range n.Children {
		if found := child.Find(path); found != nil {
			return found
		}
	}
	return nil
}

// SetExpanded updates the expansion preferences used by pending directory
// listings, in this node and its open descendants
// (directory-node.ts:50-57).
func (n *DirectoryNode) SetExpanded(expanded []string) {
	n.Restore = append([]string(nil), expanded...)
	for _, child := range n.Children {
		child.SetExpanded(expanded)
	}
}

// Expand opens a direct child using this node's automatic-refresh setting, or
// returns the child already open (directory-node.ts:59-74). It returns nil
// once the node is closed.
func (n *DirectoryNode) Expand(path string, restore []string) *DirectoryNode {
	child, known := n.Children[path]
	if !known {
		child = NewDirectoryNode(path)
		child.Automatic = n.Automatic
		child.Restore = append([]string(nil), restore...)
		n.Children[path] = child
	}
	return child
}

// Collapse removes a child and its pending restoration preferences
// (directory-node.ts:76-86).
func (n *DirectoryNode) Collapse(path string) {
	n.Restore = filterPaths(n.Restore, func(value string) bool {
		return value != path && !hasPathPrefix(value, path)
	})
	delete(n.Children, path)
}

// SetAutomatic controls subtree rereads without ending subscriptions
// (directory-node.ts:88-96). A directory that went dirty while automatic
// refresh was off stays dirty, so the shell lists it again once the setting is
// on.
func (n *DirectoryNode) SetAutomatic(enabled bool) {
	n.Automatic = enabled
	for _, child := range n.Children {
		child.SetAutomatic(enabled)
	}
}

// MarkDirty invalidates this directory, so the next read lists it again
// (directory-node.ts:98-103, `refresh`).
func (n *DirectoryNode) MarkDirty() { n.Dirty = true }

// TakeDirty clears the dirty mark and reports whether the directory was
// invalidated since its last read (directory-node.ts:134-138).
func (n *DirectoryNode) TakeDirty() bool {
	dirty := n.Dirty
	n.Dirty = false
	return dirty
}

// MarkTreeDirty invalidates this node and its open descendants
// (directory-node.ts:105-109, `refreshTree`).
func (n *DirectoryNode) MarkTreeDirty() {
	n.MarkDirty()
	for _, child := range n.Children {
		child.MarkTreeDirty()
	}
}

// Close cancels the active subtree: every child goes (directory-node.ts:111-116).
func (n *DirectoryNode) Close() {
	n.Children = map[string]*DirectoryNode{}
	n.Restore = nil
}

// Reconcile applies one settled listing to the node's children, as the
// official read does (directory-node.ts:134-155): it closes the children the
// listing no longer holds, opens the directories the restored expansion names,
// and consumes the preferences. It returns the closed and the reopened child
// paths.
func (n *DirectoryNode) Reconcile(level DirLevel) (closed, reopened []string) {
	n.Initialized = true
	listed := make(map[string]bool, len(level.Entries))
	for _, entry := range level.Entries {
		if entry.Type == KindDirectory {
			listed[ChildPath(n.Path, entry.Name)] = true
		}
	}
	for _, path := range SortedLevelPaths(n.Children) {
		if listed[path] {
			continue
		}
		n.Collapse(path)
		closed = append(closed, path)
	}
	for _, path := range SortedLevelPaths(listed) {
		if !containsPath(n.Restore, path) {
			continue
		}
		n.Expand(path, n.Restore)
		reopened = append(reopened, path)
	}
	n.Restore = nil
	return closed, reopened
}

// hasPathPrefix reports whether a path is one of a directory's descendants.
func hasPathPrefix(path, directory string) bool {
	return len(path) > len(directory) && path[:len(directory)] == directory && path[len(directory)] == '/'
}

// containsPath reports whether paths holds value.
func containsPath(paths []string, value string) bool {
	for _, path := range paths {
		if path == value {
			return true
		}
	}
	return false
}

package sidebarfiles

import "testing"

func TestDirectoryNodeFind(t *testing.T) {
	root := NewDirectoryNode("/w")
	child := root.Expand("/w/src", nil)
	grandchild := child.Expand("/w/src/util", nil)
	if got := root.Find("/w/src/util"); got != grandchild {
		t.Fatalf("Find(/w/src/util) = %p, want %p", got, grandchild)
	}
	if got := root.Find("/w/src"); got != child {
		t.Fatalf("Find(/w/src) = %p, want %p", got, child)
	}
	if got := root.Find("/w/missing"); got != nil {
		t.Fatalf("Find(/w/missing) = %p, want nil", got)
	}
	root.Collapse("/w/src")
	if got := root.Find("/w/src/util"); got != nil {
		t.Fatalf("a collapsed subtree is still reachable: %p", got)
	}
}

func TestDirectoryNodeSetExpandedAndCollapse(t *testing.T) {
	root := NewDirectoryNode("/w")
	child := root.Expand("/w/src", []string{"/w/src/util"})
	grandchild := child.Expand("/w/src/util", nil)
	root.SetExpanded([]string{"/w", "/w/src/util"})
	if len(grandchild.Restore) != 2 || grandchild.Restore[1] != "/w/src/util" {
		t.Fatalf("restore preferences = %+v, want them propagated", grandchild.Restore)
	}
	child.Restore = []string{"/w/src/util", "/w/src/other"}
	child.Collapse("/w/src/util")
	want := []string{"/w/src/other"}
	if len(child.Restore) != len(want) || child.Restore[0] != want[0] {
		t.Fatalf("restore preferences after collapse = %+v, want %+v", child.Restore, want)
	}
	if _, known := child.Children["/w/src/util"]; known {
		t.Fatal("collapse kept the child node")
	}
}

func TestDirectoryNodeExpandInheritsAutomatic(t *testing.T) {
	root := NewDirectoryNode("/w")
	root.Automatic = false
	child := root.Expand("/w/src", nil)
	if child.Automatic {
		t.Fatal("a new child must inherit the node's automatic setting")
	}
	root.SetAutomatic(true)
	if !child.Automatic {
		t.Fatal("SetAutomatic did not reach the open descendants")
	}
}

func TestDirectoryNodeDirty(t *testing.T) {
	root := NewDirectoryNode("/w")
	child := root.Expand("/w/src", nil)
	root.MarkTreeDirty()
	if !root.Dirty || !child.Dirty {
		t.Fatalf("MarkTreeDirty left root=%v child=%v dirty", root.Dirty, child.Dirty)
	}
	if !root.TakeDirty() {
		t.Fatal("TakeDirty did not report the invalidation")
	}
	if root.TakeDirty() {
		t.Fatal("TakeDirty reported the same invalidation twice")
	}
	root.Close()
	if len(root.Children) != 0 || root.Restore != nil {
		t.Fatalf("Close left %d children and restore %+v", len(root.Children), root.Restore)
	}
}

func TestDirectoryNodeReconcile(t *testing.T) {
	root := NewDirectoryNode("/w")
	root.Expand("/w/gone", nil)
	root.Expand("/w/kept", nil)
	root.Restore = []string{"/w/kept", "/w/new"}
	closed, reopened := root.Reconcile(DirLevel{Entries: []WorkspaceDirectoryEntry{
		{Name: "kept", Type: KindDirectory},
		{Name: "new", Type: KindDirectory},
		{Name: "file.txt", Type: KindFile},
	}})
	assertStrings(t, "closed", closed, []string{"/w/gone"})
	assertStrings(t, "reopened", reopened, []string{"/w/kept", "/w/new"})
	if _, known := root.Children["/w/gone"]; known {
		t.Fatal("Reconcile kept a directory the listing dropped")
	}
	if _, known := root.Children["/w/new"]; !known {
		t.Fatal("Reconcile did not reopen a restored directory")
	}
	if !root.Initialized {
		t.Fatal("Reconcile did not mark the node initialized")
	}
	if root.Restore != nil {
		t.Fatalf("Reconcile kept the restore preferences: %+v", root.Restore)
	}
}

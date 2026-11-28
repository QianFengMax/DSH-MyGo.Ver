package workspace

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestNewProjectRecordsCreationTime(t *testing.T) {
	root := t.TempDir()
	projectPath := filepath.Join(root, "project")
	if err := os.Mkdir(projectPath, 0700); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(root, "workspace.json")
	store, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	before := time.Now().UnixMilli()
	project, err := store.Select(projectPath)
	after := time.Now().UnixMilli()
	if err != nil {
		t.Fatal(err)
	}
	if project.CreatedAt < before || project.CreatedAt > after {
		t.Fatalf("creation time %d is outside first selection [%d, %d]", project.CreatedAt, before, after)
	}
	restarted, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := restarted.Snapshot().Projects[0].CreatedAt; got != project.CreatedAt {
		t.Fatalf("creation time after restart = %d, want %d", got, project.CreatedAt)
	}
}

func TestExistingProjectKeepsKnownOrUnknownCreationTime(t *testing.T) {
	for _, tc := range []struct {
		name      string
		createdAt int64
	}{
		{name: "legacy"},
		{name: "known", createdAt: 1700000000123},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			projectPath := filepath.Join(root, "project")
			if err := os.Mkdir(projectPath, 0700); err != nil {
				t.Fatal(err)
			}
			canonical, err := filepath.EvalSymlinks(projectPath)
			if err != nil {
				t.Fatal(err)
			}
			record := map[string]any{"path": canonical, "name": "project"}
			if tc.createdAt != 0 {
				record["createdAt"] = tc.createdAt
			}
			data, err := json.Marshal(map[string]any{"projects": []any{record}})
			if err != nil {
				t.Fatal(err)
			}
			statePath := filepath.Join(root, "workspace.json")
			if err := os.WriteFile(statePath, data, 0600); err != nil {
				t.Fatal(err)
			}
			store, err := Open(statePath)
			if err != nil {
				t.Fatal(err)
			}
			project, err := store.Select(projectPath)
			if err != nil {
				t.Fatal(err)
			}
			if project.CreatedAt != tc.createdAt {
				t.Fatalf("reselection changed creation time to %d, want %d", project.CreatedAt, tc.createdAt)
			}
			if err := store.Rename(project.Path, "renamed"); err != nil {
				t.Fatal(err)
			}
			restarted, err := Open(statePath)
			if err != nil {
				t.Fatal(err)
			}
			if got := restarted.Snapshot().Projects[0].CreatedAt; got != tc.createdAt {
				t.Fatalf("rename or restart changed creation time to %d, want %d", got, tc.createdAt)
			}
			if tc.createdAt == 0 {
				saved, err := os.ReadFile(statePath)
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(saved, []byte(`"createdAt"`)) {
					t.Fatalf("legacy project acquired a creation timestamp: %s", saved)
				}
			}
		})
	}
}

func TestProjectRenamePreservesStateAndOrder(t *testing.T) {
	root := t.TempDir()
	statePath := filepath.Join(root, "workspace.json")
	store, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var first Project
	for _, name := range []string{"first", "second"} {
		projectPath := filepath.Join(root, name)
		if err := os.Mkdir(projectPath, 0700); err != nil {
			t.Fatal(err)
		}
		project, err := store.Select(projectPath)
		if err != nil {
			t.Fatal(err)
		}
		if name == "first" {
			first = project
		}
	}
	if err := store.SetSession(first.Path, " exact-session-id "); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(first.Path, "draft in 中文\nsecond line"); err != nil {
		t.Fatal(err)
	}
	want := store.Snapshot()
	want.Projects[1].Name = "工作项目"
	if err := store.Rename(first.Path, " \t工作项目\n "); err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("rename changed other project state or order:\ngot  %+v\nwant %+v", got, want)
	}
	if err := store.Rename(first.Path, "工作项目"); err != nil {
		t.Fatalf("unchanged name should be allowed: %v", err)
	}
	restarted, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := restarted.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("renamed state did not survive restart:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestProjectRenameRejectsInvalidNamesAndUnknownProjects(t *testing.T) {
	root := t.TempDir()
	statePath := filepath.Join(root, "workspace.json")
	store, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var first Project
	for _, name := range []string{"first", "second"} {
		projectPath := filepath.Join(root, name)
		if err := os.Mkdir(projectPath, 0700); err != nil {
			t.Fatal(err)
		}
		project, err := store.Select(projectPath)
		if err != nil {
			t.Fatal(err)
		}
		if name == "first" {
			first = project
		}
	}
	before := store.Snapshot()
	saved, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		path  string
		title string
	}{
		{name: "blank", path: first.Path, title: " \t\n　"},
		{name: "duplicate", path: first.Path, title: " \tsecond\n"},
		{name: "unselected", path: filepath.Join(root, "unknown"), title: "valid name"},
		{name: "empty-path", title: "valid name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.Rename(tc.path, tc.title); err == nil {
				t.Fatal("invalid rename succeeded")
			}
			if !reflect.DeepEqual(store.Snapshot(), before) {
				t.Fatal("failed rename changed in-memory state")
			}
			if got, err := os.ReadFile(statePath); err != nil || !bytes.Equal(got, saved) {
				t.Fatalf("failed rename changed saved state: %v", err)
			}
		})
	}
}

func TestProjectRenamePreservesMemoryWhenReplacementFails(t *testing.T) {
	root := t.TempDir()
	projectPath := filepath.Join(root, "project")
	if err := os.Mkdir(projectPath, 0700); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(root, "workspace.json")
	store, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	project, err := store.Select(projectPath)
	if err != nil {
		t.Fatal(err)
	}
	before := store.Snapshot()
	saved, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	backupPath := statePath + ".saved"
	if err := os.Rename(statePath, backupPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(statePath, 0700); err != nil {
		t.Fatal(err)
	}
	if err := store.Rename(project.Path, "must not commit"); err == nil {
		t.Fatal("replacing a directory with the state file succeeded")
	}
	if !reflect.DeepEqual(store.Snapshot(), before) {
		t.Fatal("failed replacement changed in-memory state")
	}
	if got, err := os.ReadFile(backupPath); err != nil || !bytes.Equal(got, saved) {
		t.Fatalf("failed replacement changed the prior saved state: %v", err)
	}
}

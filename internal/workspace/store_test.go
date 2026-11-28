package workspace

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProjectsSurviveRestart(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, name := range []string{"first", "second"} {
		if err := os.Mkdir(name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	statePath := filepath.Join(root, "config", "workspace.json")
	store, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("opening missing state should not create it: %v", err)
	}
	first, err := store.Select("first" + string(filepath.Separator) + ".." + string(filepath.Separator) + "first")
	if err != nil {
		t.Fatal(err)
	}
	wantPath, err := filepath.EvalSymlinks(filepath.Join(root, "first"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Path != wantPath || first.Name != "first" {
		t.Fatalf("selected project was not canonical: %+v, want path %q", first, wantPath)
	}
	const sessionID = " exact-dsh-session-id "
	const draft = "Draft in 中文\n  second line\n"
	if err := store.SetSession(first.Path, sessionID); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(first.Path, draft); err != nil {
		t.Fatal(err)
	}
	second, err := store.Select("second")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetSession(second.Path, "another-session"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(second.Path, "temporary"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(second.Path, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(first.Path, draft); err != nil {
		t.Fatal(err)
	}

	restarted, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	projects := restarted.Snapshot().Projects
	if len(projects) != 2 || projects[0].Path != second.Path || projects[1].Path != first.Path {
		t.Fatalf("recent project order did not survive restart: %+v", projects)
	}
	if projects[1].SessionID != sessionID || projects[1].Draft != draft {
		t.Fatalf("first project lost exact session or draft: %+v", projects[1])
	}
	if projects[0].SessionID != "another-session" || projects[0].Draft != "" {
		t.Fatalf("second project state was not independent or draft did not clear: %+v", projects[0])
	}
	projects[0].Draft = "must not escape snapshot"
	if restarted.Snapshot().Projects[0].Draft != "" {
		t.Fatal("modifying snapshot changed the store")
	}
	selected, err := restarted.Select(first.Path)
	if err != nil {
		t.Fatal(err)
	}
	if selected.SessionID != sessionID || selected.Draft != draft {
		t.Fatalf("reselecting a project lost its state: %+v", selected)
	}
	again, err := Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Snapshot(); len(got.Projects) != 2 || got.Projects[0].Path != first.Path || got.Projects[1].Path != second.Path {
		t.Fatalf("reselection did not persist recent-project order: %+v", got)
	}
}

func TestMalformedStateIsPreserved(t *testing.T) {
	for name, contents := range map[string]string{
		"truncated":    `{"projects":[`,
		"null":         `null`,
		"wrong-type":   `{"projects":"bad"}`,
		"unknown":      `{"projects":[],"unrecognized":true}`,
		"extra-value":  `{"projects":[]} {"projects":[]}`,
		"invalid-path": `{"projects":[{"path":"relative","name":"relative"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "workspace.json")
			if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			store, err := Open(path)
			if err == nil || store != nil {
				t.Fatalf("malformed state should fail visibly: store=%v, err=%v", store, err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != contents {
				t.Fatal("opening malformed state changed the file")
			}
		})
	}
}

func TestFailedChangesPreserveState(t *testing.T) {
	root := t.TempDir()
	projectPath := filepath.Join(root, "project")
	if err := os.Mkdir(projectPath, 0700); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(root, "config", "workspace.json")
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
	for name, path := range map[string]string{
		"missing": filepath.Join(root, "missing"),
		"file":    statePath,
		"empty":   "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := store.Select(path); err == nil {
				t.Fatal("invalid directory was accepted")
			}
			if !reflect.DeepEqual(store.Snapshot(), before) {
				t.Fatal("failed selection changed in-memory state")
			}
		})
	}
	if err := store.SetSession(filepath.Join(root, "unselected"), "id"); err == nil {
		t.Fatal("unselected project accepted a session")
	}
	if got, err := os.ReadFile(statePath); err != nil || string(got) != string(saved) {
		t.Fatalf("failed changes altered persisted state: %v", err)
	}

	// Make a real filesystem failure without a mocked writer or special ACLs.
	// Moving the config aside and putting a file at its parent path prevents
	// creation of the same-directory temporary file on every supported OS.
	configDir := filepath.Dir(statePath)
	backupDir := configDir + "-backup"
	if err := os.Rename(configDir, backupDir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configDir, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDraft(project.Path, "must not commit"); err == nil {
		t.Fatal("saving into an unusable directory succeeded")
	}
	if !reflect.DeepEqual(store.Snapshot(), before) {
		t.Fatal("failed save changed in-memory state")
	}
	if got, err := os.ReadFile(filepath.Join(backupDir, filepath.Base(statePath))); err != nil || string(got) != string(saved) {
		t.Fatalf("failed save changed previous state: %v", err)
	}
}

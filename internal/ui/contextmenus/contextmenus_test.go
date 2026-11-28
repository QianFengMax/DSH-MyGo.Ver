package contextmenus

import (
	"errors"
	"testing"
)

type testSession struct{}

func (testSession) SessionID() string { return "session-1" }

// The official session menu is composed from several plugin registrations and
// keeps their registration order.
func TestItemsKeepRegistrationOrderAcrossRegistrations(t *testing.T) {
	registry := New()
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{
		{ID: "copy", Label: "复制会话为 Markdown"},
		{ID: "download", Label: "下载 Session 日志"},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{
		{ID: "openIn", Label: "在应用中打开", Submenu: []Item{{ID: "vscode", Label: "VS Code"}}},
		{ID: "feedback", Label: "反馈", SeparatorBefore: true},
	}}); err != nil {
		t.Fatal(err)
	}
	items := registry.Items(ScopeSession)
	want := []string{"copy", "download", "openIn", "feedback"}
	if len(items) != len(want) {
		t.Fatalf("items = %d, want %d", len(items), len(want))
	}
	for i, id := range want {
		if items[i].ID != id {
			t.Fatalf("item %d = %q, want %q", i, items[i].ID, id)
		}
	}
	if len(items[2].Submenu) != 1 || items[2].Submenu[0].Label != "VS Code" {
		t.Fatalf("submenu lost: %+v", items[2].Submenu)
	}
	if !items[3].SeparatorBefore {
		t.Fatal("separatorBefore lost")
	}
}

// Scopes do not leak into each other.
func TestScopesAreIsolated(t *testing.T) {
	registry := New()
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "复制"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(Menu{Scope: ScopeWorkspace, Items: []Item{{ID: "rename", Label: "重命名"}}}); err != nil {
		t.Fatal(err)
	}
	session := registry.Items(ScopeSession)
	if len(session) != 1 || session[0].ID != "copy" {
		t.Fatalf("session items = %+v", session)
	}
	workspace := registry.Items(ScopeWorkspace)
	if len(workspace) != 1 || workspace[0].ID != "rename" {
		t.Fatalf("workspace items = %+v", workspace)
	}
}

// Duplicate IDs fail loudly instead of shadowing a sibling plugin's row.
func TestDuplicateItemFailsLoud(t *testing.T) {
	registry := New()
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "复制"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "另一个复制"}}}); !errors.Is(err, ErrDuplicateItem) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "x"}, {ID: "copy", Label: "y"}}}); !errors.Is(err, ErrDuplicateItem) {
		t.Fatalf("in-menu duplicate error = %v", err)
	}
}

// A disposer (effect teardown / HMR) removes exactly its own registration.
func TestDisposerRemovesItsOwnRegistration(t *testing.T) {
	registry := New()
	disposeCopy, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "复制"}}})
	if err != nil {
		t.Fatal(err)
	}
	disposeDownload, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "download", Label: "下载"}}})
	if err != nil {
		t.Fatal(err)
	}
	disposeCopy()
	items := registry.Items(ScopeSession)
	if len(items) != 1 || items[0].ID != "download" {
		t.Fatalf("after dispose = %+v", items)
	}
	// Re-registering a released id works.
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "复制"}}}); err != nil {
		t.Fatalf("re-register after dispose = %v", err)
	}
	disposeDownload()
	if items := registry.Items(ScopeSession); len(items) != 1 || items[0].ID != "copy" {
		t.Fatalf("after second dispose = %+v", items)
	}
}

// Registering the same id in a different scope stays legal.
func TestSameIDDifferentScopes(t *testing.T) {
	registry := New()
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{ID: "copy", Label: "复制"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(Menu{Scope: ScopeWorkspace, Items: []Item{{ID: "copy", Label: "复制"}}}); err != nil {
		t.Fatalf("same id in another scope must be allowed: %v", err)
	}
}

// A scope without registrations reports empty rather than inventing rows.
func TestEmptyScopeHasNoItems(t *testing.T) {
	registry := New()
	if registry.Has(ScopeSession) {
		t.Fatal("empty registry reported a menu")
	}
	if items := registry.Items(ScopeSession); len(items) != 0 {
		t.Fatalf("items = %+v", items)
	}
	if _, err := registry.Register(Menu{Scope: "", Items: []Item{{ID: "x"}}}); err == nil {
		t.Fatal("menu without a scope was accepted")
	}
	if _, err := registry.Register(Menu{Scope: ScopeSession, Items: []Item{{Label: "无 id"}}}); err == nil {
		t.Fatal("item without an id was accepted")
	}
}

func TestDynamicResolveCapturesTargetAndCancelsPreviousOpen(t *testing.T) {
	registry := New()
	started := make(chan struct{})
	if _, err := registry.RegisterContribution(Contribution{Target: "file", ID: "inspect", Order: 10, Resolve: func(target Target, cancel <-chan struct{}) ([]Item, error) {
		if target.Value["path"] == "old.txt" {
			close(started)
			<-cancel
			return nil, ErrCancelled
		}
		return []Item{{Key: "copy", Content: target.Value["path"].(string)}}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	first := make(chan error, 1)
	go func() {
		_, err := registry.Open(Target{Kind: "file", Value: map[string]any{"path": "old.txt"}})
		first <- err
	}()
	<-started
	active, err := registry.Open(Target{Kind: "file", Value: map[string]any{"path": "new.txt"}})
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	if len(active.Items) != 1 || active.Items[0].Content != "new.txt" {
		t.Fatalf("active = %+v", active)
	}
	if err := <-first; !errors.Is(err, ErrCancelled) {
		t.Fatalf("first open error = %v, want cancellation", err)
	}
	if got := registry.Active(); got == nil || got.Target.Value["path"] != "new.txt" {
		t.Fatalf("active target = %+v", got)
	}
}

func TestDynamicDisposerAndNotify(t *testing.T) {
	registry := New()
	dispose, err := registry.RegisterContribution(Contribution{Target: "url", ID: "open", Resolve: func(Target, <-chan struct{}) ([]Item, error) { return []Item{{Key: "open", Content: "Open"}}, nil }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Open(Target{Kind: "url", Value: map[string]any{"url": "https://example.test"}}); err != nil {
		t.Fatal(err)
	}
	before := registry.Active().Revision
	if got := registry.Notify(); got != before+1 {
		t.Fatalf("revision = %d, want %d", got, before+1)
	}
	dispose()
	if _, err := registry.Open(Target{Kind: "url"}); err != nil {
		t.Fatal(err)
	}
	if got := registry.Active(); got == nil || len(got.Items) != 0 {
		t.Fatalf("disposed items = %+v", got)
	}
}

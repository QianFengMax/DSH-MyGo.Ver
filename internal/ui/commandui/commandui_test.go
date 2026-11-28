package commandui

import (
	"errors"
	"strings"
	"testing"
)

type testSession struct{ id string }

func (s testSession) SessionID() string { return s.id }

func action() CommandUiSpec {
	return CommandUiSpec{Action: &ActionSpec{Run: func(Session) {}}}
}

// The official contract reads row copy on every candidate pass, so a locale
// change reaches the next menu open without re-registration.
func TestRowCopyIsReadPerPass(t *testing.T) {
	registry := New()
	title := "文件"
	dispose, err := registry.Register(CommandContribution{
		Name:  "file",
		Label: func() string { return title },
		UI:    action(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer dispose()
	rows, err := registry.Candidates(nil, testSession{id: "s"})
	if err != nil || len(rows) != 1 || rows[0].Label != "文件" {
		t.Fatalf("first pass = %+v, %v", rows, err)
	}
	title = "File"
	rows, err = registry.Candidates(nil, testSession{id: "s"})
	if err != nil || rows[0].Label != "File" {
		t.Fatalf("second pass = %+v, %v", rows, err)
	}
}

// Duplicate names fail loud at registration, and the disposer removes exactly
// one contribution.
func TestRegisterDisposeAndDuplicates(t *testing.T) {
	registry := New()
	dispose, err := registry.Register(CommandContribution{Name: "model", UI: action()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(CommandContribution{Name: "model", UI: action()}); !errors.Is(err, ErrDuplicateName) {
		t.Fatalf("duplicate register error = %v", err)
	}
	dispose()
	if _, err := registry.Register(CommandContribution{Name: "model", UI: action()}); err != nil {
		t.Fatalf("re-register after dispose = %v", err)
	}
	dispose()
	if _, err := registry.Register(CommandContribution{Name: "model", UI: action()}); err == nil {
		t.Fatal("disposer ran twice and removed the second registration")
	}
}

// A contribution may not shadow a host catalog command.
func TestHostCollisionFailsLoud(t *testing.T) {
	registry := New()
	if _, err := registry.Register(CommandContribution{Name: "compact", UI: action()}); err != nil {
		t.Fatal(err)
	}
	_, err := registry.Candidates([]HostCommand{{Name: "compact", Label: "压缩"}}, testSession{})
	if !errors.Is(err, ErrHostCollision) {
		t.Fatalf("collision error = %v", err)
	}
}

// A decoration attaches only to a matching host row and never manufactures one.
func TestDecorationNeedsHostRow(t *testing.T) {
	registry := New()
	popup := CommandUiSpec{PopupSelect: &PopupSelectSpec{}}
	if _, err := registry.Decorate(CommandDecoration{Name: "model", UI: popup}); err != nil {
		t.Fatal(err)
	}
	rows, err := registry.Candidates([]HostCommand{{Name: "export", Label: "下载日志"}}, testSession{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "export" || rows[0].Decoration.PopupSelect != nil {
		t.Fatalf("unrelated host row carried the decoration: %+v", rows)
	}
	rows, err = registry.Candidates([]HostCommand{{Name: "model", Label: "模型"}}, testSession{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || !rows[0].Host || rows[0].Decoration.PopupSelect == nil {
		t.Fatalf("decoration did not attach to its host row: %+v", rows)
	}
}

// Availability is a capability filter evaluated per pass; hidden rows keep
// their registration for a later pass.
func TestAvailabilityFiltersPerPass(t *testing.T) {
	registry := New()
	allowed := false
	if _, err := registry.Register(CommandContribution{
		Name:      "goal",
		Available: func(Session) bool { return allowed },
		UI:        action(),
	}); err != nil {
		t.Fatal(err)
	}
	if rows, _ := registry.Candidates(nil, testSession{}); len(rows) != 0 {
		t.Fatalf("unavailable row was listed: %+v", rows)
	}
	allowed = true
	if rows, _ := registry.Candidates(nil, testSession{}); len(rows) != 1 {
		t.Fatalf("available row missing: %+v", rows)
	}
}

// Dismiss reaches the shell hook for the named command only.
func TestDismissReachesShell(t *testing.T) {
	registry := New()
	var dismissed []string
	registry.OnDismiss(func(name string) { dismissed = append(dismissed, name) })
	registry.Dismiss("permission")
	if len(dismissed) != 1 || dismissed[0] != "permission" {
		t.Fatalf("dismissed = %v", dismissed)
	}
}

// Rows keep registration order after host rows, so the menu's Add section stays
// ahead of the Commands section.
func TestCandidateOrderKeepsRegistrationOrder(t *testing.T) {
	registry := New()
	for _, name := range []string{"file", "goal", "plan"} {
		name := name
		if _, err := registry.Register(CommandContribution{Name: name, Label: func() string { return strings.ToUpper(name) }, UI: action()}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := registry.Candidates([]HostCommand{{Name: "compact"}}, testSession{})
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, row := range rows {
		got += row.Name + ","
	}
	if got != "compact,file,goal,plan," {
		t.Fatalf("order = %s", got)
	}
}

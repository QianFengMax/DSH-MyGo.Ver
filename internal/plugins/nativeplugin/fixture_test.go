package nativeplugin

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// fixtureRoot is where np-compiler keeps the golden IR of its fixtures.
const fixtureRoot = "../../../tests/native-plugin/fixtures"

// compilerFixture is one golden IR the compiler emits.
type compilerFixture struct {
	name  string
	want  string
	notes string
}

var compilerFixtures = []compilerFixture{
	{name: "ir-features", want: "title", notes: "all six node kinds, hooks, hover state and a Button primitive"},
	{name: "ui-action-cards", want: "settings.title", notes: "real official subset, Switch + Tooltip primitives"},
	{name: "ui-settings-shell", want: "timeoutMs", notes: "settings page subset, form wrappers render as partial"},
	{name: "ui-settings-agent-loop", want: "maxParallel", notes: "settings page subset"},
	{name: "ui-settings-session-log", want: "", notes: "no owner props: renders the empty branch without failing"},
	{name: "ui-conversation-chain-factory", want: "", notes: "chain election + factory render + factory:local + default locals"},
	{name: "ui-jobs-store-locale", want: "", notes: "store seat: defineStore + useStore selector + action, plus the locale seat"},
}

// TestCompilerFixturesRender runs the IR np-compiler emits through this runtime.
// A fixture that is not present skips, so the package still tests itself before
// the compiler output lands.
func TestCompilerFixturesRender(t *testing.T) {
	for _, fixture := range compilerFixtures {
		fixture := fixture
		t.Run(fixture.name, func(t *testing.T) {
			dir := filepath.Join(fixtureRoot, fixture.name, "expected")
			if _, err := os.Stat(filepath.Join(dir, IRFileName)); err != nil {
				t.Skipf("compiler fixture %s is not present", fixture.name)
			}
			runtime, err := LoadDir(dir, Options{Session: testSession("fixture-session")})
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			defer func() { _ = runtime.Close() }()
			view := ui.NewTester(runtime.View, 900, 700)
			// A compiled document declares its Cordis services in plugin.inject.
			// The services this host cannot serve (configForms, remote.* for these
			// fixtures) are ServiceNotes, not Problems: the plugin still renders.
			// StrictServices is the opt-in that turns them into load-time
			// Problems, and the service names must still be listed.
			if problems := runtime.Problems(); len(problems) != 0 {
				t.Fatalf("render problems: %+v", problems)
			}
			if len(runtime.ServiceNotes()) != len(runtime.MissingServices()) {
				t.Fatalf("service notes %+v != MissingServices %v", runtime.ServiceNotes(), runtime.MissingServices())
			}
			if fixture.want != "" && !view.HasText(fixture.want) {
				t.Fatalf("%s: text %q missing, texts = %q", fixture.notes, fixture.want, view.Texts())
			}
			if len(view.Texts()) == 0 && runtime.LastFrame().Nodes == 0 {
				t.Fatalf("%s: rendered nothing at all", fixture.notes)
			}
			t.Logf("%s: %d texts, partials = %v", fixture.notes, len(view.Texts()), runtime.Partials())
			if os.Getenv("NP_SHOTS") == "1" {
				writeScreenshot(t, view, "runtime-"+fixture.name+".png")
			}
		})
	}
}

// TestCompilerFixtureSlotsRegister installs the slots of the real fixtures on
// the host and asserts the settings page lands in the kernel registry.
func TestCompilerFixtureSlotsRegister(t *testing.T) {
	dir := filepath.Join(fixtureRoot, "ui-settings-shell", "expected")
	if _, err := os.Stat(filepath.Join(dir, IRFileName)); err != nil {
		t.Skip("compiler fixture ui-settings-shell is not present")
	}
	runtime, err := LoadDir(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	unregister := runtime.RegisterSlots()
	defer unregister()
	if len(runtime.Slots()) == 0 {
		t.Fatal("fixture declares no slots")
	}
	if !contains(runtime.Slots()[0].Name, ".") {
		t.Fatalf("slot name %q is not a domain path", runtime.Slots()[0].Name)
	}
}

// writeScreenshot stores one rendered frame for the acceptance record.
func writeScreenshot(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	image := view.Image()
	if image == nil {
		t.Fatal("tester produced no image")
	}
	dir := filepath.Join("..", "..", "..", ".research", "native-plugin", "shots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := png.Encode(file, image); err != nil {
		t.Fatal(err)
	}
	absolute, _ := filepath.Abs(path)
	t.Logf("wrote %s", absolute)
}

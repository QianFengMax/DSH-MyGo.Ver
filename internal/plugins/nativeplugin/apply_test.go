package nativeplugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// apply_test.go covers the compiler's __np.apply(ctx) contract and the two
// owner-data seams beside it: a state hook's deferred initExpr, and the
// ctx.props.__hooks map an inject-face hook reads.

// loadApplyFixture writes one hand-written plugin directory and loads it
// through LoadDir, so every test exercises the real load path (including the
// apply replay) instead of calling the engine directly.
func loadApplyFixture(t *testing.T, document, logic string) *Runtime {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, IRFileName), []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, LogicFileName), []byte(logic), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime, err := LoadDir(dir, Options{})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	return runtime
}

// applyDocument is a plugin whose IR declares one slot while logic.js declares
// another registration for the same name plus a second slot only apply knows:
// the effective list must be apply's, in apply order.
const applyDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/hand-apply", "entry": "logic.js", "root": "r0"},
  "components": {
    "comp0": {"render": "r1", "hooks": []},
    "comp1": {"render": "r2", "hooks": []}
  },
  "nodes": {
    "r0": {"kind": "text", "value": "root"},
    "r1": {"kind": "text", "expr": "e0"},
    "r2": {"kind": "text", "value": "toast"}
  },
  "slots": [{"name": "settings.general.item", "component": "comp0", "title": "IR title", "order": 1}]
}`

const applyLogic = `(function () {
  globalThis.__np = {
    apply: function (ctx) {
      ctx.slots.register({name: 'settings.general.item', id: 'hand-id', title: 'Applied title', order: 9}, 'comp0');
      ctx.slots.register({name: 'shell.overlay', id: 'hand-toast'}, 'comp1');
    },
    e0: function (ctx) {
      var plan = (ctx.props.__hooks && ctx.props.__hooks.projection)['plan'];
      return plan === undefined ? 'no-plan' : plan;
    }
  };
})();`

// TestApplyRegistersSlotsAndOverridesIR is the contract's core: LoadDir runs
// __np.apply(ctx), the two registrations become the seated slots, and the one
// name ir.slots also declares is taken from apply (title, id, order).
func TestApplyRegistersSlotsAndOverridesIR(t *testing.T) {
	runtime := loadApplyFixture(t, applyDocument, applyLogic)
	want := []SlotDecl{
		{Name: "settings.general.item", Component: "comp0", ID: "hand-id", Title: "Applied title", Order: 9},
		{Name: "shell.overlay", Component: "comp1", ID: "hand-toast"},
	}
	if got := runtime.effectiveSlots(); !reflect.DeepEqual(got, want) {
		t.Fatalf("seated slots = %+v, want apply result %+v", got, want)
	}
	if got := runtime.SlotNames(); !reflect.DeepEqual(got, []string{"settings.general.item", "shell.overlay"}) {
		t.Fatalf("ctx.slots names = %q", got)
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("apply reported problems: %+v", problems)
	}

	props := map[string]any{
		"__hooks": map[string]any{"projection": map[string]any{"plan": "from-owner"}},
	}
	settings := ui.NewTester(func(c *ui.Context) {
		runtime.RenderSlot(c, "settings.general.item", props)
	}, 400, 200)
	if !settings.HasText("from-owner") {
		t.Fatalf("settings slot did not read ctx.props.__hooks.projection['plan']: texts = %q", settings.Texts())
	}
	toast := ui.NewTester(func(c *ui.Context) {
		runtime.RenderSlot(c, "shell.overlay", nil)
	}, 400, 200)
	if !toast.HasText("toast") {
		t.Fatalf("apply-only slot did not render: texts = %q", toast.Texts())
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("render reported problems: %+v", problems)
	}
}

const applyThrowDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/hand-apply-throw", "entry": "logic.js", "root": "r0"},
  "components": {
    "comp0": {"render": "r1", "hooks": []}
  },
  "nodes": {
    "r0": {"kind": "text", "value": "root"},
    "r1": {"kind": "text", "value": "still renders"}
  },
  "slots": [{"name": "settings.general.item", "component": "comp0"}]
}`

// TestApplyThrowReportsButKeepsRendering checks that a throwing apply becomes a
// Problem and the IR declarations still seat and render: a broken replay never
// takes the plugin's UI down.
func TestApplyThrowReportsButKeepsRendering(t *testing.T) {
	logic := `(function () {
	  globalThis.__np = {
	    apply: function (ctx) {
	      ctx.slots.register({name: 'settings.general.item'}, 'comp0');
	      throw new Error('apply boom');
	    }
	  };
	})();`
	runtime := loadApplyFixture(t, applyThrowDocument, logic)

	problems := runtime.Problems()
	if len(problems) != 1 {
		t.Fatalf("problems = %+v, want one apply failure", problems)
	}
	if problems[0].Code != CodeLogicCall || problems[0].Where != "apply" || !strings.Contains(problems[0].Message, "apply boom") {
		t.Fatalf("apply problem = %+v", problems[0])
	}
	if got := runtime.SlotNames(); !reflect.DeepEqual(got, []string{"settings.general.item"}) {
		t.Fatalf("IR fallback slots were dropped: slots = %q", got)
	}
	view := ui.NewTester(func(c *ui.Context) {
		runtime.RenderSlot(c, "settings.general.item", nil)
	}, 400, 200)
	if !view.HasText("still renders") {
		t.Fatalf("a throwing apply blocked rendering: texts = %q", view.Texts())
	}
}

const initExprDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/hand-initexpr", "entry": "logic.js", "root": "r0"},
  "components": {
    "comp0": {"render": "r1", "hooks": [{"kind": "state", "slot": 0, "init": null, "initExpr": "i0"}]}
  },
  "nodes": {
    "r0": {"kind": "text", "value": "root"},
    "r1": {"kind": "text", "expr": "e0"}
  },
  "slots": [{"name": "settings.general.item", "component": "comp0"}]
}`

// TestInitExprEvaluatesOnceWithInstanceProps checks the deferred useState
// initializer: it runs once when the instance is created, sees that instance's
// props (including __hooks), and its result is the slot value every frame reads.
func TestInitExprEvaluatesOnceWithInstanceProps(t *testing.T) {
	logic := `(function () {
	  var calls = 0;
	  globalThis.__np = {
	    i0: function (ctx) {
	      calls++;
	      globalThis.__initCalls = calls;
	      var plan = (ctx.props.__hooks && ctx.props.__hooks.projection)['plan'];
	      return {plan: plan, title: ctx.props.title};
	    },
	    e0: function (ctx) {
	      var slot = ctx.state(0);
	      return 'plan=' + slot.plan + ';title=' + slot.title + ';calls=' + globalThis.__initCalls;
	    }
	  };
	})();`
	runtime := loadApplyFixture(t, initExprDocument, logic)
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("load reported initExpr problems: %+v", problems)
	}
	props := map[string]any{
		"title":   "T",
		"__hooks": map[string]any{"projection": map[string]any{"plan": "plan-a"}},
	}
	view := ui.NewTester(func(c *ui.Context) {
		runtime.RenderComponent(c, "comp0", props)
	}, 400, 200)
	if !view.HasText("plan=plan-a;title=T;calls=1") {
		t.Fatalf("initExpr result not in the slot: texts = %q", view.Texts())
	}
	// Another frame must reuse the slot, not re-run the initializer.
	view.Frame()
	if !view.HasText("plan=plan-a;title=T;calls=1") {
		t.Fatalf("initExpr ran again on a later frame: texts = %q", view.Texts())
	}
	if got, err := runtime.State("comp0", 0); err != nil {
		t.Fatalf("state: %v", err)
	} else if slot, ok := got.(map[string]any); !ok || slot["plan"] != "plan-a" || slot["title"] != "T" {
		t.Fatalf("slot 0 = %#v, want the evaluated object", got)
	}
}

// TestInitExprFailureKeepsSlotNull checks the failure half: the Problem is
// recorded, the slot stays null, and the component still renders.
func TestInitExprFailureKeepsSlotNull(t *testing.T) {
	logic := `(function () {
	  globalThis.__np = {
	    i0: function (ctx) { throw new Error('init boom'); },
	    e0: function (ctx) { return 'slot=' + String(ctx.state(0)); }
	  };
	})();`
	runtime := loadApplyFixture(t, initExprDocument, logic)
	view := ui.NewTester(func(c *ui.Context) {
		runtime.RenderComponent(c, "comp0", nil)
	}, 400, 200)
	if !view.HasText("slot=null") {
		t.Fatalf("a failed initExpr blocked rendering: texts = %q", view.Texts())
	}
	problems := runtime.Problems()
	if len(problems) != 1 || problems[0].Code != CodeLogicCall || !strings.Contains(problems[0].Message, "init boom") {
		t.Fatalf("initExpr problem = %+v", problems)
	}
	if got, err := runtime.State("comp0", 0); err != nil {
		t.Fatalf("state: %v", err)
	} else if got != nil {
		t.Fatalf("slot 0 = %#v, want null after a failed initExpr", got)
	}
}

// TestOwnerPropsEntrySuppliesInjectHooks covers the host entry for owner props:
// Options.OwnerProps and HostServices.OwnerProps both reach logic as
// ctx.props.__hooks, so a nil RenderSlot still renders the owner-data branch.
func TestOwnerPropsEntrySuppliesInjectHooks(t *testing.T) {
	dir := filepath.Join(fixtureRoot, "structure", "expected")
	if _, err := os.Stat(filepath.Join(dir, IRFileName)); err != nil {
		t.Skip("compiler fixture structure is not present")
	}
	owner := func(rows ...string) map[string]any {
		items := make([]any, len(rows))
		for i, row := range rows {
			items[i] = row
		}
		return map[string]any{
			"__hooks": map[string]any{
				"projection": map[string]any{
					"plan": map[string]any{"mode": "list", "rows": items},
				},
			},
		}
	}

	hostRuntime, err := LoadDir(dir, Options{Host: HostServices{
		OwnerProps: func(component string) map[string]any { return owner("host-row") },
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hostRuntime.Close() }()
	hostView := ui.NewTester(func(c *ui.Context) {
		hostRuntime.RenderSlot(c, "settings.general.item", nil)
	}, 900, 700)
	if !hostView.HasText("host-row") {
		t.Fatalf("HostServices.OwnerProps did not reach ctx.props.__hooks: texts = %q", hostView.Texts())
	}

	optionRuntime, err := LoadDir(dir, Options{
		OwnerProps: func(component string) map[string]any { return owner("option-row") },
		Host: HostServices{
			OwnerProps: func(component string) map[string]any { return owner("host-row") },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = optionRuntime.Close() }()
	optionView := ui.NewTester(func(c *ui.Context) {
		optionRuntime.RenderSlot(c, "settings.general.item", nil)
	}, 900, 700)
	if !optionView.HasText("option-row") || optionView.HasText("host-row") {
		t.Fatalf("Options.OwnerProps did not take precedence: texts = %q", optionView.Texts())
	}

	// Explicit render props are the override layer: owner data still supplies
	// __hooks when the caller passes only its own props.
	mixedRuntime, err := LoadDir(dir, Options{Host: HostServices{
		OwnerProps: func(component string) map[string]any { return owner("mixed-row") },
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = mixedRuntime.Close() }()
	mixedView := ui.NewTester(func(c *ui.Context) {
		mixedRuntime.RenderSlot(c, "settings.general.item", map[string]any{"title": "explicit"})
	}, 900, 700)
	if !mixedView.HasText("mixed-row") {
		t.Fatalf("explicit props dropped OwnerProps.__hooks: texts = %q", mixedView.Texts())
	}
}

// TestStructureFixtureAppliesAndRenders loads the compiler's structure fixture
// and renders both slots it registers through __np.apply: the settings item
// (initExpr + key-form inject hook, now also slot nodes and a node-valued prop)
// and the shell overlay that seats two contributions, the toast and the root
// slot node.
func TestStructureFixtureAppliesAndRenders(t *testing.T) {
	dir := filepath.Join(fixtureRoot, "structure", "expected")
	if _, err := os.Stat(filepath.Join(dir, IRFileName)); err != nil {
		t.Skip("compiler fixture structure is not present")
	}
	var selectedTabs []string
	// Both callbacks share one code body and carry different captured owners.
	var callbacks []func(string)
	for _, owner := range []string{"first:", "replacement:", "second-window:"} {
		owner := owner
		callbacks = append(callbacks, func(tab string) { selectedTabs = append(selectedTabs, owner+tab) })
	}
	setTab := callbacks[0]
	runtime, err := LoadDir(dir, Options{
		SlotContent: ownerSlotContent("owner"), SyncHostCalls: true,
		Host: HostServices{HostCall: func(method string, payload any) (any, error) {
			if method != "props.actions.setTab" || payload != `["installed"]` {
				t.Fatalf("unexpected owner action: %s %v", method, payload)
			}
			setTab("installed")
			return nil, nil
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()

	// The compiler's structure fixture registers two shell.overlay
	// contributions: structure-toast on comp6 and structure-root on comp7. One
	// slot name seats both, in registration order; neither replaces the other.
	want := []SlotDecl{
		{Name: "settings.general.item", Component: "comp1", ID: "structure-main"},
		{Name: "shell.overlay", Component: "comp6", ID: "structure-toast"},
		{Name: "shell.overlay", Component: "comp7", ID: "structure-root"},
	}
	if got := runtime.effectiveSlots(); !reflect.DeepEqual(got, want) {
		t.Fatalf("apply registered %+v, want %+v", got, want)
	}
	if got := runtime.SlotNames(); !reflect.DeepEqual(got, []string{"settings.general.item", "shell.overlay"}) {
		t.Fatalf("SlotNames lists one name per seat = %q", got)
	}
	// The fixture's IR declarations and its apply replay register the same
	// (name, component) pairs, so each seat folds one duplicate and records an
	// informational note instead of a Problem.
	notes := runtime.SlotSeatNotes()
	if len(notes) != len(want) {
		t.Fatalf("seating info = %q, want one folded-duplicate note per seat", notes)
	}
	for _, note := range notes {
		if !strings.Contains(note, "duplicate registration") {
			t.Fatalf("seating info %q is not a duplicate registration note", note)
		}
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("load problems: %+v", problems)
	}

	props := map[string]any{
		"title":   "按结构",
		"actions": map[string]any{"setTab": setTab, "clear": func() {}},
		"__hooks": map[string]any{
			"projection": map[string]any{
				"plan": map[string]any{"mode": "list", "rows": []any{"row-a", "row-b"}},
			},
		},
	}
	show := true
	view := ui.NewTesterWith(func(c *ui.Context) {
		if show {
			runtime.RenderSlot(c, "settings.general.item", props)
		}
	}, 900, 700, ui.TesterOptions{Dark: true})
	if !reflect.DeepEqual(selectedTabs, []string{"first:installed"}) {
		t.Fatalf("stable native owner callback reran the compiled effect: %q", selectedTabs)
	}
	view.Frame()
	if !reflect.DeepEqual(selectedTabs, []string{"first:installed"}) {
		t.Fatalf("unchanged owner callback retriggered the effect: %q", selectedTabs)
	}
	setTab = callbacks[1]
	props["actions"].(map[string]any)["setTab"] = setTab
	view.Frame()
	if !reflect.DeepEqual(selectedTabs, []string{"first:installed", "replacement:installed"}) {
		t.Fatalf("same-code callback replacement lost its captured owner: %q", selectedTabs)
	}
	show = false
	view.Frame()
	show = true
	view.Frame()
	if !reflect.DeepEqual(selectedTabs, []string{"first:installed", "replacement:installed", "replacement:installed"}) {
		t.Fatalf("remounted owner callback did not run exactly once: %q", selectedTabs)
	}
	for _, wantText := range []string{
		"heading", "list", "first", "row-a", "row-b", "chip", "toggle", "open",
		// The two slot nodes inside the tree render the host's owner content,
		// with the props their spreads produced.
		"owner:structure.slot:slot", "owner:structure.alt:",
	} {
		if !view.HasText(wantText) {
			t.Fatalf("settings slot is missing %q: texts = %q", wantText, view.Texts())
		}
	}
	// A second native window renders the same slot/definition with a distinct
	// captured owner. Alternating windows must preserve each callable projection.
	secondProps := map[string]any{}
	for key, value := range props {
		secondProps[key] = value
	}
	secondProps["actions"] = map[string]any{"setTab": callbacks[2], "clear": func() {}}
	setTab = callbacks[2]
	secondView := ui.NewTesterWith(func(c *ui.Context) {
		runtime.RenderSlot(c, "settings.general.item", secondProps)
	}, 900, 700, ui.TesterOptions{Dark: true})
	wantTabs := []string{"first:installed", "replacement:installed", "replacement:installed", "second-window:installed"}
	if !reflect.DeepEqual(selectedTabs, wantTabs) {
		t.Fatalf("second window did not run its own effect once: %q", selectedTabs)
	}
	setTab = callbacks[1]
	view.Frame()
	setTab = callbacks[2]
	secondView.Frame()
	if !reflect.DeepEqual(selectedTabs, wantTabs) {
		t.Fatalf("alternating windows changed owner callable identity: %q", selectedTabs)
	}
	show = false
	view.Frame()
	secondView.Frame()
	if !reflect.DeepEqual(selectedTabs, wantTabs) {
		t.Fatalf("unmounting the first window retriggered the surviving owner: %q", selectedTabs)
	}
	show = true
	setTab = callbacks[1]
	view.Frame()
	wantTabs = append(wantTabs, "replacement:installed")
	if !reflect.DeepEqual(selectedTabs, wantTabs) {
		t.Fatalf("first window remount did not receive a fresh projection: %q", selectedTabs)
	}
	toast := ui.NewTesterWith(func(c *ui.Context) {
		runtime.RenderSlot(c, "shell.overlay", nil)
	}, 400, 400, ui.TesterOptions{Dark: true})
	// Both shell.overlay contributions render: comp6 is the toast surface and
	// comp7 is a slot node whose owner content fills the root seat.
	if !toast.HasText("toast") {
		t.Fatalf("the toast contribution did not render: texts = %q", toast.Texts())
	}
	if !toast.HasText("owner:structure.root:") {
		t.Fatalf("the root slot node did not render its owner content: texts = %q", toast.Texts())
	}
	// The fixture's Badge takes `icon={<IconCopyOutlineRegular />}` but never
	// renders it: a node-valued prop builds only when a primitive reads it, so
	// no artwork may be requested on its behalf.
	if missing := runtime.MissingIcons(); len(missing) != 0 {
		t.Fatalf("an unread node prop materialized its artwork: missing icons = %v", missing)
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-structure-apply.png")
		writeScreenshot(t, toast, "runtime-structure-toast.png")
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("render problems: %+v", problems)
	}
}

// TestReloadReplaysApply checks the reload path: a plugin update runs the new
// document's apply and replaces the seated slot list.
func TestReloadReplaysApply(t *testing.T) {
	dir := t.TempDir()
	document := `{
	  "version": 0,
	  "plugin": {"name": "@mygo-fixture/reload-apply", "entry": "logic.js", "root": "r0"},
	  "components": {
	    "comp0": {"render": "r1", "hooks": []},
	    "comp1": {"render": "r2", "hooks": []}
	  },
	  "nodes": {
	    "r0": {"kind": "text", "value": "root"},
	    "r1": {"kind": "text", "value": "one"},
	    "r2": {"kind": "text", "value": "two"}
	  },
	  "slots": [{"name": "settings.general.item", "component": "comp0"}]
	}`
	logicOne := `(function () { globalThis.__np = { apply: function (ctx) {
	  ctx.slots.register({name: 'settings.general.item', title: 'A'}, 'comp0');
	} }; })();`
	logicTwo := `(function () { globalThis.__np = { apply: function (ctx) {
	  ctx.slots.register({name: 'settings.general.item', title: 'B'}, 'comp0');
	  ctx.slots.register({name: 'shell.overlay'}, 'comp1');
	} }; })();`
	write := func(logic string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, IRFileName), []byte(document), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, LogicFileName), []byte(logic), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(logicOne)
	runtime, err := LoadDir(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	if got := runtime.SlotNames(); !reflect.DeepEqual(got, []string{"settings.general.item"}) {
		t.Fatalf("first load slots = %q", got)
	}
	write(logicTwo)
	if err := runtime.Reload(dir); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := runtime.SlotNames(); !reflect.DeepEqual(got, []string{"settings.general.item", "shell.overlay"}) {
		t.Fatalf("reload did not replay apply: slots = %q", got)
	}
	if got := runtime.Slots()[0].DeclaredTitle; got != "B" {
		t.Fatalf("reload kept the old apply title %q", got)
	}
}

const nestedHooksDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/hand-child-hooks", "entry": "logic.js", "root": "r0"},
  "components": {
    "comp0": {"render": "r1", "hooks": []},
    "comp1": {"render": "r2", "hooks": []}
  },
  "nodes": {
    "r0": {"kind": "text", "value": "root"},
    "r1": {"kind": "component", "ref": "comp1"},
    "r2": {"kind": "text", "expr": "e0"}
  },
  "slots": [{"name": "settings.general.item", "component": "comp0"}]
}`

// TestInjectHooksReachNestedComponents checks that owner hook snapshots travel
// with the plugin, not just the slot component: a child component that reads
// ctx.props.__hooks sees the render site's map.
func TestInjectHooksReachNestedComponents(t *testing.T) {
	logic := `(function () { globalThis.__np = {
	  e0: function (ctx) {
	    var plan = (ctx.props.__hooks && ctx.props.__hooks.projection)['plan'];
	    return 'child=' + plan;
	  }
	}; })();`
	runtime := loadApplyFixture(t, nestedHooksDocument, logic)
	props := map[string]any{
		"__hooks": map[string]any{"projection": map[string]any{"plan": "deep-plan"}},
	}
	view := ui.NewTester(func(c *ui.Context) {
		runtime.RenderSlot(c, "settings.general.item", props)
	}, 400, 200)
	if !view.HasText("child=deep-plan") {
		t.Fatalf("nested component lost ctx.props.__hooks: texts = %q", view.Texts())
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("render problems: %+v", problems)
	}
}

// TestEnginesReplayApply runs the same apply module through goja and, when node
// is installed, the sidecar: both must return the same registrations and both
// must hand __hooks to an ordinary expression through ctx.props.
func TestEnginesReplayApply(t *testing.T) {
	source := []byte(`(function () {
	  globalThis.__np = {
	    apply: function (ctx) {
	      ctx.slots.register({name: 'settings.general.item', id: 'main', title: 'Main', order: 3}, 'comp0');
	      ctx.slots.register({name: 'shell.overlay'}, 'comp1');
	    },
	    e1: function (ctx) {
	      var plan = (ctx.props.__hooks && ctx.props.__hooks.projection)['plan'];
	      return plan === undefined ? 'no-plan' : plan;
	    },
	    e2: function (ctx) {
	      // Function-selector form: the snapshot is the value under the hook
	      // name, not a selector map.
	      var chat = ctx.props.__hooks.chat;
	      return chat.messages.length + ':' + chat.messages[0];
	    }
	  };
	})();`)
	want := []SlotDecl{
		{Name: "settings.general.item", Component: "comp0", ID: "main", Title: "Main", Order: 3},
		{Name: "shell.overlay", Component: "comp1"},
	}
	hosts := []LogicHost{NewGojaHost(GojaOptions{Timeout: 10 * time.Second})}
	if _, err := exec.LookPath("node"); err == nil {
		hosts = append(hosts, NewNodeHost(NodeOptions{Timeout: 10 * time.Second}))
	}
	for _, host := range hosts {
		host := host
		t.Run(host.Name(), func(t *testing.T) {
			if err := host.Start(source, newFakeAPI()); err != nil {
				t.Fatalf("start: %v", err)
			}
			defer func() { _ = host.Close() }()
			applier, ok := host.(SlotApplier)
			if !ok {
				t.Fatalf("%s does not implement SlotApplier", host.Name())
			}
			got, err := applier.Apply()
			if err != nil {
				t.Fatalf("apply: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("apply = %+v, want %+v", got, want)
			}
			props := map[string]any{
				"__hooks": map[string]any{"projection": map[string]any{"plan": "plan-z"}},
			}
			value, err := host.Call("e1", Call{Component: "comp0", Props: props})
			if err != nil {
				t.Fatalf("e1: %v", err)
			}
			if value != "plan-z" {
				t.Fatalf("ctx.props.__hooks reached logic as %#v, want plan-z", value)
			}
			// A function-selector hook gets one snapshot under its name.
			snapshotProps := map[string]any{
				"__hooks": map[string]any{"chat": map[string]any{"messages": []any{"m1", "m2"}}},
			}
			value, err = host.Call("e2", Call{Component: "comp0", Props: snapshotProps})
			if err != nil {
				t.Fatalf("e2: %v", err)
			}
			if value != "2:m1" {
				t.Fatalf("single-snapshot hook reached logic as %#v, want 2:m1", value)
			}
		})
	}
}

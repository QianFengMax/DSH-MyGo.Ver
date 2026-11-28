package nativeplugin

import (
	"dsh-mygo/internal/ui/commandui"
	"strings"
	"testing"
)

// command_copy_test.go covers the command copy contract: the official
// ctx.commandUi reads label()/description()/available() on every candidate pass
// (internal/commandui/commandui.go:229-271 mirrors that), so a locale switch and
// a session switch reach the next menu open without re-registration. The apply
// replay hands this runtime functions, not strings, and the runtime re-evaluates
// them per pass through the engine (command_wiring.go).

// commandCopyDocument is a plugin with no visual surface; its apply body
// registers one dictionary and one command whose copy is dictionary-backed.
const commandCopyDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/command-copy", "entry": "logic.js", "root": "r0"},
	"components": {"c0": {"render": "r0", "hooks": []}},
	"nodes": {"r0": {"kind": "text", "value": "root"}}
}`

const commandCopyLogic = `(function () {
	globalThis.__np = {
		apply: function (ctx) {
			ctx.locale.register('cmd', {
				zh: {label: '压缩', description: '压缩视图'},
				en: {label: 'Compact', description: 'Shrink the view'}
			});
			ctx.commandUi.register({
				name: 'compact',
				label: function () { return ctx.locale.t('cmd', 'label'); },
				description: function () { return ctx.locale.t('cmd', 'description'); },
				available: function (session) {
					return session !== null && session.sessionId === 'session-one';
				}
			});
			return [];
		}
	};
})();`

// commandCopyCandidates indexes one candidate pass by command name.
func commandCopyCandidates(t *testing.T, runtime *Runtime) map[string]string {
	t.Helper()
	candidates, err := runtime.Commands()
	if err != nil {
		t.Fatalf("commands: %v", err)
	}
	labels := make(map[string]string, len(candidates))
	for _, candidate := range candidates {
		labels[candidate.Name] = candidate.Label + "|" + candidate.Description
	}
	return labels
}

// TestCommandCopyFollowsLocale pins the language switch: the same registration
// yields the active language's label and description on the next candidate pass.
func TestCommandCopyFollowsLocale(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, commandCopyLogic, Options{
		Host:    HostServices{Locale: "zh"},
		Session: testSession("session-one"),
	})
	if got := commandCopyCandidates(t, runtime)["compact"]; got != "压缩|压缩视图" {
		t.Fatalf("initial copy = %q, want the zh dictionary", got)
	}
	runtime.locale.SetLanguage("en")
	if got := commandCopyCandidates(t, runtime)["compact"]; got != "Compact|Shrink the view" {
		t.Fatalf("copy after the language switch = %q, want the en dictionary", got)
	}
	// The limitation note only covers document commands, which freeze their copy
	// at compile time; this plugin resolves per pass and has nothing to report.
	if note := runtime.CommandNote(); note != "" {
		t.Fatalf("CommandNote = %q, want none for a live contribution", note)
	}
}

// TestCommandAvailabilityFollowsSession pins the availability half: the function
// is re-evaluated per pass against the bound session, so the row disappears once
// the binding changes.
func TestCommandAvailabilityFollowsSession(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, commandCopyLogic, Options{
		Host:    HostServices{Locale: "zh"},
		Session: testSession("session-one"),
	})
	if _, ok := commandCopyCandidates(t, runtime)["compact"]; !ok {
		t.Fatal("the command is not available against its own session")
	}
	runtime.SetSession("session-two")
	if label, ok := commandCopyCandidates(t, runtime)["compact"]; ok {
		t.Fatalf("availability was not re-read after the session switch: %q", label)
	}
	runtime.SetSession("session-one")
	if _, ok := commandCopyCandidates(t, runtime)["compact"]; !ok {
		t.Fatal("availability did not recover when the session was rebound")
	}
}

// TestCommandStaticCopyReportsItsLimitation pins the documented gap: a document
// `commands[]` entry carries compile-time copy, and CommandNote says so.
func TestCommandStaticCopyReportsItsLimitation(t *testing.T) {
	document := `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/command-static", "entry": "logic.js", "root": "r0"},
		"components": {"c0": {"render": "r0", "hooks": []}},
		"nodes": {"r0": {"kind": "text", "value": "root"}},
		"commands": [{"name": "static", "label": "Static", "description": "from the document"}]
	}`
	runtime, err := LoadDocument([]byte(document), []byte(emptyLogic), Options{})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	if got := commandCopyCandidates(t, runtime)["static"]; got != "Static|from the document" {
		t.Fatalf("static copy = %q", got)
	}
	note := runtime.CommandNote()
	if !strings.Contains(note, "commands[]") || !strings.Contains(note, "compile time") {
		t.Fatalf("CommandNote = %q, want the static-copy limitation", note)
	}
}

func TestCommandActionRunsNativeGojaCallback(t *testing.T) {
	document := commandCopyDocument
	logic := "(function () { globalThis.__np = { apply: function (ctx) { ctx.commandUi.register({name: 'run-now', label: 'Run now', ui: {kind: 'action', run: function (session) { ctx.log('action:' + session.sessionId); }}}); return []; }}; })();"
	runtime := newHandRuntime(t, document, logic, Options{Session: testSession("session-action")})
	candidates, err := runtime.Commands()
	if err != nil {
		t.Fatal(err)
	}
	var found *commandui.Candidate
	for index := range candidates {
		if candidates[index].Name == "run-now" {
			found = &candidates[index]
			break
		}
	}
	if found == nil || found.UI.Action == nil {
		t.Fatalf("action candidate = %+v", found)
	}
	found.UI.Action.Run(runtime.commandSession())
	logs := refLogs(runtime)
	seen := false
	for _, line := range logs {
		if line == "action:session-action" {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("action log = %v", logs)
	}
}

package dsh

import (
	"os"
	"strings"
	"testing"
)

// The bridge routes conversation interactions through the generic `call` op,
// so the method allowlist and the wire parameter names are the contract between
// the shell's Call invocations and the Node adapter. These are exactly the
// official descriptor wire names (commands/execute resolves its Agent from the
// `agentId` lookup, and every feedback method takes one request object).
func TestConversationRoutesMatchOfficialWireNames(t *testing.T) {
	source, err := os.ReadFile("administration.mjs")
	if err != nil {
		t.Fatalf("read administration.mjs: %v", err)
	}
	for _, want := range []string{
		`"commands/list": ["agentId"]`,
		`"commands/execute": ["agentId", "line", "submittedAttachments"]`,
		`"sessionFeedback/record": ["request"]`,
		`"messageFeedback/list": ["request"]`,
		`"messageFeedback/put": ["request"]`,
		`"messageFeedback/delete": ["request"]`,
	} {
		if !strings.Contains(string(source), want) {
			t.Fatalf("administration.mjs is missing the route %s", want)
		}
	}
	// Every one of them is a Session-scoped operation, so the bridge must assert
	// the Session belongs to this runtime before dispatching it.
	for _, want := range []string{
		`endpoint === "commands/list"`,
		`endpoint === "commands/execute"`,
		`endpoint === "sessionFeedback/record"`,
		`endpoint.startsWith("messageFeedback/")`,
	} {
		if !strings.Contains(string(source), want) {
			t.Fatalf("administration.mjs does not gate %s on its Session", want)
		}
	}
	// The Session-level record writes through the official live-Session service,
	// so the adapter resolves the Agent first (the Web client's open Session is
	// already live; this adapter's is not).
	if !strings.Contains(string(source), `case "sessionFeedback/record": {`) ||
		!strings.Contains(string(source), `await root.sessionController.resolveAgent(sessionId)`) {
		t.Fatal("administration.mjs does not resolve the Session before recording feedback")
	}
}

// Message feedback is a web-app bundle row, not a base-bundle row, so the
// native project runtime mounts the official service itself and never in the
// administration tree. An installed runtime without the package keeps booting.
func TestMessageFeedbackMountsOnlyInProjectRuntime(t *testing.T) {
	source, err := os.ReadFile("bridge.mjs")
	if err != nil {
		t.Fatalf("read bridge.mjs: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		`if (administration || root.get("messageFeedback")) return;`,
		`if (!existsSync(runtimePackage("dsh-message-feedback"))) return;`,
		`await root.plugin(MessageFeedback, { maxNoteBytes: 8192 });`,
		"await mountMessageFeedback();",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("bridge.mjs is missing %q", want)
		}
	}
	// The mount sits inside the project-runtime branch, after boot and before
	// the ready frame.
	projectBranch := strings.Index(text, "if (!administration) {\n  await mountMessageFeedback();")
	if projectBranch < 0 {
		t.Fatal("the message-feedback mount is not in the project runtime branch")
	}
	if ready := strings.Index(text, "emit({ kind: \"ready\""); ready < 0 || ready < projectBranch {
		t.Fatal("the message-feedback mount does not run before the ready frame")
	}
}

// The background-jobs, workspace-changes, and present-tool sources are Web app
// rows, not base-bundle rows. The native project runtime probes each installed
// package and mounts the official plugin before the ready frame; an installed
// runtime without one keeps booting and the UI reports that exact gap.
func TestRuntimeDataMountsProbeInstalledPackages(t *testing.T) {
	source, err := os.ReadFile("bridge.mjs")
	if err != nil {
		t.Fatalf("read bridge.mjs: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		`if (!existsSync(runtimePackage("dsh-api-job-controller"))) return;`,
		`await root.plugin(JobController);`,
		`if (!existsSync(runtimePackage("dsh-workspace-changes"))) return;`,
		`await root.plugin(workspaceChanges, { maxFiles: 500 });`,
		`if (!existsSync(runtimePackage("dsh-tool-present"))) return;`,
		`await root.plugin(present, { maxFiles: 8 });`,
		"await mountJobController();",
		"await mountWorkspaceChanges();",
		"await mountPresentTool();",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("bridge.mjs is missing %q", want)
		}
	}
	projectBranch := strings.Index(text, "if (!administration) {")
	ready := strings.Index(text, "emit({ kind: \"ready\"")
	if projectBranch < 0 || ready < 0 || ready < projectBranch {
		t.Fatal("the runtime-data mounts do not run inside the project runtime branch before ready")
	}
}

// The runtime-data routes use the official Remote wire names and named
// parameters: `job/list`, `job/kill`, and `job/follow` take one request object;
// `workspaceChanges/summary` and `workspaceChanges/diff` take the service's
// positional arguments. The streams are opened as bounded snapshots.
func TestRuntimeDataRoutesMatchOfficialWireNames(t *testing.T) {
	source, err := os.ReadFile("administration.mjs")
	if err != nil {
		t.Fatalf("read administration.mjs: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		`"job/list": ["request"]`,
		`"job/kill": ["request"]`,
		`"job/follow": ["request"]`,
		`"workspaceChanges/summary": ["sessionId", "seq"]`,
		`"workspaceChanges/diff": ["sessionId", "seq", "index"]`,
		`endpoint === "job/list"`,
		`endpoint === "job/kill"`,
		`endpoint === "job/follow"`,
		`endpoint.startsWith("workspaceChanges/")`,
		`return firstStreamFrame("job", "list", args, 5_000)`,
		`return boundedJobFollow(args)`,
		`root.typertGateway.stream({ namespace: "job", method: "follow", args, peer, signal })`,
		`changes.summary(args.sessionId, args.seq)`,
		`changes.diff(args.sessionId, args.seq, args.index, lifetime.signal)`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("administration.mjs is missing %q", want)
		}
	}
}

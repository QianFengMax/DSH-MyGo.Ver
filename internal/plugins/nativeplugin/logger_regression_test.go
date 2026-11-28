package nativeplugin

import (
	"embed"
	"encoding/json"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

//go:embed testdata/public7-logger
var loggerTestdata embed.FS

const loggerDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/public7-logger", "entry": "logic.js", "root": "r0"},
  "components": {"c0": {"render": "r0", "hooks": []}},
  "nodes": {"r0": {"kind": "text", "value": "logger fixture"}}
}`

// Read the exact public calls from the frozen upstream consumers; no logger shim
// or substitute sink is installed in either native context.
func loggerConsumerSource(t *testing.T, path, statement string) string {
	t.Helper()
	fixture := filepath.ToSlash(filepath.Join("testdata/public7-logger", path))
	data, err := loggerTestdata.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(data), statement)
	if start < 0 {
		t.Fatalf("original public call missing from %s: %s", path, statement)
	}
	return string(data[start : start+len(statement)])
}

func loggerMessages(t *testing.T, runtime *Runtime) []string {
	t.Helper()
	var messages []string
	for _, problem := range runtime.Problems() {
		if problem.Code != "plugin_log" {
			t.Fatalf("unexpected native runtime problem: %+v", problem)
		}
		messages = append(messages, problem.Message)
	}
	return messages
}

func loggerStatements(t *testing.T) string {
	t.Helper()
	errorCall := loggerConsumerSource(t, "client/hmr/src/client/index.ts", "ctx.logger.error(error)")
	warningCall := loggerConsumerSource(t, "client/ui-trajectory/src/client/index.ts", "ctx.logger.warn('live tool result unavailable: %s', error)")
	return "var error = new Error('连接已断开'); error.stack = 'Error: 连接已断开\\n    at actual-consumer:93:7';" + errorCall + ";" + warningCall + ";"
}

func TestLoggerOriginalApplyCalls(t *testing.T) {
	runtime := loadApplyFixture(t, loggerDocument, "globalThis.__np={apply:function(ctx){"+loggerStatements(t)+"}};")
	want := []string{"[error] Error: 连接已断开\n    at actual-consumer:93:7", "[warn] live tool result unavailable: Error: 连接已断开"}
	if got := loggerMessages(t, runtime); !reflect.DeepEqual(got, want) {
		t.Fatalf("apply public logger output = %q, want %q", got, want)
	}
	t.Logf("original apply calls -> existing native plugin_log: %q", want)
}

func TestLoggerOriginalRuntimeCallsReachNativeUI(t *testing.T) {
	runtime := loadApplyFixture(t, loggerDocument, "globalThis.__np={report:function(ctx){"+loggerStatements(t)+"}};")
	if _, err := runtime.logic.Call("report", Call{}); err != nil {
		t.Fatalf("original runtime public call: %v", err)
	}
	messages := loggerMessages(t, runtime)
	want := []string{"[error] Error: 连接已断开\n    at actual-consumer:93:7", "[warn] live tool result unavailable: Error: 连接已断开"}
	if !reflect.DeepEqual(messages, want) {
		t.Fatalf("runtime public logger output = %q, want %q", messages, want)
	}
	view := ui.NewTester(func(c *ui.Context) { runtime.renderProblems(c) }, 900, 240)
	for _, message := range messages {
		if !view.HasText(message) {
			t.Fatalf("existing native banner omitted %q: texts=%q", message, view.Texts())
		}
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "native-logger-banner.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, view.Image()); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("original runtime calls -> existing native banner text: %q", view.Texts())
}

func TestLoggerMatchesInstalledSDK(t *testing.T) {
	sdk := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if sdk == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise the installed SDK")
	}
	scratch := t.TempDir()
	oracleScript, err := loggerTestdata.ReadFile("testdata/public7-logger/sdk-oracle.mjs")
	if err != nil {
		t.Fatal(err)
	}
	data, err := loggerTestdata.ReadFile("testdata/public7-logger/logger-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	casesPath := filepath.Join(scratch, "logger-cases.json")
	oraclePath := filepath.Join(scratch, "sdk-oracle.mjs")
	if err := os.WriteFile(casesPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oraclePath, oracleScript, 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("node", oraclePath, sdk, casesPath).CombinedOutput()
	if err != nil {
		t.Fatalf("installed Cordis logger oracle: %v\n%s", err, output)
	}
	var oracle []struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(output, &oracle); err != nil {
		t.Fatalf("oracle JSON: %v\n%s", err, output)
	}
	var cases []struct {
		ID     string `json:"id"`
		Method string `json:"method"`
		Args   string `json:"args"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var logic strings.Builder
	logic.WriteString("globalThis.__np={report:function(ctx){")
	for _, test := range cases {
		logic.WriteString("ctx.logger." + test.Method + ".apply(null," + test.Args + ");")
	}
	logic.WriteString("}};")
	runtime := loadApplyFixture(t, loggerDocument, logic.String())
	if _, err := runtime.logic.Call("report", Call{}); err != nil {
		t.Fatal(err)
	}
	want := make([]string, 0, len(oracle))
	for _, record := range oracle {
		want = append(want, "["+record.Type+"] "+record.Message)
		t.Logf("installed SDK %s [%s]: %q", record.ID, record.Type, record.Message)
	}
	if got := loggerMessages(t, runtime); !reflect.DeepEqual(got, want) {
		t.Fatalf("native logger differs from installed Cordis:\ngot %q\nwant %q", got, want)
	}
	if err := os.WriteFile(filepath.Join(scratch, "sdk-oracle.json"), append(output, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoggerCleanupAndUnload(t *testing.T) {
	logic := `globalThis.savedLogger = null;
	globalThis.__np = {
	  apply: function(ctx) {
	    savedLogger = ctx.logger;
	    ctx.effect(function() { return function() { ctx.logger.warn('cleanup %s', 'once'); }; });
	  },
	  report: function(ctx) { ctx.logger.info('live %s', 'before-close'); }
	};`
	runtime := loadApplyFixture(t, loggerDocument, logic)
	host := runtime.logic.(*gojaHost)
	vm := host.vm
	if _, err := host.Call("report", Call{}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("logger cleanup on existing VM lane: %v", err)
	}
	want := []string{"[info] live before-close", "[warn] cleanup once"}
	if got := loggerMessages(t, runtime); !reflect.DeepEqual(got, want) {
		t.Fatalf("unload messages = %q, want %q", got, want)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := host.Call("report", Call{}); err == nil {
		t.Fatal("unloaded host accepted a logic call")
	}
	// Existing host APIs have stopped; retaining a JS method must not resurrect its sink.
	host.mu.Lock()
	_, staleErr := vm.RunString("savedLogger.error('late log')")
	host.mu.Unlock()
	if staleErr == nil || !strings.Contains(staleErr.Error(), "logger belongs to a closed runtime") {
		t.Fatalf("stale logger did not reject after unload: %v", staleErr)
	}
	if got := loggerMessages(t, runtime); !reflect.DeepEqual(got, want) {
		t.Fatalf("late call changed old sink: %q", got)
	}
	fresh := loadApplyFixture(t, loggerDocument, "globalThis.__np={apply:function(ctx){ctx.logger.info('fresh instance')}};")
	if got := loggerMessages(t, fresh); !reflect.DeepEqual(got, []string{"[info] fresh instance"}) {
		t.Fatalf("fresh instance inherited logger state: %q", got)
	}
	t.Logf("close: cleanup once; closed host and retained method reject; fresh runtime has independent native sink")
}

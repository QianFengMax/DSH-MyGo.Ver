package nativeplugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func uiSessionContractPaths(t *testing.T) (root, compiler, fixture string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	compiler = filepath.Join(root, "tools", "native-plugin-compiler", "dist", "cli.js")
	fixture = filepath.Join(root, "tests", "native-plugin", "fixtures", "ui-session-keyed-contract")
	if candidate := os.Getenv("MYGO_UI_SESSION_AUDIT_DIR"); candidate != "" {
		compiler = filepath.Join(candidate, "compiler-dist", "cli.cjs")
		fixture = filepath.Join(candidate, "keyed-fixture")
	}
	return root, compiler, fixture
}
func uiSessionCompileContract(t *testing.T) string {
	t.Helper()
	root, compiler, fixture := uiSessionContractPaths(t)
	output := t.TempDir()
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules")+string(os.PathListSeparator)+filepath.Join(root, ".research", "upstream", "dsh-full", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formal compiler: %v: %s", err, log)
	}
	return output
}
func officialUiSessionSidebarProgram(t *testing.T) string {
	t.Helper()
	root, _, _ := uiSessionContractPaths(t)
	if candidate := os.Getenv("MYGO_UI_SESSION_AUDIT_DIR"); candidate != "" {
		bundle, err := os.ReadFile(filepath.Join(candidate, "official-sidebar-views.js"))
		if err != nil {
			t.Fatal(err)
		}
		return string(bundle)
	}
	resolver := `const{createRequire}=require('node:module');const r=createRequire(process.argv[1]);const q=createRequire(r.resolve('esbuild/package.json'));const name=process.platform==='win32'?'@esbuild/win32-'+process.arch+'/esbuild.exe':'@esbuild/'+process.platform+'-'+process.arch+'/bin/esbuild';console.log(q.resolve(name));`
	resolved, err := exec.Command("node", "-e", resolver, filepath.Join(root, "tools", "native-plugin-compiler", "package.json")).CombinedOutput()
	if err != nil {
		t.Fatalf("resolve native compiler: %v: %s", err, resolved)
	}
	upstream := filepath.Join(root, ".research", "upstream", "dsh-full")
	output := filepath.Join(t.TempDir(), "sidebar-views.js")
	command := exec.Command(strings.TrimSpace(string(resolved)), filepath.Join(upstream, "packages", "client", "ui-sidebar-right", "src", "client", "session-views.ts"), "--bundle", "--platform=browser", "--format=iife", "--global-name=__officialSidebarViews", "--target=es2020", "--alias:@deepseek-ai/dsh-client-store="+filepath.ToSlash(filepath.Join(upstream, "packages", "client", "store", "src", "index.ts")), "--define:process.env.NODE_ENV="+strconv.Quote("test"), "--outfile="+output)
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("bundle actual official sidebar and store: %v: %s", err, log)
	}
	bundle, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	return string(bundle)
}

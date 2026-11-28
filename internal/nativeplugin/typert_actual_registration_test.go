package nativeplugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypertInstalledOriginalRegistrationOwnsNativeScopes(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise the installed SDK")
	}
	raw, err := os.ReadFile(filepath.Join(root, "node_modules/@deepseek-ai/dsh-api-session-controller/lib/client.js"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	selectSource := func(start, end string) string {
		a := strings.Index(source, start)
		if a < 0 {
			t.Fatalf("original source start missing: %s", start)
		}
		b := strings.Index(source[a:], end)
		if b < 0 {
			t.Fatalf("original source end missing: %s", end)
		}
		return source[a : a+b]
	}
	owned := selectSource("const TYPERT_OWNED_VALUE =", "//#endregion")
	registration := selectSource(`ctx.typert.contexts.registerClient("agent",`, "ctx.effect(() => async () =>")
	catalog := &fakeSessionsCatalog{}
	runtime := newHandRuntime(t, commandCopyDocument, owned+"globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;const sessions=ctx.sessions;"+registration+"}}", Options{Host: HostServices{Sessions: catalog}})
	if p := runtime.Problems(); len(p) != 0 {
		t.Fatal(p)
	}
	host := runtime.logic.(*gojaHost)
	if !commandMenuJS(t, host, "(function(){var adapter=ctx.typert.contexts.getClient('agent'),a=adapter.resolve('original-a'),b=adapter.resolve('original-b');var ok=a[TYPERT_OWNED_VALUE]&&b[TYPERT_OWNED_VALUE]&&adapter.identity(a.value)==='original-a'&&adapter.identity(b.value)==='original-b';var old=a.value;a[Symbol.dispose]();a[Symbol.dispose]();ok=ok&&adapter.identity(old)===undefined&&adapter.identity(b.value)==='original-b';b[Symbol.dispose]();return ok})()").ToBoolean() {
		t.Fatal("unchanged installed registration failed native owned identity/disposal")
	}
	if catalog.retained != catalog.released {
		t.Fatalf("original owned resolver leaked: retained=%d released=%d", catalog.retained, catalog.released)
	}
	t.Log("unchanged installed registerClient block + typertOwnedValue execute over native session ownership")
}

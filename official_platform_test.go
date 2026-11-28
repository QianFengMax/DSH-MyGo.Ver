package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestPlatformNavigationStaysOnItsExactOrigin(t *testing.T) {
	for _, tc := range []struct {
		target  string
		allowed bool
	}{
		{"https://platform.example/usage?dist=native", true}, {"https://PLATFORM.example:443/top_up", true},
		{"https://platform.example.evil/usage", false}, {"https://child.platform.example/usage", false},
		{"https://platform.example:444/usage", false}, {"http://platform.example/usage", false},
		{"https://user:password@platform.example/usage", false}, {"javascript:alert(1)", false},
		{"file:///platform.example", false}, {"about:blank", false},
	} {
		if got := platformSameOrigin(tc.target, "https://platform.example"); got != tc.allowed {
			t.Errorf("navigation %q allowed=%v, want %v", tc.target, got, tc.allowed)
		}
	}
}

func TestPlatformStorageSeparatesAccountsAndUnknownIdentity(t *testing.T) {
	alice, bob := "alice", "bob"
	first := platformSessionName("https://platform.example", &alice)
	if first == "" || first != platformSessionName("https://platform.example", &alice) {
		t.Fatal("known account storage must reopen the same isolated session")
	}
	if first == platformSessionName("https://platform.example", &bob) || first == platformSessionName("https://other.example", &alice) {
		t.Fatal("accounts and issuers share platform storage")
	}
	if platformSessionName("https://platform.example", nil) != "" {
		t.Fatal("unknown identity must use disposable storage")
	}
	if strings.Contains(first, alice) || strings.Contains(first, "platform.example") {
		t.Fatal("browser storage name exposes account identity")
	}
}

func TestPlatformSessionUsesDisposableStorageUntilIdentityIsKnown(t *testing.T) {
	const origin = "https://platform.example"
	unknown := newPlatformSession(origin, nil)
	if !unknown.IsEphemeral() || unknown.Name() != "" {
		t.Fatal("unknown identity must create a disposable session")
	}
	if unknown == newPlatformSession(origin, nil) {
		t.Fatal("unknown identity reused another document's session")
	}
	alice, bob := "alice", "bob"
	known := newPlatformSession(origin, &alice)
	if known.IsEphemeral() || known.Name() == "" || known != newPlatformSession(origin, &alice) {
		t.Fatal("known identity must reopen its persistent isolated session")
	}
	if known == unknown || known == newPlatformSession(origin, &bob) || known == newPlatformSession("https://other.example", &alice) {
		t.Fatal("platform sessions must separate unknown identities, accounts and issuers")
	}
}

func TestPlatformPreloadExposesCredentialsOnlyToCurrentMainDocument(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required to execute the production preload")
	}
	preload := platformPreload("https://platform.example", "fixture-token", "zh_CN")
	code := "import assert from 'node:assert/strict';import vm from 'node:vm';const preload=" + quoteJavaScript(preload) + ";" + "function document(origin,child=false){const handlers={};const w={addEventListener:(name,fn)=>handlers[name]=fn};w.top=child?{}:w;const location={origin};vm.runInNewContext(preload,{window:w,location,console});return {w,location,handlers}}\nconst main=document('https://platform.example');assert.equal(main.w.dsh.getAuthToken(),'fixture-token');assert.equal(main.w.dsh.protocolVersion,1);assert.equal(main.w.dsh.displayMode,'embedded');assert.equal(main.w.dsh.getLocale(),'zh_CN');assert.ok(Object.isFrozen(main.w.dsh));let heard=[];const stop=main.w.dsh.onLocaleChange(locale=>heard.push(locale));main.handlers['dsh-platform-locale']({detail:'en_US'});assert.equal(main.w.dsh.getLocale(),'en_US');assert.deepEqual(heard,['en_US']);stop();main.handlers['dsh-platform-locale']({detail:'zh_CN'});assert.deepEqual(heard,['en_US']);assert.equal(document('https://other.example').w.dsh,undefined);assert.equal(document('https://platform.example',true).w.dsh,undefined);main.location.origin='https://other.example';assert.throws(()=>main.w.dsh.getAuthToken(),/unavailable/);"
	command := exec.Command(node, "--input-type=module")
	command.Stdin = strings.NewReader(code)
	if output, runErr := command.CombinedOutput(); runErr != nil {
		t.Fatalf("production platform preload failed: %v\n%s", runErr, output)
	}
}

func quoteJavaScript(value string) string { encoded, _ := json.Marshal(value); return string(encoded) }

func TestPlatformNavigationDismissesSettingsShell(t *testing.T) {
	a := &desktop{
		panel:    "settings",
		settings: settingsState{dialogOpen: true, dialogActive: true, openedPanel: "plugin-inventory"},
	}
	a.leaveSettingsForPlatform()
	if a.panel != "" || a.settings.dialogOpen || a.settings.dialogActive || a.settings.openedPanel != "" {
		t.Fatalf("Platform destination retained the settings shell: panel=%q settings=%+v", a.panel, a.settings)
	}
}

func TestPlatformNavigationFromOutsideSettingsKeepsCurrentPanel(t *testing.T) {
	a := &desktop{panel: "schedule"}
	a.leaveSettingsForPlatform()
	if a.panel != "schedule" {
		t.Fatalf("non-settings panel changed during Platform navigation: %q", a.panel)
	}
}

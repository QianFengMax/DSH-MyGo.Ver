package sidebarfiles

import "testing"

func TestNormalizeRulePath(t *testing.T) {
	cases := []struct {
		input  string
		path   string
		reason InvalidReason
	}{
		{"node_modules", "node_modules", InvalidNone},
		{" dist ", "dist", InvalidNone},
		{`src\gen`, "src/gen", InvalidNone},
		{"./dist", "dist", InvalidNone},
		{"a//b", "a/b", InvalidNone},
		{"dist/", "dist", InvalidNone},
		{"  ./  dist/ ", "dist", InvalidNone},
		{"System Volume Information", "System Volume Information", InvalidNone},
		{"$RECYCLE.BIN", "$RECYCLE.BIN", InvalidNone},
		{".DS_Store", ".DS_Store", InvalidNone},
		{"", "", InvalidEmpty},
		{"   ", "", InvalidEmpty},
		{"./", "", InvalidEmpty},
		{"/abs", "", InvalidAbsolute},
		{"~", "", InvalidAbsolute},
		{`C:\x`, "", InvalidAbsolute},
		{"C:x", "", InvalidAbsolute},
		{"//server/share", "", InvalidAbsolute},
		{"a/../b", "", InvalidParent},
		{"a/./b", "", InvalidParent},
		{"..", "", InvalidParent},
		{"*.log", "", InvalidGlob},
		{"a[b]", "", InvalidGlob},
		{"a?b", "", InvalidGlob},
		{"a{b", "", InvalidGlob},
		{"a!b", "", InvalidGlob},
		{"bad\x00name", "", InvalidNul},
	}
	for _, test := range cases {
		got := NormalizeRulePath(test.input)
		if got.Path != test.path || got.Reason != test.reason {
			t.Errorf("NormalizeRulePath(%q) = {%q, %v}, want {%q, %v}",
				test.input, got.Path, got.Reason, test.path, test.reason)
		}
		if test.reason == InvalidNone {
			// Normalization is idempotent: normalizing the accepted path again
			// gives the same path.
			again := NormalizeRulePath(got.Path)
			if !again.OK() || again.Path != got.Path {
				t.Errorf("NormalizeRulePath(%q) is not idempotent: %+v", got.Path, again)
			}
		}
	}
}

func TestNormalizeRulePathKeepsLiteralCharacters(t *testing.T) {
	// Other characters, such as `$` and internal spaces, are kept literally.
	for _, input := range []string{"a b", "$HOME", "@scope/pkg", "a-b_c.d"} {
		got := NormalizeRulePath(input)
		if !got.OK() || got.Path != input {
			t.Errorf("NormalizeRulePath(%q) = %+v, want it kept literally", input, got)
		}
	}
}

func TestInvalidReasonDiscriminants(t *testing.T) {
	cases := map[InvalidReason]struct {
		discriminant string
		key          Key
	}{
		InvalidEmpty:    {"empty", KeySettingsInvalidEmpty},
		InvalidNul:      {"nul", KeySettingsInvalidNul},
		InvalidAbsolute: {"absolute", KeySettingsInvalidAbsolute},
		InvalidParent:   {"parent", KeySettingsInvalidParent},
		InvalidGlob:     {"glob", KeySettingsInvalidGlob},
	}
	for reason, want := range cases {
		if got := reason.String(); got != want.discriminant {
			t.Errorf("%v.String() = %q, want %q", reason, got, want.discriminant)
		}
		if got := reason.Key(); got != want.key {
			t.Errorf("%v.Key() = %q, want %q", reason, got, want.key)
		}
	}
	if InvalidNone.String() != "" || InvalidNone.Key() != "" {
		t.Fatalf("InvalidNone must name nothing: %q %q", InvalidNone.String(), InvalidNone.Key())
	}
}

func TestDefaultRulesMatchTheOfficialList(t *testing.T) {
	rules := DefaultRules()
	want := []string{
		".git", ".hg", ".next", ".pnpm-store", ".svn", ".turbo", ".yarn", "build", "coverage", "dist", "node_modules",
		".DS_Store", ".Spotlight-V100", ".Trashes", ".fseventsd", "Thumbs.db", "desktop.ini", "$RECYCLE.BIN", "System Volume Information",
	}
	if len(rules) != len(want) {
		t.Fatalf("default rules = %d, want %d", len(rules), len(want))
	}
	for i, path := range want {
		if rules[i].Path != path || !rules[i].Enabled {
			t.Fatalf("default rule %d = %+v, want {%q, true}", i, rules[i], path)
		}
	}
	if !IsDefaultRules(rules) {
		t.Fatal("the default list must equal itself")
	}
	// The returned slice is the caller's to change.
	rules[0].Path = "changed"
	if DefaultRules()[0].Path != ".git" {
		t.Fatal("DefaultRules leaks its backing array")
	}
}

func TestAddRulePutsItFirstAndDeduplicates(t *testing.T) {
	rules := []ExclusionRule{{Path: "dist", Enabled: true}, {Path: "vendor", Enabled: false}}
	next, reason := AddRule(rules, " vendor ")
	if reason != InvalidNone {
		t.Fatalf("AddRule refused a valid path: %v", reason)
	}
	want := []ExclusionRule{{Path: "vendor", Enabled: true}, {Path: "dist", Enabled: true}}
	assertRules(t, "add", next, want)
	// The input list is unchanged.
	assertRules(t, "input", rules, []ExclusionRule{{Path: "dist", Enabled: true}, {Path: "vendor", Enabled: false}})
}

func TestAddRuleRefusesInvalidInput(t *testing.T) {
	rules := DefaultRules()
	next, reason := AddRule(rules, "../escape")
	if reason != InvalidParent {
		t.Fatalf("AddRule(../escape) reason = %v, want parent", reason)
	}
	if len(next) != len(rules) {
		t.Fatal("a refused rule must not change the list")
	}
}

func TestRemoveAndEnableRules(t *testing.T) {
	rules := []ExclusionRule{{Path: "a", Enabled: true}, {Path: "b", Enabled: true}}
	assertRules(t, "remove", RemoveRule(rules, "a"), []ExclusionRule{{Path: "b", Enabled: true}})
	assertRules(t, "remove missing", RemoveRule(rules, "zzz"), rules)

	disabled := SetRuleEnabled(rules, "b", false)
	assertRules(t, "disable", disabled, []ExclusionRule{{Path: "a", Enabled: true}, {Path: "b", Enabled: false}})
	assertRules(t, "enable missing", SetRuleEnabled(rules, "zzz", false), rules)
	if got := EnabledPaths(disabled); len(got) != 1 || got[0] != "a" {
		t.Fatalf("EnabledPaths = %v, want [a]", got)
	}
}

func TestIsDefaultRulesRejectsChanges(t *testing.T) {
	changed := DefaultRules()
	changed[0].Enabled = false
	if IsDefaultRules(changed) {
		t.Fatal("a disabled default rule must not count as the default list")
	}
	reordered := DefaultRules()
	reordered[0], reordered[1] = reordered[1], reordered[0]
	if IsDefaultRules(reordered) {
		t.Fatal("a reordered list must not count as the default list")
	}
	if IsDefaultRules(DefaultRules()[:2]) {
		t.Fatal("a shorter list must not count as the default list")
	}
	if IsDefaultRules(nil) {
		t.Fatal("a nil list must not count as the default list")
	}
}

func TestReadSearchPreferences(t *testing.T) {
	defaults := DefaultSearchPreferences()
	t.Run("not-an-object", func(t *testing.T) {
		for _, value := range []any{nil, "text", 3.5, []any{}} {
			got := ReadSearchPreferences(value)
			if len(got.Rules) != len(defaults.Rules) || got.ShowHidden != defaults.ShowHidden || got.RespectGitignore != defaults.RespectGitignore {
				t.Fatalf("ReadSearchPreferences(%#v) = %+v, want the defaults", value, got)
			}
		}
	})
	t.Run("each-field-on-its-own", func(t *testing.T) {
		got := ReadSearchPreferences(map[string]any{"showHidden": true, "rules": "broken"})
		if !got.ShowHidden || !got.RespectGitignore || len(got.Rules) != len(defaults.Rules) {
			t.Fatalf("preferences = %+v, want the kept field and the others' defaults", got)
		}
	})
	t.Run("rules-filtered", func(t *testing.T) {
		got := ReadSearchPreferences(map[string]any{"rules": []any{
			map[string]any{"path": " dist ", "enabled": true},
			map[string]any{"path": "dist", "enabled": false},
			map[string]any{"path": "../bad", "enabled": true},
			map[string]any{"path": "vendor", "enabled": "yes"},
			"not a rule",
			map[string]any{"path": "*.log", "enabled": true},
			map[string]any{"path": "keep", "enabled": false},
		}})
		assertRules(t, "stored rules", got.Rules, []ExclusionRule{{Path: "dist", Enabled: true}, {Path: "keep", Enabled: false}})
	})
	t.Run("empty-list-stays-empty", func(t *testing.T) {
		got := ReadSearchPreferences(map[string]any{"rules": []any{}, "respectGitignore": false})
		if len(got.Rules) != 0 || got.RespectGitignore {
			t.Fatalf("preferences = %+v, want an empty list and respectGitignore false", got)
		}
	})
}

func TestChangedSearchPreferences(t *testing.T) {
	if changed, anyChange := ChangedSearchPreferences(DefaultSearchPreferences()); anyChange || len(changed) != 0 {
		t.Fatalf("the defaults changed %+v, want nothing", changed)
	}
	preferences := DefaultSearchPreferences()
	preferences.ShowHidden = true
	preferences.Rules = RemoveRule(preferences.Rules, ".git")
	changed, anyChange := ChangedSearchPreferences(preferences)
	if !anyChange {
		t.Fatal("a changed preference must report a change")
	}
	if changed["showHidden"] != true {
		t.Fatalf("showHidden = %v, want true", changed["showHidden"])
	}
	rules, ok := changed["rules"].([]any)
	if !ok || len(rules) != len(preferences.Rules) {
		t.Fatalf("rules = %#v, want the changed list", changed["rules"])
	}
	if _, present := changed["respectGitignore"]; present {
		t.Fatal("an unchanged field must be left out")
	}
}

func TestIsHiddenEntry(t *testing.T) {
	cases := map[string]bool{".env": true, ".git": true, "env": false, "a.env": false, "": false}
	for name, want := range cases {
		if got := IsHiddenEntry(name); got != want {
			t.Errorf("IsHiddenEntry(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestWorkspaceKey(t *testing.T) {
	cases := map[string]string{
		"/w":    "/w",
		"/w/":   "/w",
		"/":     "/",
		`C:\`:   `C:\`,
		"C:/":   "C:/",
		`C:\w\`: `C:\w`,
		"":      "",
	}
	for root, want := range cases {
		if got := WorkspaceKey(root); got != want {
			t.Errorf("WorkspaceKey(%q) = %q, want %q", root, got, want)
		}
	}
}

// assertRules compares two rule lists.
func assertRules(t *testing.T, label string, got, want []ExclusionRule) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %+v, want %+v", label, got, want)
		}
	}
}

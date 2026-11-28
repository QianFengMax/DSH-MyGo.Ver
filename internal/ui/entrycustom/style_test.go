package entrycustom

import (
	"strings"
	"testing"
)

// The metrics and color tokens are the values EntryMenu.module.css and the
// component declare (EntryMenuContent.tsx:44,57; EntryMenu.module.css:1-32).
func TestStyleMetrics(t *testing.T) {
	metrics := map[string]struct{ got, want int }{
		"PanelIconSize":         {PanelIconSize, 16},
		"PinIconSize":           {PinIconSize, 14},
		"PinButtonSize":         {PinButtonSize, 22},
		"EntryNameRightPadding": {EntryNameRightPadding, 28},
		"EntryIconBox":          {EntryIconBox, 16},
		"EntryNameGap":          {EntryNameGap, 8},
		"ActiveMarkRightOffset": {ActiveMarkRightOffset, 9},
		"PinAnchorRightOffset":  {PinAnchorRightOffset, 6},
	}
	for name, metric := range metrics {
		if metric.got != metric.want {
			t.Fatalf("%s = %d, want %d", name, metric.got, metric.want)
		}
	}
	tokens := map[string]string{
		"TokenLabelTertiary":      TokenLabelTertiary,
		"TokenLabelPrimary":       TokenLabelPrimary,
		"TokenInteractiveBgHover": TokenInteractiveBgHover,
	}
	for name, token := range tokens {
		if !strings.HasPrefix(token, "var(--dsw-alias-") {
			t.Fatalf("%s = %q, want a semantic token", name, token)
		}
	}
}

// findRule returns the rule for a selector and media query.
func findRule(t *testing.T, selector, media string) Rule {
	t.Helper()
	for _, rule := range Styles() {
		if rule.Selector == selector && rule.Media == media {
			return rule
		}
	}
	t.Fatalf("no rule for %q (media %q)", selector, media)
	return Rule{}
}

// findDeclaration returns one declaration value of a rule.
func findDeclaration(t *testing.T, rule Rule, property string) string {
	t.Helper()
	for _, declaration := range rule.Declarations {
		if declaration.Property == property {
			return declaration.Value
		}
	}
	t.Fatalf("rule %q has no %q declaration: %#v", rule.Selector, property, rule.Declarations)
	return ""
}

// The module's rules are reproduced in source order, including the hover block
// and its keyboard-modality selectors.
func TestStyles(t *testing.T) {
	styles := Styles()
	if len(styles) != 16 {
		t.Fatalf("rule count = %d, want 16", len(styles))
	}
	hoverRules := 0
	for _, rule := range styles {
		if rule.Media != "" && rule.Media != MediaHover {
			t.Fatalf("unexpected media query %q", rule.Media)
		}
		if rule.Media == MediaHover {
			hoverRules++
		}
	}
	if hoverRules != 6 {
		t.Fatalf("hover rule count = %d, want 6", hoverRules)
	}
	if got := findDeclaration(t, findRule(t, ".entryName", ""), "gap"); got != "8px" {
		t.Fatalf(".entryName gap = %q", got)
	}
	pinButton := findRule(t, ".pinButton", "")
	if got := findDeclaration(t, pinButton, "width"); got != "22px" {
		t.Fatalf(".pinButton width = %q", got)
	}
	if got := findDeclaration(t, pinButton, "color"); got != TokenLabelTertiary {
		t.Fatalf(".pinButton color = %q", got)
	}
	activeMark := findRule(t, ".sidebarEntry .activeMark", "")
	if got := findDeclaration(t, activeMark, "right"); got != "9px" {
		t.Fatalf(".sidebarEntry .activeMark right = %q", got)
	}
	focusPin := findRule(t, ".sidebarEntry:hover .pinAnchor, :global(html[data-input-modality='keyboard']) .sidebarEntry:focus-within .pinAnchor", MediaHover)
	if got := findDeclaration(t, focusPin, "opacity"); got != "1" {
		t.Fatalf("focus pin opacity = %q", got)
	}
	focusMark := findRule(t, ".sidebarEntry:hover .activeMark, :global(html[data-input-modality='keyboard']) .sidebarEntry:focus-within .activeMark", MediaHover)
	if got := findDeclaration(t, focusMark, "opacity"); got != "0" {
		t.Fatalf("focus active mark opacity = %q", got)
	}
}

// Every exported class name appears in the reproduced selectors.
func TestStyleClassNames(t *testing.T) {
	selectors := make([]string, 0, len(moduleStyles))
	for _, rule := range Styles() {
		selectors = append(selectors, rule.Selector)
	}
	joined := strings.Join(selectors, "\n")
	classes := []ClassName{
		ClassEntryName, ClassEntryTitle, ClassActiveMark, ClassEntryIcon,
		ClassSidebarEntry, ClassPinAnchor, ClassPinButton,
	}
	for _, class := range classes {
		if !strings.Contains(joined, "."+string(class)) {
			t.Fatalf("class %q missing from the stylesheet", class)
		}
	}
}

// Styles hands out a fresh copy, so a caller cannot corrupt later reads.
func TestStylesReturnsCopy(t *testing.T) {
	first := Styles()
	first[0].Declarations[0].Value = "tampered"
	first[0].Selector = ".tampered"
	second := Styles()
	if second[0].Declarations[0].Value == "tampered" || second[0].Selector == ".tampered" {
		t.Fatal("Styles returned shared rule storage")
	}
}

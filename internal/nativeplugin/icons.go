package nativeplugin

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// icons.go resolves the official artwork a plugin names in an svgUse node, as
// `<use href="#dsh-icon-chevron-down-regular">` or `icon: "chevron-down"`.
//
// The artwork itself is embedded by the host (assets/official/**), not by this
// package: //go:embed cannot reach outside the package directory, and the
// runtime must not carry its own copy of the official sprite. The host installs
// a resolver once at startup; a frame that asks for an icon the resolver does
// not know gets a placeholder and records the name for the coverage report.
var (
	iconMu       sync.RWMutex
	iconResolver func(name string) *ui.SVG
)

// SetIconResolver installs the artwork resolver and returns the previous one.
// A nil resolver restores the placeholder behavior.
func SetIconResolver(resolver func(name string) *ui.SVG) func(name string) *ui.SVG {
	iconMu.Lock()
	previous := iconResolver
	iconResolver = resolver
	iconMu.Unlock()
	return previous
}

// defaultIconSize is the artwork size when the style does not size the icon.
const defaultIconSize float32 = 16

// resolveIcon looks an artwork name up, trying the forms the official CSS and
// JSX use before giving up.
func resolveIcon(name string) *ui.SVG {
	iconMu.RLock()
	resolver := iconResolver
	iconMu.RUnlock()
	if resolver == nil {
		return nil
	}
	for _, candidate := range iconCandidates(name) {
		if svg := resolver(candidate); svg != nil {
			return svg
		}
	}
	return nil
}

// iconCandidates lists the names to try for one requested icon, from the most
// specific to the plain artwork key.
func iconCandidates(name string) []string {
	trimmed := strings.TrimSpace(name)
	trimmed = strings.TrimPrefix(trimmed, "#")
	trimmed = strings.TrimPrefix(trimmed, "dsh-icon-")
	candidates := make([]string, 0, 4)
	if trimmed != "" {
		candidates = append(candidates, trimmed)
	}
	if trimmed != "" && !strings.HasSuffix(trimmed, "-regular") && !strings.HasSuffix(trimmed, "-medium") {
		candidates = append(candidates, trimmed+"-regular", trimmed+"-medium")
	}
	if base, ok := strings.CutSuffix(trimmed, "-regular"); ok {
		candidates = append(candidates, base)
	}
	if base, ok := strings.CutSuffix(trimmed, "-medium"); ok {
		candidates = append(candidates, base)
	}
	return candidates
}

package app

import (
	"dsh-mygo/internal/testsupport"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestGlyphNamesAreOfficialArtwork keeps presentation honest: every icon the
// shell draws must name official artwork generated from the upstream client
// (assets/official/ICON_NAMES.txt lists the ui-primitives sprite symbols plus the
// plugin artworks and brand marks). A name that is not listed means someone
// hand-rolled or mistyped an icon instead of porting the official one.
func TestGlyphNamesAreOfficialArtwork(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("assets", "official", "ICON_NAMES.txt"))
	if err != nil {
		t.Fatalf("read official icon names: %v", err)
	}
	official := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			official[line] = true
		}
	}
	if len(official) < 200 {
		t.Fatalf("official icon list has only %d names", len(official))
	}
	call := regexp.MustCompile(`(?:glyph|iconButton)\(c, "([^"]+)"`)
	var unknown []string
	files, err := testsupport.SourceFiles("internal/app", "internal/features", "internal/ui", "packages")
	if err != nil {
		t.Fatalf("list sources: %v", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, match := range call.FindAllStringSubmatch(string(data), -1) {
			if !official[match[1]] {
				unknown = append(unknown, file+": "+match[1])
			}
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		t.Fatalf("icons that are not official artwork:\n%s", strings.Join(unknown, "\n"))
	}
}

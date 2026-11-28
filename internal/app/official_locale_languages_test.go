package app

import (
	"dsh-mygo/internal/testsupport"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
)

func TestLocalizedTextFallsBackToEnglish(t *testing.T) {
	// A shell-owned string with no official dictionary entry keeps the source for
	// Chinese, but non-Chinese locales fall back to the caller's English copy.
	var got string
	view := ui.NewTester(func(c *ui.Context) {
		got = localizedText(c, "自定义壳层文案", "Custom shell copy")
	}, 300, 120)
	view.SetLocale("ja-JP")
	if got != "Custom shell copy" {
		t.Fatalf("Japanese fallback = %q; want the English shell copy", got)
	}
	view.SetLocale("zh-CN")
	if got != "自定义壳层文案" {
		t.Fatalf("Chinese = %q; want the source", got)
	}
}

// TestVisibleCopyGoesThroughTranslator is the 8-language regression gate: a
// static Chinese string passed straight to a text or accessible-name control is
// invisible to the dictionary lookup, so the shell must route it through
// officialText/localizedText. Tests may pass literals; product files may not.
func TestVisibleCopyGoesThroughTranslator(t *testing.T) {
	files, err := testsupport.SourceFiles("internal/app", "internal/features", "internal/ui", "packages")
	if err != nil {
		t.Fatal(err)
	}
	direct := regexp.MustCompile(`(appText|small|ui\.Text|ui\.Button)\(c,\s*("([^"\\]|\\.)*")\)`)
	label := regexp.MustCompile(`\.(Label|Placeholder|Tooltip|Description)\(\s*("([^"\\]|\\.)*")\)`)
	if !direct.MatchString("appText(c, \"中文\")") || !label.MatchString(".Label(\"中文\")") {
		t.Fatal("the localization gate regex no longer matches direct copy")
	}
	han := func(text string) bool {
		for _, r := range text {
			if unicode.Is(unicode.Han, r) {
				return true
			}
		}
		return false
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range direct.FindAllStringSubmatch(string(data), -1) {
			text, err := strconv.Unquote(match[2])
			if err == nil && han(text) {
				t.Errorf("%s passes Chinese copy %q to %s; wrap it in officialText/localizedText", file, text, match[1])
			}
		}
		for _, match := range label.FindAllStringSubmatch(string(data), -1) {
			text, err := strconv.Unquote(match[2])
			if err == nil && han(text) {
				t.Errorf("%s sets %s(%q) without a translator", file, match[1], text)
			}
		}
	}
}

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
)

func TestOfficialTranslationsCoverEightLanguages(t *testing.T) {
	want := map[string]string{
		"ja-JP": "言語",
		"es-ES": "Idioma",
		"fr-FR": "Langue",
		"de-DE": "Sprache",
		"ru-RU": "Язык",
		"pt-BR": "Idioma",
		"en-US": "Language",
	}
	for locale, translated := range want {
		if got := officialTextForLanguage(locale, "", "语言"); got != translated {
			t.Errorf("officialTextForLanguage(%q) = %q, want %q", locale, got, translated)
		}
	}
	if got := officialTextForLanguage("zh-CN", "", "语言"); got != "语言" {
		t.Fatalf("Chinese source was translated: %q", got)
	}
	if got := officialTextForLanguage("ja-JP", "", "not in any dictionary"); got != "not in any dictionary" {
		t.Fatalf("unknown copy = %q; want the source text", got)
	}
}

func TestLanguageOptionsCoverEightLocales(t *testing.T) {
	want := []string{"zh", "en", "ja", "es", "fr", "de", "ru", "pt"}
	if len(officialLanguageOptions) != len(want) {
		t.Fatalf("language options = %d, want %d", len(officialLanguageOptions), len(want))
	}
	for index, id := range want {
		if officialLanguageOptions[index].ID != id || officialLanguageOptions[index].Label == "" {
			t.Errorf("option %d = %+v, want id %q with a self-described label", index, officialLanguageOptions[index], id)
		}
	}
}

func TestOfficialLanguageIDs(t *testing.T) {
	for _, tc := range []struct{ locale, want string }{
		{"zh-CN", "zh"}, {"en-US", "en"}, {"ja", "ja"}, {"es-419", "es"},
		{"fr-FR", "fr"}, {"de", "de"}, {"ru-RU", "ru"}, {"pt-BR", "pt"},
		{"ko-KR", ""}, {"", ""},
	} {
		if got := officialLanguageID(tc.locale); got != tc.want {
			t.Errorf("officialLanguageID(%q) = %q, want %q", tc.locale, got, tc.want)
		}
	}
}

func TestOfficialTranslationTablesArePopulated(t *testing.T) {
	for _, language := range []string{"ja", "es", "fr", "de", "ru", "pt"} {
		if len(officialTranslations[language]) < 1000 {
			t.Errorf("%s dictionary has %d entries; want the generated table", language, len(officialTranslations[language]))
		}
		if len(officialTranslationsByPackage[language]) == 0 {
			t.Errorf("%s has no package-scoped translations", language)
		}
	}
}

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
	files, err := filepath.Glob("*.go")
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

package locale

import "testing"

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
		if got := Text(locale, "", "语言"); got != translated {
			t.Errorf("Text(%q) = %q, want %q", locale, got, translated)
		}
	}
	if got := Text("zh-CN", "", "语言"); got != "语言" {
		t.Fatalf("Chinese source was translated: %q", got)
	}
	if got := Text("ja-JP", "", "not in any dictionary"); got != "not in any dictionary" {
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
		if got := LanguageID(tc.locale); got != tc.want {
			t.Errorf("LanguageID(%q) = %q, want %q", tc.locale, got, tc.want)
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

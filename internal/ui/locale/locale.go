package locale

import "strings"

func Text(locale, owner, text string) string {
	language := LanguageID(locale)
	if language == "" || language == "zh" {
		return text
	}
	if owner != "" {
		pkg := strings.TrimPrefix(owner, "@deepseek-ai/")
		if translations := officialTranslationsByPackage[language][pkg]; translations != nil {
			if translated, ok := translations[text]; ok {
				return translated
			}
		}
		// English package keys retain the npm prefix; other generated tables use directory names.
		if short := strings.TrimPrefix(pkg, "dsh-client-"); short != pkg {
			if translated, ok := officialTranslationsByPackage[language][short][text]; ok {
				return translated
			}
		}
	}
	if translated, ok := officialTranslations[language][text]; ok {
		return translated
	}
	// The official locale service falls back to English. Shell-owned copy has
	// no official dictionary entry, so it follows the same fallback here.
	if translated, ok := officialShellEnglish[text]; ok {
		return translated
	}
	if language != "en" {
		if translated, ok := officialEnglish[text]; ok {
			return translated
		}
	}
	return text
}

// LookupEnglish looks up an exact official English entry without applying fallbacks.
// An empty owner selects the shared dictionary; otherwise only that package is searched.
func LookupEnglish(owner, text string) (string, bool) {
	dictionary := officialEnglish
	if owner != "" {
		dictionary = officialEnglishByPackage[strings.TrimPrefix(owner, "@deepseek-ai/")]
	}
	translated, ok := dictionary[text]
	return translated, ok
}

// officialTranslations and officialTranslationsByPackage select the generated
// dictionaries by language id. The official locale service uses these ids;
// unsupported languages keep the Chinese source.
var officialTranslations = map[string]map[string]string{
	"en": officialEnglish,
	"ja": officialJapanese,
	"es": officialSpanish,
	"fr": officialFrench,
	"de": officialGerman,
	"ru": officialRussian,
	"pt": officialPortuguese,
}

var officialTranslationsByPackage = map[string]map[string]map[string]string{
	"en": officialEnglishByPackage,
	"ja": officialJapaneseByPackage,
	"es": officialSpanishByPackage,
	"fr": officialFrenchByPackage,
	"de": officialGermanByPackage,
	"ru": officialRussianByPackage,
	"pt": officialPortugueseByPackage,
}

// officialLanguageOptions is the language row's menu in the official locale
// service's registration order. Labels are self-described in each language.
type Option struct{ ID, Label string }

var officialLanguageOptions = [...]Option{
	{"zh", "中文"}, {"en", "English"}, {"ja", "日本語"}, {"es", "Español"},
	{"fr", "Français"}, {"de", "Deutsch"}, {"ru", "Русский"}, {"pt", "Português"},
}

func LanguageID(locale string) string {
	language, _, _ := strings.Cut(locale, "-")
	switch strings.ToLower(language) {
	case "zh", "en", "ja", "es", "fr", "de", "ru", "pt":
		return strings.ToLower(language)
	}
	return ""
}

// Options returns a copy in the official locale registration order.
func Options() [8]Option { return officialLanguageOptions }

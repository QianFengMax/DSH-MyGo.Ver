package app

import uilocale "dsh-mygo/internal/ui/locale"

func nativeDesktopMessages(locale string) map[string]string {
	return uilocale.DesktopMessages(locale)
}

func nativeDesktopText(locale, key string) string {
	return uilocale.DesktopText(locale, key, desktopProductName)
}

func (a *desktop) nativeLocale() string {
	if officialLanguageID(a.settings.locale) != "" {
		return a.settings.locale
	}
	return startupDesktopLocale()
}

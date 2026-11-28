package recommendations

import (
	"strings"
	"unicode"
)

// FoldWidth is the preview budget in Latin-letter widths, about two card lines
// at desktop width (ui-action-cards/src/client/Card.tsx:40).
const FoldWidth = 260

// wideGrapheme reports whether r is drawn about twice as wide as a Latin
// letter: the CJK scripts, CJK punctuation and fullwidth forms the frame's
// pattern names (ui-action-cards/src/client/Card.tsx:37-38).
func wideGrapheme(r rune) bool {
	if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
		return true
	}
	// U+3000-303F: CJK symbols and punctuation.
	if r >= 0x3000 && r <= 0x303F {
		return true
	}
	// U+FF00-FF60: fullwidth forms and halfwidth CJK punctuation.
	if r >= 0xFF00 && r <= 0xFF60 {
		return true
	}
	// U+FFE0-FFE6: fullwidth signs.
	return r >= 0xFFE0 && r <= 0xFFE6
}

// Fold returns the preview of text that exceeds FoldWidth and whether text was
// omitted. Whitespace runs collapse to one space and the text is trimmed
// first; a wide grapheme counts twice, so Chinese and English fold near the
// same line. The full text is never altered, and a text that fits has no
// preview at all (ui-action-cards/src/client/Card.tsx:48-66).
func Fold(text string) (string, bool) {
	compact := strings.Join(strings.Fields(text), " ")
	if compact == "" {
		return "", false
	}
	width := 0
	for index, r := range []rune(compact) {
		if wideGrapheme(r) {
			width += 2
		} else {
			width++
		}
		if width > FoldWidth {
			return strings.TrimRight(string([]rune(compact)[:index]), " ") + "…", true
		}
	}
	return "", false
}

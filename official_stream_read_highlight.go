package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// ReadBlock.tsx:80-89 highlights the complete returned window before folding.
// Native tokenizers carry the grammar state between lines; colors are the
// official ui-theme/src/styles/shiki.css tokens, shared by both appearances.
type readHighlightState struct {
	lang, raw string
	dark      bool
	spans     [][]ui.Span
}

func (s *readHighlightState) lines(model readCardModel, dark bool) [][]ui.Span {
	texts := make([]string, len(model.Lines))
	for i, line := range model.Lines {
		texts[i] = line.Text
	}
	raw := strings.Join(texts, "\n")
	if s.spans != nil && s.lang == model.Lang && s.raw == raw && s.dark == dark {
		return s.spans
	}
	s.lang, s.raw, s.dark = model.Lang, raw, dark
	s.spans = make([][]ui.Span, len(texts))
	var tokenizer editor.Tokenizer
	if readCardLanguages[strings.ToLower(model.Lang)] {
		if language := editor.LanguageNamed(model.Lang); language != nil {
			tokenizer = language.Tokenizer
		}
	}
	state := uint64(0)
	for i, text := range texts {
		var tokens []editor.Token
		if tokenizer != nil {
			tokens, state = tokenizer.Tokenize(text, state, nil)
		}
		start := 0
		for _, token := range tokens {
			end := min(len(text), token.End)
			if end > start {
				s.spans[i] = append(s.spans[i], ui.Span{Text: text[start:end], Color: readTokenColor(token.Kind, dark)})
			}
			start = max(start, end)
		}
		if start < len(text) {
			s.spans[i] = append(s.spans[i], ui.Span{Text: text[start:]})
		}
		if len(s.spans[i]) == 0 {
			s.spans[i] = []ui.Span{{Text: text}}
		}
	}
	return s.spans
}

func readTokenColor(kind editor.TokenKind, dark bool) ui.Color {
	light, night := "", ""
	switch kind {
	case editor.TokenKeyword, editor.TokenOperator:
		light, night = "#d6336c", "#faa2c1"
	case editor.TokenString, editor.TokenCode:
		light, night = "#2f9e44", "#69db7c"
	case editor.TokenComment:
		light, night = "#868e96", "#adb5bd"
	case editor.TokenNumber, editor.TokenConstant, editor.TokenProperty, editor.TokenAttribute:
		light, night = "#1c7ed6", "#4dabf7"
	case editor.TokenFunction, editor.TokenMeta:
		light, night = "#6741d9", "#b197fc"
	case editor.TokenType, editor.TokenVariable:
		light, night = "#e8590c", "#ffa94d"
	case editor.TokenEscape, editor.TokenRegexp, editor.TokenTag:
		light, night = "#2b8a3e", "#8ce99a"
	case editor.TokenPunctuation:
		light, night = "#495057", "#ced4da"
	case editor.TokenLink:
		light, night = "#1971c2", "#74c0fc"
	default:
		return ui.Color{}
	}
	if dark {
		return ui.Hex(night)
	}
	return ui.Hex(light)
}

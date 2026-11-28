package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf16"
)

func (a *desktop) consumeNativeCommandToken(id string, segment map[string]any) bool {
	consumed := false
	a.onRuntimeUI(func() {
		if id == "" || a.sessionID != id {
			return
		}
		doc := a.composerDraftDocument()
		switch segment["via"] {
		case "enter":
			token, _ := segment["token"].(string)
			if token == "" || strings.TrimSpace(a.draft) != token {
				return
			}
			a.clearComposerDraft()
		case "menu":
			span, _ := segment["span"].(map[string]any)
			revision, ok := nativeCommandIndex(span["draftRev"])
			if !ok || uint64(revision) != doc.Version() {
				return
			}
			start, ok := nativeCommandIndex(span["start"])
			if !ok {
				return
			}
			end, ok := nativeCommandIndex(span["end"])
			if !ok || start >= end {
				return
			}
			// Official spans count UTF-16 code units; native richtext counts runes.
			runes := []rune(a.draft)
			first, last, units := -1, -1, 0
			for i, r := range runes {
				if units == start {
					first = i
				}
				if units == end {
					last = i
				}
				units += utf16.RuneLen(r)
			}
			if units == end {
				last = len(runes)
			}
			if first < 0 || last < 0 || first >= last {
				return
			}
			// Fold clipboard chip labels back to their atomic document offsets.
			projected := a.composerDraftSnapshot()
			adjustedFirst, adjustedLast := first, last
			for _, ref := range projected.References {
				if first < ref.Offset+ref.Length && last > ref.Offset {
					return
				}
				if first >= ref.Offset+ref.Length {
					adjustedFirst -= ref.Length - 1
				}
				if last >= ref.Offset+ref.Length {
					adjustedLast -= ref.Length - 1
				}
			}
			a.replaceComposerDraftRange(adjustedFirst, adjustedLast, "")
		default:
			return
		}
		if a.window != nil {
			a.scheduleDraft()
		}
		consumed = true
	})
	return consumed
}

func nativeCommandIndex(value any) (int, bool) {
	var text string
	switch value := value.(type) {
	case int:
		return value, value >= 0
	case int64:
		if value < 0 || int64(int(value)) != value {
			return 0, false
		}
		return int(value), true
	case float64:
		if value < 0 || float64(int(value)) != value {
			return 0, false
		}
		return int(value), true
	case json.Number:
		text = string(value)
	default:
		return 0, false
	}
	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil || parsed < 0 || int64(int(parsed)) != parsed {
		return 0, false
	}
	return int(parsed), true
}

func (a *desktop) focusNativeCommandComposer(id string) {
	a.onRuntimeUI(func() {
		if id != "" && id == a.sessionID {
			a.focusInput = true
		}
	})
}
func (a *desktop) notifyNativeContextMenu(text string, success bool) {
	a.onRuntimeUI(func() { a.notice = text })
}

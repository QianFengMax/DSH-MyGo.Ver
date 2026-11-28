package workflowui

import "unicode/utf8"

// Reference is one caller-confirmed `/name` token in a sent message
// (ui-skill/src/client/user-text-rules.ts:17-36).
type Reference struct {
	// Name is the skill name without its leading slash.
	Name string
	// Start is the byte offset of the leading slash.
	Start int
	// End is the byte offset just past the name.
	End int
}

// ReferenceLabel is the visible text of a reference chip
// (ui-skill/src/client/SkillReference.tsx:24).
func ReferenceLabel(name string) string {
	return "/" + name
}

// ScanReference returns the nearest caller-confirmed slash token at or after
// from (ui-skill/src/client/user-text-rules.ts:17-36).
//
// A token is `/` at a text or whitespace boundary, one or more ASCII word or
// hyphen characters, then a text or whitespace boundary, matching the rule's
// `(?<!\S)\/([\w-]+)(?!\S)`. Only names the caller confirmed for this message
// count: an empty confirmed list matches nothing, and punctuation attached to a
// name is never stripped. from and the returned offsets are byte offsets into
// text, where the Web client counts UTF-16 code units; skill names are ASCII, so
// both agree for the token itself.
func ScanReference(text string, from int, skillNames []string) (Reference, bool) {
	if len(skillNames) == 0 {
		return Reference{}, false
	}
	if from < 0 {
		from = 0
	}
	for index := from; index < len(text); {
		if text[index] != '/' || !isSpaceBoundaryBefore(text, index) {
			index++
			continue
		}
		end := index + 1
		for end < len(text) && isSkillNameByte(text[end]) {
			end++
		}
		if end == index+1 || !isSpaceBoundaryAfter(text, end) {
			index++
			continue
		}
		name := text[index+1 : end]
		if containsName(skillNames, name) {
			return Reference{Name: name, Start: index, End: end}, true
		}
		index = end
	}
	return Reference{}, false
}

// isSkillNameByte is `[\w-]` under JavaScript's ASCII-only `\w`.
func isSkillNameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '-'
}

// isSpaceBoundaryBefore reports whether the rune before index is whitespace, or
// index starts the text: the rule's `(?<!\S)`.
func isSpaceBoundaryBefore(text string, index int) bool {
	if index <= 0 {
		return true
	}
	previous, _ := utf8.DecodeLastRuneInString(text[:index])
	return isJSSpace(previous)
}

// isSpaceBoundaryAfter reports whether the rune at index is whitespace, or index
// ends the text: the rule's `(?!\S)`.
func isSpaceBoundaryAfter(text string, index int) bool {
	if index >= len(text) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[index:])
	return isJSSpace(next)
}

// isJSSpace is JavaScript's `\s` set.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00a0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// containsName reports whether a confirmed name list holds name.
func containsName(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}

package secretmask

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Credential masking for sent user text (ui-secret-mask): the scanner
// recognizes the provider formats of credential-formats.ts:67-100, the mask
// keeps the first eight characters of a prefixed key and replaces the rest with
// asterisks (credential-masks.ts:10,30-37). Addresses hide only the full password;
// a key block keeps its BEGIN/END lines. Display only: model input and copy keep
// the original characters.

const secretVisiblePrefix = 8

type secretKind int

const (
	// A prefixed format is the zero value; only blocks and addresses need a kind.
	secretPrefixed secretKind = iota
	secretKeyBlock
	secretAddress
)

type secretShape int

const (
	secretRun secretShape = iota
	secretBounded
	secretSK
	secretGoogle
	secretJWT
)

type secretFormat struct {
	literal string
	kind    secretKind
	shape   secretShape
	class   uint
	min     int
	max     int
}

// Character classes of one ASCII byte (credential-formats.ts:9-28).
const (
	classKey uint = 1 << iota
	classAlnum
	classWord
	classAlnumDash
	classUpperAlnum
)

var secretFormats = []secretFormat{
	{literal: "-----BEGIN ", kind: secretKeyBlock, shape: secretRun},
	{literal: "://", kind: secretAddress},
	{literal: "eyJ", shape: secretJWT, class: classKey, min: 8, max: 2048},
	{literal: "sk-", shape: secretSK, class: classKey, min: 20},
	{literal: "AIza", shape: secretGoogle, class: classKey, min: 35},
	{literal: "ghp_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "gho_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "ghu_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "ghs_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "ghr_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "github_pat_", shape: secretRun, class: classWord, min: 22},
	{literal: "glpat-", shape: secretRun, class: classKey, min: 20},
	{literal: "npm_", shape: secretRun, class: classAlnum, min: 36},
	{literal: "hf_", shape: secretRun, class: classAlnum, min: 30},
	{literal: "AKIA", shape: secretBounded, class: classUpperAlnum, min: 16, max: 16},
	{literal: "ASIA", shape: secretBounded, class: classUpperAlnum, min: 16, max: 16},
	{literal: "LTAI", shape: secretBounded, class: classAlnum, min: 12, max: 20},
	{literal: "AKID", shape: secretBounded, class: classAlnum, min: 28, max: 36},
	{literal: "xoxa-", shape: secretRun, class: classAlnumDash, min: 10},
	{literal: "xoxb-", shape: secretRun, class: classAlnumDash, min: 10},
	{literal: "xoxp-", shape: secretRun, class: classAlnumDash, min: 10},
	{literal: "xoxr-", shape: secretRun, class: classAlnumDash, min: 10},
	{literal: "xoxs-", shape: secretRun, class: classAlnumDash, min: 10},
	{literal: "sk_live_", shape: secretRun, class: classAlnum, min: 16},
	{literal: "sk_test_", shape: secretRun, class: classAlnum, min: 16},
	{literal: "rk_live_", shape: secretRun, class: classAlnum, min: 16},
	{literal: "rk_test_", shape: secretRun, class: classAlnum, min: 16},
	{literal: "whsec_", shape: secretRun, class: classAlnum, min: 24},
}

type Range struct {
	start int
	end   int
	kind  secretKind
}

func secretHasClass(b byte, class uint) bool {
	switch {
	case b >= 'A' && b <= 'Z', b >= 'a' && b <= 'z', b >= '0' && b <= '9':
		if class&classUpperAlnum != 0 && b >= 'a' && b <= 'z' {
			return false
		}
		return true
	case b == '_':
		return class&(classWord|classKey) != 0
	case b == '-':
		return class&classKey != 0 || class&classAlnumDash != 0
	}
	return false
}

// secretRunEnd returns the end of the class run after pos.
func secretRunEnd(text string, pos int, class uint) int {
	end := pos
	for end < len(text) && secretHasClass(text[end], class) {
		end++
	}
	return end
}

// scanSecrets joins overlapping credentials under the earliest candidate's mask.
// At the same offset a key block wins, then an address password, then a token.
func Scan(text string) []Range {
	var ranges []Range
	for i := 0; i < len(text); i++ {
		for _, format := range secretFormats {
			if !strings.HasPrefix(text[i:], format.literal) {
				continue
			}
			if format.kind == secretKeyBlock {
				if end := secretKeyBlockEnd(text, i); end > i {
					ranges = append(ranges, Range{start: i, end: end, kind: secretKeyBlock})
				}
				continue
			}
			if format.kind == secretAddress {
				if password, ok := secretAddressPassword(text, i); ok {
					ranges = append(ranges, password)
				}
				continue
			}
			if i > 0 && secretHasClass(text[i-1], classWord) {
				continue
			}
			start := i + len(format.literal)
			end := secretRunEnd(text, start, format.class)
			if format.shape == secretJWT {
				end = secretJWTEnd(text, start, end, format)
				if end < 0 {
					continue
				}
			}
			if !secretFormatAccepts(text, start, end, format) {
				continue
			}
			if format.shape == secretGoogle {
				end = start + format.min
			}
			ranges = append(ranges, Range{start: i, end: end, kind: format.kind})
			break
		}
	}
	sort.SliceStable(ranges, func(i, j int) bool {
		if ranges[i].start != ranges[j].start {
			return ranges[i].start < ranges[j].start
		}
		return ranges[i].kind == secretKeyBlock && ranges[j].kind != secretKeyBlock ||
			ranges[i].kind == secretAddress && ranges[j].kind == secretPrefixed
	})
	merged := ranges[:0]
	for _, candidate := range ranges {
		if len(merged) > 0 && candidate.start < merged[len(merged)-1].end {
			previous := &merged[len(merged)-1]
			if candidate.end > previous.end {
				previous.end = candidate.end
			}
			continue
		}
		merged = append(merged, candidate)
	}
	return merged
}

// secretJWTEnd accepts the official three ASCII runs, including their eyJ prefixes.
func secretJWTEnd(text string, start, headerEnd int, format secretFormat) int {
	if headerEnd-start < format.min || headerEnd-start > format.max || !strings.HasPrefix(text[headerEnd:], ".eyJ") {
		return -1
	}
	payloadStart := headerEnd + len(".eyJ")
	payloadEnd := secretRunEnd(text, payloadStart, classKey)
	if payloadEnd-payloadStart < format.min || payloadEnd == len(text) || text[payloadEnd] != '.' {
		return -1
	}
	end := secretRunEnd(text, payloadEnd+1, classKey)
	if end-payloadEnd-1 < format.min {
		return -1
	}
	return end
}

// secretAddressPassword returns only the password; scheme, user and host stay readable.
func secretAddressPassword(text string, at int) (Range, bool) {
	validScheme := false
	for start := at - 1; start >= 0 && start >= at-16; start-- {
		b := text[start]
		lower := b >= 'a' && b <= 'z'
		if !lower && !(b >= '0' && b <= '9') && b != '+' && b != '.' && b != '-' {
			break
		}
		if lower && at-start >= 2 && (start == 0 || !secretHasClass(text[start-1], classWord)) {
			validScheme = true
			break
		}
	}
	if !validScheme {
		return Range{}, false
	}
	pos, units := at+len("://"), 0
	for pos < len(text) {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if !secretAddressChar(r) || r == ':' {
			break
		}
		pos += size
		units++
		if r > 0xffff {
			units++ // The official username bound counts UTF-16 code units.
		}
		if units > 256 {
			return Range{}, false
		}
	}
	if pos == len(text) || text[pos] != ':' {
		return Range{}, false
	}
	start := pos + 1
	pos = start
	for pos < len(text) {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if !secretAddressChar(r) {
			break
		}
		pos += size
	}
	if pos == start || pos == len(text) || text[pos] != '@' {
		return Range{}, false
	}
	return Range{start: start, end: pos, kind: secretAddress}, true
}

// secretAddressChar excludes authority delimiters and ECMAScript whitespace.
func secretAddressChar(r rune) bool {
	switch r {
	case '/', '@', '?', '#', ' ', '\t', '\n', '\v', '\f', '\r',
		0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return false
	}
	return r < 0x2000 || r > 0x200a
}

func secretFormatAccepts(text string, start, end int, format secretFormat) bool {
	length := end - start
	switch format.shape {
	case secretSK:
		if length < format.min {
			return false
		}
		limit := start + 256
		if limit > end {
			limit = end
		}
		for i := start; i < limit; i++ {
			if text[i] >= '0' && text[i] <= '9' {
				return true
			}
		}
		return false
	case secretGoogle:
		return length >= format.min
	case secretBounded:
		return length >= format.min && length <= format.max && (end == len(text) || !secretHasClass(text[end], classWord))
	case secretJWT:
		return true // secretJWTEnd already validated all three segments.
	default:
		return length >= format.min
	}
}

// secretPrivateKeyLabelEnd accepts [A-Z0-9 ]{0,40}PRIVATE KEY-----.
func secretPrivateKeyLabelEnd(text string, start int) int {
	end := start
	for end < len(text) && end < start+52 {
		b := text[end]
		if !(b >= 'A' && b <= 'Z') && !(b >= '0' && b <= '9') && b != ' ' {
			break
		}
		end++
	}
	tail := end - len("PRIVATE KEY")
	if end < start+52 && tail >= start && strings.HasPrefix(text[tail:], "PRIVATE KEY-----") {
		return tail + len("PRIVATE KEY-----")
	}
	return -1
}

// secretKeyBlockEnd stops after the first complete private-key END marker.
func secretKeyBlockEnd(text string, start int) int {
	headerEnd := secretPrivateKeyLabelEnd(text, start+len("-----BEGIN "))
	if headerEnd < 0 {
		return -1
	}
	for pos := headerEnd; pos < len(text); {
		next := strings.Index(text[pos:], "-----END ")
		if next < 0 {
			break
		}
		pos += next
		if end := secretPrivateKeyLabelEnd(text, pos+len("-----END ")); end >= 0 {
			return end
		}
		pos++
	}
	return len(text)
}

// maskSecrets is the display form of text with every credential range masked.
func Mask(text string) string {
	ranges := Scan(text)
	if len(ranges) == 0 {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	cursor := 0
	for _, r := range ranges {
		out.WriteString(text[cursor:r.start])
		out.WriteString(MaskRange(text, r))
		cursor = r.end
	}
	out.WriteString(text[cursor:])
	return out.String()
}

func MaskRange(text string, r Range) string {
	if r.kind == secretAddress {
		return secretStars(text[r.start:r.end])
	}
	if r.kind == secretKeyBlock {
		bodyStart := r.start
		if firstLine := strings.IndexByte(text[r.start:r.end], '\n'); firstLine >= 0 {
			bodyStart += firstLine + 1
		}
		bodyEnd := r.end
		if endLine := strings.LastIndex(text[bodyStart:r.end], "\n-----END"); endLine >= 0 {
			bodyEnd = bodyStart + endLine
		}
		return text[r.start:bodyStart] + secretStars(text[bodyStart:bodyEnd]) + text[bodyEnd:r.end]
	}
	visible := r.start + secretVisiblePrefix
	if visible > r.end {
		visible = r.end
	}
	return text[r.start:visible] + secretStars(text[visible:r.end])
}

// secretStars replaces every character except a line break with an asterisk.
func secretStars(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for _, r := range value {
		if r == '\n' || r == '\r' {
			out.WriteRune(r)
			continue
		}
		out.WriteByte('*')
	}
	return out.String()
}

// Start and End are byte offsets into the original message.
func (r Range) Start() int { return r.start }
func (r Range) End() int   { return r.end }

package workflowui

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The `/` menu ranks through the shared text-search rule
// (util/text-search/src/index.ts): each query term scores by its best tier, a
// fuzzy-key prefix, then a fuzzy-key substring, then a fuzzy subsequence that
// starts at a word start, and equal scores keep the list's own order. ui-skill
// indexes names only (ui-skill/src/client/index.ts:177), so this file implements
// the fuzzy-key half of that rule.
//
// Fidelity: the tier order is exact. Inside the subsequence tier the official
// rule orders by fuzzysort's own score, a JavaScript library this port does not
// carry; subsequenceScore is a documented approximation (matched span and
// adjacency), so two subsequence hits that fuzzysort would order differently can
// swap. A prefix or substring hit always outranks a subsequence hit, which is
// the ordering the visible product depends on.
const (
	// fuzzyPrefixScore is a query term that prefixes a name.
	fuzzyPrefixScore = 4.0
	// fuzzySubstringScore is a query term inside a name.
	fuzzySubstringScore = 3.0
	// fuzzySubsequenceScore is the base of a word-start subsequence hit; its
	// fuzzysort score in [0, 1) rides on top.
	fuzzySubsequenceScore = 2.0
)

// strokedLetters maps the letters whose stroke Unicode decomposition leaves
// intact onto their base letter, as the shared rule does
// (util/text-search/src/index.ts:86-90).
var strokedLetters = map[rune]rune{
	'ø': 'o', 'Ø': 'O', 'ł': 'l', 'Ł': 'L', 'đ': 'd', 'Đ': 'D', 'ð': 'd',
	'Ð': 'D', 'ı': 'i', 'ħ': 'h', 'Ħ': 'H', 'ŧ': 't', 'Ŧ': 'T',
}

// stripText is the width- and diacritic-insensitive form that keeps case, so
// camel-case humps survive as word starts
// (util/text-search/src/index.ts:92-97).
func stripText(value string) string {
	if isPrintableASCII(value) {
		return value
	}
	decomposed := norm.NFKD.String(value)
	stripped := strings.Map(func(r rune) rune {
		if r >= 0x0300 && r <= 0x036f {
			return -1
		}
		return r
	}, decomposed)
	composed := norm.NFKC.String(stripped)
	return strings.Map(func(r rune) rune {
		if base, ok := strokedLetters[r]; ok {
			return base
		}
		return r
	}, composed)
}

// foldText is the case-, width- and diacritic-insensitive form used for the
// substring tiers.
func foldText(value string) string {
	return strings.ToLower(stripText(value))
}

// isPrintableASCII reports whether every byte is printable ASCII, the fast path
// of stripText.
func isPrintableASCII(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] > 0x7e {
			return false
		}
	}
	return true
}

// isWordRune is `[\p{L}\p{N}]`.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

// isUnspacedRune reports whether r belongs to a script written without spaces
// between words, where every character starts a word.
func isUnspacedRune(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

// wordStartAt reports whether runes[index] starts a word: after a separator, at
// a camel-case hump, or in an unspaced script
// (util/text-search/src/index.ts:70-79).
func wordStartAt(runes []rune, index int) bool {
	if index <= 0 {
		return true
	}
	char, previous := runes[index], runes[index-1]
	return !isWordRune(previous) || isUnspacedRune(char) ||
		(unicode.IsUpper(char) && unicode.IsLower(previous))
}

// subsequenceScore is the approximated fuzzysort score of one term over the
// word-start subsequences of one name, in [0, 1). ok is false when no word
// start begins a subsequence match.
func subsequenceScore(term, name []rune) (score float64, ok bool) {
	if len(term) == 0 || len(name) == 0 {
		return 0, false
	}
	first := unicode.ToLower(term[0])
	best := 0.0
	matchedAny := false
	matched := make([]int, 0, len(term))
	for start := 0; start < len(name); start++ {
		if !wordStartAt(name, start) || unicode.ToLower(name[start]) != first {
			continue
		}
		matched = matched[:0]
		at := start
		complete := true
		for _, want := range term {
			lowered := unicode.ToLower(want)
			for at < len(name) && unicode.ToLower(name[at]) != lowered {
				at++
			}
			if at == len(name) {
				complete = false
				break
			}
			matched = append(matched, at)
			at++
		}
		if !complete {
			continue
		}
		span := float64(matched[len(matched)-1] - matched[0] + 1)
		gaps := span - float64(len(term))
		adjacency := 1.0
		if len(term) > 1 {
			adjacency = 1 - gaps/float64(len(term)-1)
		}
		candidate := float64(len(term)) / span * (0.4 + 0.6*adjacency)
		// A scattered subsequence scores below a contiguous one but never below
		// zero: fuzzysort scores are non-negative.
		candidate = math.Max(candidate, 0)
		if !matchedAny || candidate > best {
			best = candidate
			matchedAny = true
		}
	}
	if !matchedAny {
		return 0, false
	}
	return best, true
}

// termScore is the best score of one term over one name, or ok=false when the
// name does not match (util/text-search/src/index.ts:213-230, fuzzy keys only).
func termScore(term, folded string, runes []rune) (score float64, ok bool) {
	if at := strings.Index(folded, term); at >= 0 {
		if at == 0 {
			return fuzzyPrefixScore, true
		}
		return fuzzySubstringScore, true
	}
	if candidate, matched := subsequenceScore([]rune(term), runes); matched {
		return fuzzySubsequenceScore + math.Min(math.Max(candidate, 0), 0.99), true
	}
	return 0, false
}

// rankSkills filters and ranks the catalog for one query
// (util/text-search/src/index.ts:282-300 over names only).
//
// A blank query, or one holding only ignored marks, keeps the whole list in host
// order. Otherwise every whitespace-separated term must match the name, and
// results order by total score with host order breaking ties.
func rankSkills(skills []Skill, query string) []Skill {
	type term struct {
		folded string
	}
	terms := make([]term, 0, 4)
	for _, field := range strings.Fields(query) {
		folded := foldText(field)
		if folded == "" {
			continue
		}
		terms = append(terms, term{folded: folded})
	}
	if len(terms) == 0 {
		return append([]Skill(nil), skills...)
	}
	type ranked struct {
		index int
		score float64
	}
	hits := make([]ranked, 0, len(skills))
	for index, skill := range skills {
		folded := foldText(skill.Name)
		runes := []rune(stripText(skill.Name))
		total := 0.0
		matched := true
		for _, current := range terms {
			score, ok := termScore(current.folded, folded, runes)
			if !ok {
				matched = false
				break
			}
			total += score
		}
		if matched {
			hits = append(hits, ranked{index: index, score: total})
		}
	}
	sort.SliceStable(hits, func(left, right int) bool {
		if hits[left].score != hits[right].score {
			return hits[left].score > hits[right].score
		}
		return hits[left].index < hits[right].index
	})
	result := make([]Skill, 0, len(hits))
	for _, hit := range hits {
		result = append(result, skills[hit.index])
	}
	return result
}

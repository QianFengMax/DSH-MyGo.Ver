package userquestions

import (
	"regexp"
	"strings"
)

// recommendedSuffix is the conventional recommendation suffix an asker appends
// to an option label. It is stripped for display and never from the answer
// value (QuestionComposer.tsx:41-50).
var recommendedSuffix = regexp.MustCompile(`(?i)\s*(?:\((?:recommended|推荐)\)|（(?:recommended|推荐)）)\s*$`)

// ParseRecommendedLabel splits the conventional recommendation suffix off an
// option label (parseRecommendedLabel, QuestionComposer.tsx:45-50).
func ParseRecommendedLabel(label string) (display string, recommended bool) {
	if !recommendedSuffix.MatchString(label) {
		return label, false
	}
	return recommendedSuffix.ReplaceAllString(label, ""), true
}

// RecommendedOptions returns the implicit draft selection the user still
// submits: every marked choice of a multi-select question, or a marked first
// choice of a single-select question (recommendedOptions,
// QuestionComposer.tsx:56-60).
func RecommendedOptions(question Question) []string {
	labels := question.OptionLabels()
	if !question.MultiSelect && len(labels) > 1 {
		labels = labels[:1]
	}
	recommended := make([]string, 0, len(labels))
	for _, label := range labels {
		if _, marked := ParseRecommendedLabel(label); marked {
			recommended = append(recommended, label)
		}
	}
	return recommended
}

// InitialDrafts builds the drafts a fresh card starts with
// (QuestionComposer.tsx:183-196). recorded holds the answers of a settled call,
// which echo the question ids rather than their order; readonly marks a review
// card, whose drafts are the record itself so no live draft can surface as an
// answer.
func InitialDrafts(questions []Question, recorded []AnswerItem, readonly bool) []DraftAnswer {
	byID := make(map[string]AnswerItem, len(recorded))
	for _, item := range recorded {
		byID[item.ID] = item
	}
	drafts := make([]DraftAnswer, len(questions))
	for index, question := range questions {
		answer, answered := byID[question.ID]
		custom := answer.Custom
		selected := append([]string{}, answer.Selected...)
		if !answered {
			selected = []string{}
			if !readonly {
				selected = RecommendedOptions(question)
			}
		}
		drafts[index] = DraftAnswer{
			Selected: selected,
			Custom:   custom,
			// A recorded answer with no selection and no custom text was skipped.
			Skipped: answered && len(answer.Selected) == 0 && custom == "",
		}
	}
	return drafts
}

// NewProgress builds the drafts of a fresh request at its first question.
func NewProgress(questions []Question) DraftProgress {
	return DraftProgress{Index: 0, Drafts: InitialDrafts(questions, nil, false)}
}

// Choose applies one option click to a draft (choose,
// QuestionComposer.tsx:357-367). A multi-select question toggles the label and
// keeps the custom text; a single-select question replaces the selection with
// this label and clears the custom text. The second result reports whether the
// composer advances to the next question after a single-select choice.
func Choose(question Question, draft DraftAnswer, label string) (DraftAnswer, bool) {
	next := DraftAnswer{
		Selected: append([]string(nil), draft.Selected...),
		Custom:   draft.Custom,
		Skipped:  false,
	}
	if question.MultiSelect {
		selected := make([]string, 0, len(next.Selected)+1)
		found := false
		for _, existing := range next.Selected {
			if existing == label {
				found = true
				continue
			}
			selected = append(selected, existing)
		}
		if !found {
			selected = append(selected, label)
		}
		next.Selected = selected
		return next, false
	}
	next.Selected = []string{label}
	next.Custom = ""
	return next, true
}

// EditCustom applies one free-text edit to a draft (draftCustom,
// QuestionComposer.tsx:434-442). A multi-select draft keeps its checked
// labels; a single-select custom answer replaces its selection.
func EditCustom(question Question, draft DraftAnswer, text string) DraftAnswer {
	next := DraftAnswer{Custom: text, Skipped: false}
	if question.MultiSelect {
		next.Selected = append([]string(nil), draft.Selected...)
	}
	return next
}

// SkipDraft is the draft of an explicitly skipped question (skipQuestion,
// QuestionComposer.tsx:450-461).
func SkipDraft() DraftAnswer { return DraftAnswer{Skipped: true} }

// Answered reports whether a draft carries an answer: a selection or non-blank
// custom text (answered, QuestionComposer.tsx:369-370).
func Answered(draft DraftAnswer) bool {
	return len(draft.Selected) > 0 || strings.TrimSpace(draft.Custom) != ""
}

// Completed reports whether a draft may be submitted: answered or explicitly
// skipped (completed, QuestionComposer.tsx:372).
func Completed(draft DraftAnswer) bool { return Answered(draft) || draft.Skipped }

// BuildAnswer encodes the whole draft batch as the answer wire value
// (submitDrafts, QuestionComposer.tsx:374-395):
//
//   - a skipped question answers with an empty selection;
//   - a custom answer is trimmed, and its question keeps the checked labels
//     only when the question is multi-select (a single-select custom answer
//     replaces its selection);
//   - a question with neither is incomplete and fails the batch.
func BuildAnswer(questions []Question, drafts []DraftAnswer) (Answer, error) {
	if len(drafts) != len(questions) {
		return Answer{}, &AnswerError{Index: -1, Reason: "one draft per question is required"}
	}
	for index, draft := range drafts {
		if !Completed(draft) {
			return Answer{}, &AnswerError{Index: index, QuestionID: questions[index].ID, Reason: ReasonIncomplete}
		}
	}
	answer := Answer{Answers: make([]AnswerItem, len(questions))}
	for index, question := range questions {
		draft := drafts[index]
		if draft.Skipped {
			answer.Answers[index] = AnswerItem{ID: question.ID, Selected: []string{}}
			continue
		}
		custom := strings.TrimSpace(draft.Custom)
		item := AnswerItem{ID: question.ID}
		if custom != "" && question.MultiSelect {
			item.Selected = append([]string(nil), draft.Selected...)
		} else if custom == "" {
			item.Selected = append([]string(nil), draft.Selected...)
		}
		if custom != "" {
			item.Custom = custom
		}
		if item.Selected == nil {
			item.Selected = []string{}
		}
		answer.Answers[index] = item
	}
	if err := ValidateAnswer(questions, answer); err != nil {
		return Answer{}, err
	}
	return answer, nil
}

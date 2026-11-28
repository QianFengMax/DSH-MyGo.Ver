package userquestions

import (
	"strings"
)

// PlanReview is one request narrowed to the `plan-review` presentation intent:
// everything the decision card renders and answers with, so the panel never
// re-reads the request fields (PlanReview, contract/slots.ts:54-67).
type PlanReview struct {
	// ID is the reviewed question's id, echoed in the answer.
	ID string
	// Question is the question text, kept as the card's accessible name.
	Question string
	// Plan is the plan markdown under review (the question's detail).
	Plan string
	// CallID is the logged tool invocation used to reopen this plan.
	CallID string
	// Approve is the option that approves the plan.
	Approve Option
	// Decline is the option that declines it; nil when the asker offered no
	// other option.
	Decline *Option
}

// PlanReviewOf narrows a request to a renderable plan review, or reports false
// to leave it to the generic question flow (planReviewOf,
// contract/slots.ts:69-101).
//
// The card accepts exactly one question carrying the plan as detail and the
// named approve option, with at most one alternative and no multi-select.
// Larger choices remain in the generic question flow.
func PlanReviewOf(questions []Question) (PlanReview, bool) {
	if len(questions) != 1 {
		return PlanReview{}, false
	}
	question := questions[0]
	if question.Intent == nil || question.Intent.Kind != IntentPlanReview || question.Detail == "" {
		return PlanReview{}, false
	}
	if question.MultiSelect || len(question.Options) > 2 {
		return PlanReview{}, false
	}
	var approve *Option
	for index := range question.Options {
		if question.Options[index].Label == question.Intent.Approve {
			approve = &question.Options[index]
			break
		}
	}
	if approve == nil {
		return PlanReview{}, false
	}
	review := PlanReview{
		ID:       question.ID,
		Question: question.Question,
		Plan:     question.Detail,
		CallID:   question.Intent.CallID,
		Approve:  *approve,
	}
	for index := range question.Options {
		if question.Options[index].Label == question.Intent.Approve {
			continue
		}
		decline := question.Options[index]
		review.Decline = &decline
		break
	}
	return review, true
}

// MarkdownSummary returns the first line and the first paragraph of a markdown
// plan as plain text, for the plan card's title and description
// (PlanReviewPanel.tsx:51-55, extractMarkdownPlainText with modes
// `first-line` and `first-paragraph`). description is empty when it repeats the
// title.
func MarkdownSummary(plan string) (title, description string) {
	title = firstMarkdownLine(plan)
	paragraph := firstMarkdownParagraph(plan)
	if paragraph == title {
		paragraph = ""
	}
	return title, paragraph
}

// firstMarkdownLine returns the plain text of the first non-empty line.
func firstMarkdownLine(plan string) string {
	for _, line := range strings.Split(plan, "\n") {
		if text := markdownPlainText(line); text != "" {
			return text
		}
	}
	return ""
}

// firstMarkdownParagraph returns the plain text of the first semantic
// paragraph: leading headings are skipped, as the official extractor walks
// block nodes and returns the first `paragraph` node it meets
// (plain-text.ts:79-89,118-119).
func firstMarkdownParagraph(plan string) string {
	var paragraph []string
	for _, line := range strings.Split(plan, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") && len(paragraph) == 0 {
			continue
		}
		text := markdownPlainText(line)
		if text == "" {
			if len(paragraph) > 0 {
				break
			}
			continue
		}
		paragraph = append(paragraph, text)
	}
	return strings.Join(paragraph, " ")
}

// markdownPlainText strips the block and inline markdown markers a plan's
// summary keeps: heading, quote and list markers, fences, emphasis, code spans,
// images and links.
func markdownPlainText(line string) string {
	text := strings.TrimSpace(line)
	if text == "" || strings.HasPrefix(text, "```") || strings.HasPrefix(text, "~~~") {
		return ""
	}
	text = strings.TrimLeft(text, "#>")
	text = strings.TrimSpace(text)
	for _, marker := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(text, marker) {
			text = strings.TrimSpace(text[len(marker):])
			break
		}
	}
	text = stripOrderedListMarker(text)
	text = stripImages(text)
	text = stripLinks(text)
	text = strings.ReplaceAll(text, "`", "")
	for _, marker := range []string{"**", "__", "~~", "*", "_"} {
		text = strings.ReplaceAll(text, marker, "")
	}
	return strings.TrimSpace(text)
}

// stripOrderedListMarker removes a leading `1. ` style marker.
func stripOrderedListMarker(text string) string {
	index := 0
	for index < len(text) && text[index] >= '0' && text[index] <= '9' {
		index++
	}
	if index == 0 || index+1 >= len(text) || text[index] != '.' && text[index] != ')' {
		return text
	}
	if text[index+1] != ' ' {
		return text
	}
	return strings.TrimSpace(text[index+2:])
}

// stripImages replaces `![alt](src)` with its alt text.
func stripImages(text string) string {
	for {
		start := strings.Index(text, "![")
		if start < 0 {
			return text
		}
		end := strings.Index(text[start:], ")")
		if end < 0 {
			return text
		}
		end += start
		label := text[start+2:]
		if close := strings.Index(label, "]"); close >= 0 {
			label = label[:close]
		} else {
			label = ""
		}
		text = text[:start] + label + text[end+1:]
	}
}

// stripLinks replaces `[text](url)` with its text.
func stripLinks(text string) string {
	for {
		start := strings.Index(text, "[")
		if start < 0 {
			return text
		}
		rest := text[start:]
		close := strings.Index(rest, "](")
		if close < 0 {
			return text
		}
		end := strings.Index(rest[close:], ")")
		if end < 0 {
			return text
		}
		label := rest[1:close]
		text = text[:start] + label + rest[close+end+1:]
	}
}

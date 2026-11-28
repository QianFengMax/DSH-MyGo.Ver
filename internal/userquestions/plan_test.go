package userquestions

import "testing"

// planQuestion builds one plan-review request.
func planQuestion(options ...Option) Question {
	return Question{
		ID:       "plan",
		Question: "Review the plan",
		Detail:   "Plan the migration carefully.",
		Options:  options,
		Intent:   &Intent{Kind: IntentPlanReview, Approve: "Approve"},
	}
}

// TestPlanReviewOfNarrows covers the plan-review gate: one question carrying
// the plan as detail, the named approve option, at most one alternative, no
// multi-select (contract/slots.ts:69-101).
func TestPlanReviewOfNarrows(t *testing.T) {
	review, ok := PlanReviewOf([]Question{planQuestion(Option{Label: "Approve"}, Option{Label: "Refuse"})})
	if !ok {
		t.Fatal("a renderable plan review was declined")
	}
	if review.ID != "plan" || review.Question != "Review the plan" || review.Plan != "Plan the migration carefully." {
		t.Errorf("review = %+v", review)
	}
	if review.Approve.Label != "Approve" {
		t.Errorf("approve = %+v", review.Approve)
	}
	if review.Decline == nil || review.Decline.Label != "Refuse" {
		t.Errorf("decline = %+v, want Refuse", review.Decline)
	}

	onlyApprove, ok := PlanReviewOf([]Question{planQuestion(Option{Label: "Approve"})})
	if !ok || onlyApprove.Decline != nil {
		t.Errorf("single-option review = %+v, ok = %v", onlyApprove, ok)
	}

	declines := []struct {
		name      string
		questions []Question
	}{
		{"two questions", []Question{planQuestion(Option{Label: "Approve"}), planQuestion(Option{Label: "Approve"})}},
		{"no detail", []Question{func() Question { q := planQuestion(Option{Label: "Approve"}); q.Detail = ""; return q }()}},
		{"multi-select", []Question{func() Question { q := planQuestion(Option{Label: "Approve"}); q.MultiSelect = true; return q }()}},
		{"three options", []Question{planQuestion(Option{Label: "Approve"}, Option{Label: "Refuse"}, Option{Label: "Other"})}},
		{"approve not offered", []Question{planQuestion(Option{Label: "Yes"}, Option{Label: "No"})}},
		{"no intent", []Question{func() Question { q := planQuestion(Option{Label: "Approve"}); q.Intent = nil; return q }()}},
		{"approval intent", []Question{func() Question {
			q := planQuestion(Option{Label: "Approve"})
			q.Intent = &Intent{Kind: IntentApproval, Approve: "Approve", Reject: "Refuse"}
			return q
		}()}},
	}
	for _, test := range declines {
		t.Run(test.name, func(t *testing.T) {
			if _, ok := PlanReviewOf(test.questions); ok {
				t.Error("the generic question flow was overridden")
			}
		})
	}
}

// TestMarkdownSummary covers the plan card's first-line title and
// first-paragraph description (PlanReviewPanel.tsx:51-55).
func TestMarkdownSummary(t *testing.T) {
	plan := "# Migrate the client\n\nMove the composer to the new seat.\nKeep the answer encoding.\n\n## Later\nDone."
	title, description := MarkdownSummary(plan)
	if title != "Migrate the client" {
		t.Errorf("title = %q", title)
	}
	if description != "Move the composer to the new seat. Keep the answer encoding." {
		t.Errorf("description = %q", description)
	}
}

// TestMarkdownSummaryPlainText covers the markers the summary drops and the
// first semantic paragraph (a heading is not a paragraph,
// plain-text.ts:79-89).
func TestMarkdownSummaryPlainText(t *testing.T) {
	title, description := MarkdownSummary("> **Ship** the [fix](https://example.com) `now`\n\n- one\n- two")
	if title != "Ship the fix now" {
		t.Errorf("title = %q, want the stripped inline copy", title)
	}
	// The blockquote is the first paragraph, and it repeats the title, so the
	// description is dropped.
	if description != "" {
		t.Errorf("description = %q, want it dropped as a repeat", description)
	}
	title, description = MarkdownSummary("# Head\n\nline one\nline two\n\nlater")
	if title != "Head" || description != "line one line two" {
		t.Errorf("summary = %q/%q", title, description)
	}
	title, description = MarkdownSummary("## Same\n\nSame")
	if title != "Same" || description != "" {
		t.Errorf("repeated description = %q/%q, want it dropped", title, description)
	}
	if title, description := MarkdownSummary(""); title != "" || description != "" {
		t.Errorf("empty plan = %q/%q", title, description)
	}
}

package userquestions

import (
	"reflect"
	"testing"
)

// TestReplyPairsOf covers the late-reply payload reader
// (question-reply.ts:51-87).
func TestReplyPairsOf(t *testing.T) {
	text := `{"questions":[{"id":"profile","question":"Pick one","header":"偏好"},{"id":7,"question":"bad"}],"answers":[{"id":"profile","selected":["A",3],"custom":"note"},{"id":"detail"}]}`
	questions, answers := ReplyPairsOf(text)
	wantQuestions := []ReplyQuestion{{ID: "profile", Question: "Pick one", Header: "偏好"}}
	if !reflect.DeepEqual(questions, wantQuestions) {
		t.Errorf("questions = %#v, want %#v", questions, wantQuestions)
	}
	wantAnswers := []ReplyAnswer{{ID: "profile", Selected: []string{"A"}, Custom: "note"}}
	if !reflect.DeepEqual(answers, wantAnswers) {
		t.Errorf("answers = %#v, want %#v", answers, wantAnswers)
	}

	// A payload that is not JSON, or lacks the questions array, yields nothing.
	for _, raw := range []string{"not json", `{"answers":[]}`, `[]`} {
		if questions, answers := ReplyPairsOf(raw); len(questions) != 0 || len(answers) != 0 {
			t.Errorf("ReplyPairsOf(%q) = %#v, %#v; want empty", raw, questions, answers)
		}
	}
}

// TestReplyAnswerValues covers the display order: labels then a non-blank
// custom answer (question-reply.ts:89-100).
func TestReplyAnswerValues(t *testing.T) {
	data := ReplyData{Answers: []ReplyAnswer{
		{ID: "profile", Selected: []string{"A", "B"}, Custom: "  note  "},
		{ID: "detail", Selected: []string{}, Custom: "   "},
		{ID: "signals", Selected: []string{"Lint"}},
	}}
	if got := ReplyAnswerValues(data, "profile"); !reflect.DeepEqual(got, []string{"A", "B", "note"}) {
		t.Errorf("values = %v", got)
	}
	if got := ReplyAnswerValues(data, "detail"); len(got) != 0 {
		t.Errorf("blank custom values = %v, want empty", got)
	}
	if got := ReplyAnswerValues(data, "signals"); !reflect.DeepEqual(got, []string{"Lint"}) {
		t.Errorf("values = %v", got)
	}
	if got := ReplyAnswerValues(data, "missing"); len(got) != 0 {
		t.Errorf("missing values = %v", got)
	}
}

// TestReplyClipboardText covers the per-question clipboard blocks
// (question-reply.ts:102-121).
func TestReplyClipboardText(t *testing.T) {
	data := ReplyData{
		Questions: []ReplyQuestion{
			{ID: "profile", Question: "Pick one", Header: "偏好"},
			{ID: "detail", Question: "Anything else?"},
			{ID: "signals", Question: "Pick one"},
		},
		Answers: []ReplyAnswer{
			{ID: "profile", Selected: []string{"A"}},
			{ID: "detail", Selected: []string{}, Custom: "note"},
			{ID: "signals"},
		},
		Text: "raw text",
	}
	want := "偏好 — Pick one\n回答：A\n\nAnything else?\n回答：note\n\nPick one\n已跳过"
	if got := ReplyClipboardText(data, LangZH); got != want {
		t.Errorf("clipboard = %q\nwant %q", got, want)
	}
	if got := ReplyClipboardText(ReplyData{Text: "raw text"}, LangZH); got != "raw text" {
		t.Errorf("unreadable payload clipboard = %q, want the raw text", got)
	}
}

// TestReplyRows covers the bubble's per-pair rows.
func TestReplyRows(t *testing.T) {
	data := ReplyData{
		Questions: []ReplyQuestion{{ID: "profile", Question: "Pick one", Header: "偏好"}, {ID: "detail", Question: "Anything else?"}},
		Answers: []ReplyAnswer{
			{ID: "profile", Selected: []string{"A", "B"}},
			{ID: "detail", Selected: []string{}},
		},
	}
	rows := ReplyRows(data, LangEN)
	want := []ReplyRow{
		{Header: "偏好", Question: "Pick one", Answer: "A, B"},
		{Question: "Anything else?", Answer: "Skipped", Skipped: true},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows = %#v\nwant %#v", rows, want)
	}
}

// TestReplyTimeText covers the HH:MM formatting
// (QuestionReplyView.tsx:52).
func TestReplyTimeText(t *testing.T) {
	cases := map[int64]string{
		0:                                   "00:00",
		9*3600*1000 + 5*60*1000:             "09:05",
		23*3600*1000 + 59*60*1000 + 59*1000: "23:59",
	}
	for millis, want := range cases {
		if got := ReplyTimeText(millis); got != want {
			t.Errorf("ReplyTimeText(%d) = %q, want %q", millis, got, want)
		}
	}
}

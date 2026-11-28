package userquestions

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ReplyQuestion is one asked question as echoed in the late-reply payload
// (QuestionReplyQuestion, question-reply.ts:10-15).
type ReplyQuestion struct {
	// ID is the question id, which pairs it with its answer.
	ID string
	// Question is the question text.
	Question string
	// Header is the optional short heading.
	Header string
}

// ReplyAnswer is one structured answer as echoed in the late-reply payload
// (QuestionReplyAnswer, question-reply.ts:17-22).
type ReplyAnswer struct {
	// ID is the answered question id.
	ID string
	// Selected holds the selected option labels.
	Selected []string
	// Custom is the optional free-text answer.
	Custom string
}

// ReplyData is the presentation data of one submitted answer batch
// (QuestionReplyData, question-reply.ts:24-34).
type ReplyData struct {
	// CallID is the `ask_user_question` tool call.
	CallID string
	// Questions is the asked batch, in ask order.
	Questions []ReplyQuestion
	// Answers is the recorded batch.
	Answers []ReplyAnswer
	// Text is the model-facing text, shown when the payload is unreadable.
	Text string
	// TimeMillis is the reply's epoch milliseconds, as the session event
	// carried it.
	TimeMillis int64
}

// ReplyPairsOf reads the question and answer pairs out of the reply text at the
// conversation boundary (replyPairsOf, question-reply.ts:51-87). An unreadable
// payload yields empty lists, so the view falls back to the raw text.
func ReplyPairsOf(text string) (questions []ReplyQuestion, answers []ReplyAnswer) {
	var envelope struct {
		Questions json.RawMessage `json:"questions"`
		Answers   json.RawMessage `json:"answers"`
	}
	if err := json.Unmarshal([]byte(text), &envelope); err != nil {
		return nil, nil
	}
	var rawQuestions []json.RawMessage
	if len(envelope.Questions) > 0 {
		// A non-array questions field is as unreadable as a missing one.
		_ = json.Unmarshal(envelope.Questions, &rawQuestions)
	}
	var rawAnswers []json.RawMessage
	if len(envelope.Answers) > 0 {
		// Answers may be absent or malformed without hiding the questions.
		_ = json.Unmarshal(envelope.Answers, &rawAnswers)
	}
	for _, raw := range rawQuestions {
		var item struct {
			ID       *string `json:"id"`
			Question *string `json:"question"`
			Header   *string `json:"header"`
		}
		if err := json.Unmarshal(raw, &item); err != nil || item.ID == nil || item.Question == nil {
			continue
		}
		question := ReplyQuestion{ID: *item.ID, Question: *item.Question}
		if item.Header != nil {
			question.Header = *item.Header
		}
		questions = append(questions, question)
	}
	for _, raw := range rawAnswers {
		var item struct {
			ID       *string `json:"id"`
			Selected []any   `json:"selected"`
			Custom   *string `json:"custom"`
		}
		if err := json.Unmarshal(raw, &item); err != nil || item.ID == nil || item.Selected == nil {
			continue
		}
		answer := ReplyAnswer{ID: *item.ID}
		for _, label := range item.Selected {
			if text, ok := label.(string); ok {
				answer.Selected = append(answer.Selected, text)
			}
		}
		if item.Custom != nil {
			answer.Custom = *item.Custom
		}
		answers = append(answers, answer)
	}
	return questions, answers
}

// ReplyAnswerValues returns one question's answer values in display order: the
// selected option labels followed by a non-blank custom answer
// (replyAnswerValues, question-reply.ts:89-100). It is empty when the user
// skipped that question.
func ReplyAnswerValues(data ReplyData, id string) []string {
	for _, answer := range data.Answers {
		if answer.ID != id {
			continue
		}
		values := append([]string(nil), answer.Selected...)
		if custom := strings.TrimSpace(answer.Custom); custom != "" {
			values = append(values, custom)
		}
		return values
	}
	return nil
}

// ReplyClipboardText is the clipboard text of one answer batch: every question
// with the answer the user gave, without question details or unselected options
// (replyClipboardText, question-reply.ts:102-121). It falls back to the
// model-facing text when the payload listed no questions.
func ReplyClipboardText(data ReplyData, lang Language) string {
	if len(data.Questions) == 0 {
		return data.Text
	}
	blocks := make([]string, 0, len(data.Questions))
	for _, question := range data.Questions {
		values := ReplyAnswerValues(data, question.ID)
		heading := question.Question
		if question.Header != "" && question.Header != question.Question {
			heading = question.Header + " — " + question.Question
		}
		answer := Translate(lang, KeyReplySkipped)
		if len(values) > 0 {
			answer = Translate(lang, KeyReplyAnswer) + strings.Join(values, ", ")
		}
		blocks = append(blocks, heading+"\n"+answer)
	}
	return strings.Join(blocks, "\n\n")
}

// ReplyRow is one question-and-answer pair as the bubble renders it.
type ReplyRow struct {
	// Header is the short heading, empty when the question has none.
	Header string
	// Question is the question text.
	Question string
	// Answer is the joined answer values, or the localized skip note.
	Answer string
	// Skipped reports that the answer was empty.
	Skipped bool
}

// ReplyRows lays the recorded batch out for rendering, one row per question
// (QuestionReplyBubble, QuestionReplyView.tsx:26-61).
func ReplyRows(data ReplyData, lang Language) []ReplyRow {
	rows := make([]ReplyRow, 0, len(data.Questions))
	for _, question := range data.Questions {
		values := ReplyAnswerValues(data, question.ID)
		row := ReplyRow{Header: question.Header, Question: question.Question, Skipped: len(values) == 0}
		if row.Skipped {
			row.Answer = Translate(lang, KeyReplySkipped)
		} else {
			row.Answer = strings.Join(values, ", ")
		}
		rows = append(rows, row)
	}
	return rows
}

// ReplyTimeText renders the reply's wall-clock time as HH:MM, the shape the
// official view formats with Intl.DateTimeFormat hour/minute (hour12: false)
// (QuestionReplyView.tsx:52).
func ReplyTimeText(millis int64) string {
	seconds := millis / 1000
	hours := (seconds / 3600) % 24
	minutes := (seconds / 60) % 60
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

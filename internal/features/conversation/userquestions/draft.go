package userquestions

// DraftAnswer is one in-progress answer, including an explicit skip
// (QuestionDraftAnswer, draft-store.ts:9-16).
type DraftAnswer struct {
	// Selected holds the offered labels currently selected.
	Selected []string
	// Custom is the human-authored alternative or additional answer.
	Custom string
	// Skipped records an explicit skip of this question.
	Skipped bool
}

// WaitDisposition is the local indefinite-wait choice a draft restores
// (`progress.wait`, draft-store.ts:24-25).
type WaitDisposition string

const (
	// WaitDispositionNone restores no local wait choice.
	WaitDispositionNone WaitDisposition = ""
	// WaitDispositionEditing restores a card the user began editing; it never
	// times out.
	WaitDispositionEditing WaitDisposition = "editing"
	// WaitDispositionWaiting restores a card the user asked to wait on.
	WaitDispositionWaiting WaitDisposition = "waiting"
)

// DraftProgress is the navigation position and the drafts of one pending
// request (QuestionDraftProgress, draft-store.ts:19-26).
type DraftProgress struct {
	// Index is the current question index.
	Index int
	// Drafts holds one draft per question, in request order.
	Drafts []DraftAnswer
	// Wait is the local indefinite-wait choice restored with the draft.
	Wait WaitDisposition
}

// DraftPersistenceKey is the store's persisted key (draft-store.ts:46). The
// same string key keeps a draft across a Client restart, exactly as the
// official store's `persist` option does.
const DraftPersistenceKey = "dsh.user-questions.drafts.v1"

// DraftStore is the Session-scoped draft state of the question composer
// (createQuestionDraftStore, draft-store.ts:43-64). The Slot registry owns one
// instance per Session; nothing here is a package-global handle.
type DraftStore struct {
	progressByRequest map[string]DraftProgress
}

// NewDraftStore returns an empty store.
func NewDraftStore() *DraftStore {
	return &DraftStore{progressByRequest: map[string]DraftProgress{}}
}

// Replace stores the progress of one request, replacing its previous value
// (`replace`, draft-store.ts:48-50).
func (s *DraftStore) Replace(requestKey string, progress DraftProgress) {
	if s.progressByRequest == nil {
		s.progressByRequest = map[string]DraftProgress{}
	}
	s.progressByRequest[requestKey] = cloneProgress(progress)
}

// Clear drops one request's draft (`clear`, draft-store.ts:51-55).
func (s *DraftStore) Clear(requestKey string) {
	delete(s.progressByRequest, requestKey)
}

// Prune keeps only the drafts of the live request keys (`prune`,
// draft-store.ts:56-61).
func (s *DraftStore) Prune(keep []string) {
	live := make(map[string]struct{}, len(keep))
	for _, key := range keep {
		live[key] = struct{}{}
	}
	kept := make(map[string]DraftProgress, len(live))
	for key, progress := range s.progressByRequest {
		if _, ok := live[key]; ok {
			kept[key] = progress
		}
	}
	s.progressByRequest = kept
}

// Progress returns one request's draft.
func (s *DraftStore) Progress(requestKey string) (DraftProgress, bool) {
	progress, ok := s.progressByRequest[requestKey]
	if !ok {
		return DraftProgress{}, false
	}
	return cloneProgress(progress), true
}

// Snapshot returns a copy of every request's draft.
func (s *DraftStore) Snapshot() map[string]DraftProgress {
	snapshot := make(map[string]DraftProgress, len(s.progressByRequest))
	for key, progress := range s.progressByRequest {
		snapshot[key] = cloneProgress(progress)
	}
	return snapshot
}

// ValidProgress reports whether stored progress still describes a question
// batch of questionCount questions (isQuestionDraftProgress,
// QuestionComposer.tsx:63-76). A draft restored through this check cannot
// index past the end of the current batch.
func ValidProgress(progress DraftProgress, questionCount int) bool {
	if progress.Index < 0 || progress.Index >= questionCount {
		return false
	}
	if len(progress.Drafts) != questionCount {
		return false
	}
	switch progress.Wait {
	case WaitDispositionNone, WaitDispositionEditing, WaitDispositionWaiting:
		return true
	}
	return false
}

// cloneProgress deep-copies the selected labels so a caller's slice cannot
// mutate a stored draft.
func cloneProgress(progress DraftProgress) DraftProgress {
	drafts := make([]DraftAnswer, len(progress.Drafts))
	for index, draft := range progress.Drafts {
		drafts[index] = DraftAnswer{
			Selected: append([]string(nil), draft.Selected...),
			Custom:   draft.Custom,
			Skipped:  draft.Skipped,
		}
	}
	return DraftProgress{Index: progress.Index, Drafts: drafts, Wait: progress.Wait}
}

# WIRING — internal/userquestions

The `userquestions` package is the Go port of the official Web question plugin
`packages/client/ui-user-questions` (0.2.3-alpha.2). It owns the
`ask_user_question` card end to end — data model, card state machine, draft
store, answer encoding, both presentations, the `question` dictionaries, and
the slot registration descriptors — and owns nothing that crosses the Host
boundary. This file names what the root package must add.

Everything below is root-package work; the package itself needs no edit to be
wired.

## 1. What the package already gives you

| Official side | Go handle |
|---|---|
| `PendingQuestion` + `QuestionCardSnapshot` (contract/slots.ts:203-556) | `userquestions.PendingQuestion`, `Snapshot`, `WaitState`, `ChannelKind`, `Countdown`, `Outcome` |
| `createWaterfallRequest` (contract/slots.ts:163-201) | `NewWaterfallRequest`, `WaterfallRequest` |
| `QuestionCards` registry (client/index.ts:82-205) | `NewCards`, `Cards` |
| `createQuestionDraftStore` (draft-store.ts:43-64) | `NewDraftStore`, `DraftStore`, `DraftProgress`, `ValidProgress` |
| answer encoding (QuestionComposer.tsx:357-461) | `Choose`, `EditCustom`, `SkipDraft`, `BuildAnswer`, `ValidateAnswer` |
| recommended defaults (QuestionComposer.tsx:41-60) | `ParseRecommendedLabel`, `RecommendedOptions`, `InitialDrafts`, `NewProgress` |
| plan-review narrowing/summary (contract/slots.ts:69-101, PlanReviewPanel.tsx:51-55) | `PlanReviewOf`, `MarkdownSummary`, `RenderPlanReview` |
| late-reply payload and clipboard text (question-reply.ts:51-121) | `ReplyPairsOf`, `ReplyAnswerValues`, `ReplyClipboardText`, `ReplyRows`, `RenderReply` |
| `question` dictionaries (locales.ts:1-284) | `Translate`, `TranslateVars`, `CountdownText`, `Shared`, `Language` |
| slot registrations (client/index.ts:382-400) | `ComposerSeat`, `PlanReviewActionsSeat`, `ChatNodeSeat`, `Seats`, `ComposerRegistration`, `ChatNodeRegistration`, `SelectPendingQuestion` |
| `QuestionComposer.module.css`, `PlanReviewPanel.module.css`, `QuestionReplyView.module.css` | `style.go` constants (`FramePaddingTop` … `ReplyActionGlyph`, `ResolveColors`, `ContentWidth`, `CardMaxHeight`) |
| the three rendered surfaces | `RenderCard(CardProps)`, `RenderPlanReview(PlanReviewProps)`, `RenderReply(ReplyProps)` |

## 2. Plugin body (the Go equivalent of `apply`, client/index.ts:368-404)

The root assembly needs, once per profile:

1. **Dictionaries** — `userquestions.Translate`/`Shared` already resolve the
   eight languages from package tables. If the host has its own locale service,
   register the `userquestions.Namespace` copy through it instead of calling
   `Translate` at render sites; `Languages()` and `Missing(lang)` give the
   completeness check.
2. **Draft store** — one `userquestions.NewDraftStore()` per Session, saved
   under `userquestions.DraftPersistenceKey` (`dsh.user-questions.drafts.v1`).
   The official `defineStore` `persist` option is the same string; the host's
   store engine owns persistence.
3. **Card registry** — one `userquestions.NewCards(publish)` per Client:
   ```go
   cards := userquestions.NewCards(func(card *userquestions.PendingQuestion, delegate func()) func() {
       // Publish into the host's pending-interaction registry and return the
       // withdrawal. The official registry keeps the last entry of equal
       // precedence and rejects a duplicate key; rank with card.Priority().
       return pendingInteractions.Publish(card, card.Priority(), delegate)
   })
   ```
   Call `cards.Dispose()` at plugin teardown (client/index.ts:194-204): it
   delegates every live waterfall before dropping the cards.
4. **Panels face** — the `userQuestionPanels.reveal/review` provide
   (client/index.ts:376-380) maps to `cards.Reveal(sessionID, callID)` and
   `cards.Review(sessionID, callID, questions, answers)`.
5. **Slots** — register the three seats with the host slot registry
   (`internal/slotsapi`):
   ```go
   slots.Register(userquestions.ComposerRegistration(), composerComponent)
   slots.Register(userquestions.ChatNodeRegistration(), replyNodeComponent)
   // conversation.plan-review.actions is a child seat declared by the
   // composer registration; register its occupants with:
   slots.Register(slotsapi.RegisterOptions{
       Name: userquestions.SlotPlanReviewActions,
       ID:   slotsapi.Ptr("plan-review-actions"),
       // ...
   }, planActionsComponent)
   ```
   `ComposerRegistration().Select` is `SelectPendingQuestion`; it accepts either
   a bare `*PendingQuestion` or owner props implementing
   `userquestions.PendingCarrier`.
6. **Remote Event listener** — `user-questions/request` forwarding needs a few
   lines the package cannot own because the deadline comes from the Host claim
   (client/index.ts:207-280). `QuestionRequest` and `Claim` in the sketch are
   host types, not package types:
   ```go
   func (a *desktop) forwardQuestion(sessionID string, request QuestionRequest, next func() (userquestions.Answer, error), claim *Claim) (userquestions.Answer, error) {
       card := cards.Ensure(sessionID, request.Questions, request.Wait.CallID)
       var deadline time.Time
       var hasDeadline bool
       if request.Wait.Timed && request.Wait.CallID != "" && claim != nil {
           deadline, hasDeadline = claim.Deadline()   // Host claim's remaining frame
       }
       waterfall := userquestions.NewWaterfallRequest(deadline, hasDeadline, request.Abort,
           func(channel userquestions.WaterfallChannel) { card.DetachWaterfall(channel) })
       card.AttachWaterfall(waterfall.Channel())
       answer, err := waterfall.Result()
       if waterfall.IsDelegation(err) {
           return next()
       }
       if rejection, ok := userquestions.AsRejection(err); ok {
           switch rejection.Code {
           case userquestions.CodeAborted, userquestions.CodeCancelled, userquestions.CodeTimedOut:
               return userquestions.Answer{}, rejection
           }
       }
       return answer, err
   }
   ```
   A blocking request without a call id removes its card when the waterfall
   settles (`cards.Remove(card.Key())`); a call-keyed card stays reachable from
   its tool call row.
7. **Projection mirror** — a Session's `userQuestions` projection plus the
   Inbox `user-question-reply` queue drive `SetState` and the Remote path
   (client/index.ts:286-359). For every active row whose call is not queued:
   `card := cards.Ensure(...)`, `card.AttachRPC(rpc)`,
   `card.SetState(row.State)`; rows that leave the projection remove cards no
   live waterfall owns (`cards.Remove`). `RPCChannel` is one method:
   ```go
   type questionRPC struct{ remote Remote }
   func (q questionRPC) Answer(answer userquestions.Answer) (bool, error) {
       return q.remote.UserQuestionsAnswer(sessionID, callID, answer)
   }
   ```
8. **Reply node** — the late-reply conversation node (`question-reply`,
   client/index.ts:396-400) is a host fold; feed its data through
   `userquestions.ReplyData` and render it with `RenderReply`. Parse the
   persisted payload with `ReplyPairsOf(text)` and format the clipboard text
   with `ReplyClipboardText(data, lang)`.

## 3. Driving the card from the desktop view

`RenderCard` is a pure function of `CardProps`; the root world owns:

- the **draft progress**: `progress, _ := drafts.Progress(pending.Key())`; if
  `!userquestions.ValidProgress(progress, len(questions))` start from
  `userquestions.NewProgress(questions)`. Persist every edit with
  `drafts.Replace(pending.Key(), progress)`, prune with
  `drafts.Prune(pending.LiveKeys())`, and clear on a closed card (the official
  effects at QuestionComposer.tsx:223-239).
- the **busy/feedback locals**: `busy` freezes the surface while a submission is
  in flight; `feedback` is the already-localized status line. Map the answer
  path errors to copy:
  - `AnswerError{Reason: ReasonIncomplete}` → `Translate(lang, KeyErrorIncomplete)`
  - `Answered(draft) == false` on advance → `Translate(lang, KeyErrorUnanswered)`
  - `ErrNoChannel` / `ErrNotAnswerable` → `Translate(lang, KeyErrorUnavailable)`
  - a card that flipped to `StateContinued` with a sent waterfall answer →
    `Translate(lang, KeyErrorResubmit)` (QuestionComposer.tsx:223-228)
- the **submission**:
  ```go
  answer, err := userquestions.BuildAnswer(questions, progress.Drafts)
  if err != nil { /* feedback */ }
  if err := pending.Answer(answer); err != nil { /* feedback */ }
  ```
  `BuildAnswer` is the single encoder: multi-select keeps its checked labels
  next to the custom text, a single-select custom answer replaces its
  selection, and a skipped question answers with an empty selection.
- the **navigation and dismissal callbacks**: `OnPrev`/`OnNext` move
  `progress.Index`; `OnContinue` advances or submits (`index < len-1` advances,
  otherwise submits); `OnSkip` writes `SkipDraft()` and advances or submits;
  `OnDismiss` calls `pending.Dismiss()` (hide for a call-keyed card, cancel for
  an unnamed one); `OnTakeTime` calls `pending.TakeTime()`.
- the **countdown driver**: after every publish, read
  `pending.Deadline()`; while it is set, call `pending.Tick()` on the next
  frame or at that deadline. `Tick` times the card out and rejects the
  waterfall with `ASK_TIMED_OUT`; the card then waits for the projection like a
  blocking question, so the panel stays with the submit control disabled until
  `StateContinued` plus a Remote channel re-arms it.
- the **plan presentation**: `review, ok := userquestions.PlanReviewOf(questions)`
  routes the request to `RenderPlanReview` instead of `RenderCard`; render the
  `conversation.plan-review.actions` child list through
  `PlanReviewProps.RenderActions`. `OnApprove` submits
  `Answer{Answers: []AnswerItem{{ID: review.ID, Selected: []string{review.Approve.Label}}}}`;
  `OnDiscuss` dismisses into the composer. The root's existing submitted-plan
  preview (`official_plan.go`) is a different surface and stays as it is.

## 4. Deliberate differences (no port yet)

- **Long-copy expand toggles.** The Web card clips a question at three lines and
  an option description at two, then reveals a per-copy toggle driven by CSS
  scroll timelines (QuestionComposer.tsx:530-549,602-623,
  QuestionComposer.module.css:108-167,378-457). The Go port renders the
  collapsed form only (`TitlePreviewLines`, `DescriptionLines`); there is no
  expand toggle, so `ExpandedCopy` state is absent.
- **Mirrored textarea auto-growth.** The free-text field is a fixed-height block
  capped by `FieldMaxHeight` (144 DIP) that scrolls its own content; the hidden
  height mirror is CSS-only and not reproduced
  (`QuestionComposer.module.css:506-558`).
- **`UserMessageBubble`.** The reply bubble paints the right-aligned surface over
  `Palette.BgLayer2` with `RadiusLG` because the shared bubble primitive has no
  native counterpart; copy, pairing and formatting follow the official view.
- **Request tracking in `Cards`.** The official card tracks forwarded request
  promises (`trackRequest`/`hasRequest`, client/index.ts:145-149) so
  reconciliation can tell a card whose request is still opening from one that
  is done. In this port that lifetime belongs to the host publisher/forwarder;
  `Cards` keeps the card registry, seat publication and removal.
- **Markdown rendering.** The question detail renders as plain wrapped text
  instead of the shared `MarkdownText` primitive
  (QuestionComposer.tsx:551-553); the plan card uses `MarkdownSummary` for its
  title/description and does not draw the plan body.

## 5. Verification

```powershell
$b='E:\mygo-desktop-dsh'; $env:GOTOOLCHAIN='local'; $env:GOMODCACHE="$b\.research\windows-probe\go-mod";
$env:GOCACHE="$b\.research\go-build"; $env:GOPATH="$b\.research\go-path"; $env:GOPROXY='off';
$env:TEMP="$b\.research\tmp"; $env:TMP=$env:TEMP; $env:CGO_ENABLED='0'; $env:GOOS='windows'; $env:GOARCH='amd64'
& "$b\.research\windows-probe\toolchain-950351860e524ba29a6aa554cf2e6127\go\bin\go.exe" test ./internal/userquestions -count=1
```

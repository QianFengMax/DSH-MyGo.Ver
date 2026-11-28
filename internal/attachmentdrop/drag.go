package attachmentdrop

// TokenType is the application-local drag token data type: a drag that started
// inside the application carries the original bytes behind this type instead of
// OS files (packages/util/file-drag/src/index.ts:6). The client keeps the File
// and puts only the token in the transfer (ui-file-drag/src/client/transfers.ts:149).
const TokenType = "application/x-dsh-file"

// Drop effects the official dragover listener assigns to `dataTransfer.dropEffect`
// (ui-attachment/src/client/drop-events.ts:61).
const (
	DropEffectCopy = "copy"
	DropEffectNone = "none"
)

// DragKind is one document drag event the official listeners handle
// (ui-attachment/src/client/drop-events.ts:82).
type DragKind int

const (
	// DragEnter is a `dragenter` on the document.
	DragEnter DragKind = iota
	// DragOver is a `dragover` on the document.
	DragOver
	// DragLeave is a `dragleave` on the document.
	DragLeave
	// DragDrop is a `drop` on the document.
	DragDrop
	// DragEnd is the window-level `dragend` that ends an aborted drag.
	DragEnd
)

// TargetKind reduces `event.target` to the facts the official listeners read:
// whether it is inside the composer card, and whether it is the document root
// (the only target whose dragleave can reset the counter).
type TargetKind int

const (
	// TargetDocument is anywhere on the page that is neither the root nor a
	// composer card.
	TargetDocument TargetKind = iota
	// TargetComposerCard is inside `[data-composer-card]`.
	TargetComposerCard
	// TargetRoot is `document.documentElement` or `document.body`.
	TargetRoot
)

// DataTransfer is the drag payload members the official listeners read
// (drop-events.ts:39-45, 71-79).
type DataTransfer struct {
	// Types is `dataTransfer.types` in source order.
	Types []string
	// Token is `dataTransfer.getData(TokenType)`.
	Token string
	// Files is `[...dataTransfer.files]` in source order.
	Files []File
	// Directories lists members of Files the drop entry API reports as
	// directories (drop-events.ts:10).
	Directories []File
}

// HasType reports whether the transfer carries the data type t.
func (d DataTransfer) HasType(t string) bool {
	for _, candidate := range d.Types {
		if candidate == t {
			return true
		}
	}
	return false
}

// DragEvent is one document drag event. The viewport dimensions are
// `window.innerWidth`/`innerHeight`; X and Y are the event's clientX/clientY.
type DragEvent struct {
	Kind           DragKind
	Transfer       DataTransfer
	Target         TargetKind
	X, Y           float64
	ViewportWidth  float64
	ViewportHeight float64
}

// DragResult is what the listener must do with one event, plus the batch a drop
// forwarded.
type DragResult struct {
	// PreventDefault is `event.preventDefault()`: the event is a file drag this
	// view owns, so the browser must not navigate to the dropped file.
	PreventDefault bool
	// DropEffect is the value to assign to `dataTransfer.dropEffect`; empty
	// leaves it unchanged. Only dragover carries one.
	DropEffect string
	// Active reports whether the document-level drop overlay belongs on screen.
	Active bool
	// Dropped is the dropped batch in source order, empty unless the drop was
	// accepted.
	Dropped []File
	// Directories lists members of Dropped the source identified as
	// directories.
	Directories []File
}

// Tracker is the drag state machine behind ui-attachment's document listeners:
// a nested drag counter that keeps the overlay on while a file is over any
// descendant, a viewport-edge reset for a dragleave the browser does not pair,
// and the composer-only resolution of application-local token drags.
//
// It owns no rendering and no callbacks: Handle returns what the shell must do,
// which keeps the state machine testable and independent of the UI toolkit.
type Tracker struct {
	depth    int
	active   bool
	accept   func() bool
	readFile func(token string) (File, bool)
}

// NewTracker returns a tracker that accepts drops.
func NewTracker() *Tracker { return &Tracker{} }

// SetAcceptor installs the live "may this view add attachments now" predicate
// (ComposerAttachmentsProps.canAcceptDrop, ui-attachment/src/client/drop-events.ts:25).
// A nil predicate accepts every file drag.
func (t *Tracker) SetAcceptor(accept func() bool) { t.accept = accept }

// SetApplicationFileReader installs the resolver for an application-local drag
// token (the official `readFileDrag`, drop-events.ts:29): it returns the
// retained original File for this application's current token.
func (t *Tracker) SetApplicationFileReader(read func(token string) (File, bool)) { t.readFile = read }

// CanAccept reports the current acceptance decision.
func (t *Tracker) CanAccept() bool { return t.accept == nil || t.accept() }

// Active reports whether the document-level overlay belongs on screen.
func (t *Tracker) Active() bool { return t.active }

// Depth reports the retained nested-drag count.
func (t *Tracker) Depth() int { return t.depth }

// Reset clears the counter and the overlay, as an unmatched dragleave, a drop,
// or a window dragend does.
func (t *Tracker) Reset() {
	t.depth = 0
	t.active = false
}

// Handle advances the machine by one event.
//
// The rules are the official listener bodies:
//   - a transfer is a file drag only when its types carry `Files` or the
//     application token, and a token drag counts only over a composer card
//     (drop-events.ts:39-45);
//   - dragenter prevents the default, increments the counter, and shows the
//     overlay unless the drag is application-local (lines 50-56);
//   - dragover prevents the default and reports copy or none (57-62);
//   - dragleave decrements the counter, hides the overlay at zero, and resets
//     when the pointer left the viewport over the document root (63-70);
//   - drop prevents the default, resets, and forwards the batch in source order
//     while the view accepts drops (71-81);
//   - dragend always resets (86).
func (t *Tracker) Handle(ev DragEvent) DragResult {
	result := DragResult{Active: t.active}
	switch ev.Kind {
	case DragEnd:
		t.Reset()
		result.Active = false
		return result
	case DragEnter:
		if !t.isFileDrag(ev) {
			return result
		}
		result.PreventDefault = true
		t.depth++
		if !ev.Transfer.HasType(TokenType) {
			t.active = true
		}
	case DragOver:
		if !t.isFileDrag(ev) {
			return result
		}
		result.PreventDefault = true
		if t.CanAccept() {
			result.DropEffect = DropEffectCopy
		} else {
			result.DropEffect = DropEffectNone
		}
	case DragLeave:
		if !t.isFileDrag(ev) {
			return result
		}
		if t.depth > 0 {
			t.depth--
		}
		if t.depth == 0 {
			t.active = false
		}
		leftViewport := ev.X <= 0 || ev.Y <= 0 || ev.X >= ev.ViewportWidth || ev.Y >= ev.ViewportHeight
		if ev.Target == TargetRoot && leftViewport {
			t.Reset()
		}
	case DragDrop:
		if !t.isFileDrag(ev) {
			return result
		}
		result.PreventDefault = true
		t.Reset()
		result.Active = false
		if !t.CanAccept() {
			return result
		}
		files := t.droppedFiles(ev.Transfer)
		if len(files) == 0 {
			return result
		}
		result.Dropped = files
		result.Directories = FilterDirectories(ev.Transfer.Directories, files)
	}
	result.Active = t.active
	return result
}

// Observe drives the machine from a host that can only report whether files are
// over the page right now, such as mygo's per-frame
// `ui.Element.FileDragOver()`. It returns whether the overlay state changed and
// is not meant to be mixed with Handle on the same host.
func (t *Tracker) Observe(present bool) bool {
	changed := t.active != present
	t.active = present
	if present {
		if t.depth < 1 {
			t.depth = 1
		}
	} else {
		t.depth = 0
	}
	return changed
}

// isFileDrag is the official `fileTransfer` predicate: the transfer must carry
// `Files` or the application token, and a token drag is only meaningful over a
// composer card.
func (t *Tracker) isFileDrag(ev DragEvent) bool {
	if !ev.Transfer.HasType("Files") && !ev.Transfer.HasType(TokenType) {
		return false
	}
	if ev.Transfer.HasType(TokenType) && ev.Target != TargetComposerCard {
		return false
	}
	return true
}

// droppedFiles resolves the batch of one accepted drop: an application-local
// token yields its retained original file, anything else yields the dropped
// files in source order.
func (t *Tracker) droppedFiles(transfer DataTransfer) []File {
	if transfer.HasType(TokenType) {
		if t.readFile == nil {
			return nil
		}
		file, ok := t.readFile(transfer.Token)
		if !ok {
			return nil
		}
		return []File{file}
	}
	return append([]File(nil), transfer.Files...)
}

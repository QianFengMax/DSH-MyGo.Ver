package attachmentdrop

import (
	"errors"
	"sync"
)

// Batch is one ordered set of files that passed validation and may enter the
// composer: Files is the whole batch in source order, including directory
// members, and Directories marks the members the drop or paste source identified
// as directories. The composer turns a directory into a reference chip instead
// of an upload (ui-conversation/src/client/apply.ts:504-524).
type Batch struct {
	Files       []File
	Directories []File
}

// Host is the complete dependency surface between this package and the
// application: whether a document-level file drop may add attachments now, and
// the callback that accepts one validated batch.
//
// It is intentionally narrower than the official Cordis context. Everything
// else the official intake reads arrives through Facts and the queue's
// Submitter, and nothing here imports the root package or mygo.
type Host interface {
	// CanAcceptDrop reports whether a document-level file drop may add
	// attachments now (ComposerAttachmentsProps.canAcceptDrop,
	// ui-conversation/src/client/skeleton/InputBar.tsx:277).
	CanAcceptDrop() bool
	// SubmitBatch accepts one validated batch in source order. A non-nil error
	// means the composer refused it, which the official addFiles path announces
	// as the blocked-drop copy (apply.ts:529-532).
	SubmitBatch(batch Batch) error
}

// Facts reports the composer state the official intake pre-check reads besides
// the files themselves. Both fields are optional.
type Facts struct {
	// Images reports the image drafts already in the rail and their total byte
	// length (InputBar.tsx:259-267).
	Images func() (count int, bytes int64)
	// Continuable reports a subagent continuation composer, which accepts
	// images only (InputBar.tsx:251-255).
	Continuable func() bool
}

// Options configures one Intake.
type Options struct {
	// Limits is the attachment policy; the zero value means DefaultLimits.
	Limits Limits
	// Catalog is the copy language; nil means Chinese.
	Catalog *Catalog
	// Concurrency is the upload limit; zero means DefaultConcurrency.
	Concurrency int
	// Submit uploads one queued file; it is required.
	Submit Submitter
	// Facts supplies the composer state the pre-check needs; nil reports no
	// existing images and an ordinary Session.
	Facts Facts
}

// ErrNoHost reports a nil Host.
var ErrNoHost = errors.New("attachmentdrop: intake needs a host")

// ErrNoSubmitter reports a nil Options.Submit.
var ErrNoSubmitter = errors.New("attachmentdrop: intake needs an upload submitter")

// Overlay is the document-level drop invitation the shell draws
// (ui-attachment/src/client/ComposerAttachments.tsx:56). It is decoration only:
// the page keeps receiving drag events, so the tracker's counter stays
// balanced.
type Overlay struct {
	// Active reports whether a file drag is over the page.
	Active bool
	// Disabled reports that drops are refused right now; the shell draws the
	// blocked illustration and omits Desc.
	Disabled bool
	// Title is the invitation or the refusal headline.
	Title string
	// Desc is the limits line, empty when drops are refused or the deployment
	// publishes no image limits.
	Desc string
}

// Notice is one transient refusal the shell shows, replacing the official toast
// fed by the drag failure source (ui-file-drag/src/client/index.ts:38,
// feedback.tsx:23). Sequence lets a fresh refusal restart the toast lifetime.
type Notice struct {
	Text     string
	Key      Key
	Sequence int
}

// Intake is the shell-facing composer intake: it owns the drag state machine,
// the validator, the upload queue, and the paste route, and it exposes the
// overlay and the last refusal for rendering.
type Intake struct {
	host      Host
	facts     Facts
	validator *Validator
	catalog   *Catalog
	tracker   *Tracker
	queue     *Queue
	paste     *PasteRouter

	mu        sync.Mutex
	notice    Notice
	hasNotice bool
	sequence  int
}

// NewIntake returns an intake over host.
func NewIntake(host Host, opts Options) (*Intake, error) {
	if host == nil {
		return nil, ErrNoHost
	}
	if opts.Submit == nil {
		return nil, ErrNoSubmitter
	}
	catalog := opts.Catalog
	if catalog == nil {
		catalog = Chinese()
	}
	intake := &Intake{
		host:      host,
		facts:     opts.Facts,
		validator: NewValidator(opts.Limits),
		catalog:   catalog,
		tracker:   NewTracker(),
		queue:     NewQueue(nil, opts.Concurrency, opts.Submit),
		paste:     NewPasteRouter(),
	}
	intake.tracker.SetAcceptor(host.CanAcceptDrop)
	return intake, nil
}

// Tracker exposes the drag machine for a shell that drives it directly, for
// example through an application-local token reader.
func (i *Intake) Tracker() *Tracker { return i.tracker }

// Validator exposes the validator, whose Limits the shell also uses for labels.
func (i *Intake) Validator() *Validator { return i.validator }

// Catalog is the copy language.
func (i *Intake) Catalog() *Catalog { return i.catalog }

// Queue is the upload queue behind the pending-file cards.
func (i *Intake) Queue() *Queue { return i.queue }

// Paste is the document-level paste route the shell registers its composers on.
func (i *Intake) Paste() *PasteRouter { return i.paste }

// HandleDrag advances the drag machine and, for an accepted drop, runs the same
// validation and submission path as Add. The returned result tells the shell
// whether to prevent the default and which drop effect to report.
func (i *Intake) HandleDrag(ev DragEvent) DragResult {
	result := i.tracker.Handle(ev)
	if ev.Kind == DragDrop && len(result.Dropped) > 0 {
		i.Add(result.Dropped, result.Directories)
	}
	return result
}

// Add validates one batch and submits it: the intake pre-check refuses the whole
// batch at once, a per-file failure refuses the batch before submission, and
// only an accepted batch enters the composer and the upload queue. A refused
// batch never reaches the Host; an accepted one never partially enters it.
func (i *Intake) Add(files []File, directories []File) bool {
	if len(files) == 0 {
		return false
	}
	files = append([]File(nil), files...)
	directories = FilterDirectories(directories, files)
	existingImages, existingBytes := i.existingImages()
	preflight := Preflight{
		Continuable: i.continuable(),
		Directories: directories,
		Images:      existingImages,
		ImageBytes:  existingBytes,
	}
	if rejection := i.validator.Preflight(files, preflight); rejection != nil {
		i.showNotice(*rejection)
		return false
	}
	if rejection := i.validator.ValidateBatch(files); rejection != nil {
		i.showNotice(*rejection)
		return false
	}
	batch := Batch{Files: files, Directories: directories}
	if err := i.host.SubmitBatch(batch); err != nil {
		i.showNotice(Rejection{Key: KeyDropBlocked})
		return false
	}
	uploads := make([]File, 0, len(files))
	for _, f := range files {
		if f.Dir || ContainsFile(directories, f) {
			continue
		}
		uploads = append(uploads, f)
	}
	i.queue.Add(uploads)
	return true
}

// HandlePaste routes one document paste. A routed paste reaches the elected
// composer's Add callback, which the shell points at Add.
func (i *Intake) HandlePaste(ev PasteEvent) PasteResult { return i.paste.Handle(ev) }

// Overlay resolves the current invitation from the drag state, the live
// acceptance decision, and the attachment limits.
func (i *Intake) Overlay() Overlay {
	accepting := i.host.CanAcceptDrop()
	title, desc := i.catalog.DropOverlay(accepting, i.validator.Limits())
	return Overlay{
		Active:   i.tracker.Active(),
		Disabled: !accepting,
		Title:    title,
		Desc:     desc,
	}
}

// Notice returns the last refusal, if any, for the shell's toast.
func (i *Intake) Notice() (Notice, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.notice, i.hasNotice
}

// DismissNotice retires the current refusal, as the toast's completion does.
func (i *Intake) DismissNotice() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.hasNotice = false
}

// showNotice records one refusal and restarts the toast lifetime by sequence.
func (i *Intake) showNotice(rejection Rejection) {
	text := i.catalog.Text(rejection.Key, rejection.Params)
	i.mu.Lock()
	defer i.mu.Unlock()
	i.sequence++
	i.notice = Notice{Text: text, Key: rejection.Key, Sequence: i.sequence}
	i.hasNotice = true
}

// existingImages reads the image drafts already in the rail.
func (i *Intake) existingImages() (count int, bytes int64) {
	if i.facts.Images == nil {
		return 0, 0
	}
	return i.facts.Images()
}

// continuable reads the child-prompt restriction.
func (i *Intake) continuable() bool {
	return i.facts.Continuable != nil && i.facts.Continuable()
}

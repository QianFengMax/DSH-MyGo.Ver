package attachmentdrop

// Clipboard is the paste payload the official route reads
// (ui-conversation/src/client/input/file-intake.ts:21).
type Clipboard struct {
	// Items is `clipboardData.items` in source order.
	Items []PasteItem
}

// PasteItem is one clipboard item: `kind` is `file` or `string`, `File` is
// `getAsFile()`, and Directory is `webkitGetAsEntry()?.isDirectory === true`.
type PasteItem struct {
	Kind      string
	File      *File
	Directory bool
}

// ClipboardFiles extracts the pasted files in clipboard order and the members
// the entry API reports as directories
// (ui-conversation/src/client/input/file-intake.ts:21).
func ClipboardFiles(clipboard Clipboard) (files, directories []File) {
	for _, item := range clipboard.Items {
		if item.Kind != "file" || item.File == nil {
			continue
		}
		file := *item.File
		files = append(files, file)
		if item.Directory {
			directories = append(directories, file)
		}
	}
	return files, directories
}

// PasteEvent is one document paste the route may take. Prevented is
// `event.defaultPrevented` (an editor or an earlier handler consumed it) and
// OriginEditable is whether the first element of `event.composedPath()` matches
// the official EDITABLE selector: an input, textarea, select, or contenteditable
// other than `contenteditable="false"`
// (ui-conversation/src/client/input/file-intake.ts:14, 66-70).
type PasteEvent struct {
	Prevented      bool
	OriginEditable bool
	Clipboard      *Clipboard
}

// PasteResult is what one paste routed to.
type PasteResult struct {
	// Handled reports that the route took the paste and the shell must call
	// `event.preventDefault()`.
	Handled bool
	// TargetID is the composer that received the files; empty when none did.
	TargetID string
	// Files and Directories are the extracted batch, in clipboard order.
	Files       []File
	Directories []File
}

// PasteTarget is one mounted composer the document paste route may address.
// All state is read at paste time, so the shell keeps these callbacks bound to
// the live view instead of copying DOM facts into the router.
type PasteTarget struct {
	// ID identifies the composer occurrence.
	ID string
	// Primary marks the main Conversation's composer, the fallback of an
	// unaddressed paste.
	Primary bool
	// Focused marks a composer whose card already contains focus at
	// registration time, which the official route adopts
	// (file-intake.ts:89).
	Focused bool
	// Addressable reports a connected card that is not inside a hidden or inert
	// subtree and, when a foreground modal is open, is inside it
	// (file-intake.ts:46-51).
	Addressable func() bool
	// Accepts reports whether this composer may add files now.
	Accepts func() bool
	// Add submits the extracted batch; the composer validates it through the
	// same intake path as a drop.
	Add func(files, directories []File)
}

// PasteRouter is the document-level paste route shared by the composers of one
// plugin instance. A file paste outside an editable control addresses at most
// one composer: the one that most recently held focus while it can accept
// files, otherwise the main Conversation's composer while it can
// (file-intake.ts:1-9, 52-56).
type PasteRouter struct {
	targets []*PasteTarget
	focused string
}

// NewPasteRouter returns an empty route.
func NewPasteRouter() *PasteRouter { return &PasteRouter{} }

// Register adds one composer and returns its disposer. Registering a target
// that already holds focus adopts it, and the disposer is idempotent.
func (r *PasteRouter) Register(target *PasteTarget) func() {
	if target == nil {
		return func() {}
	}
	r.targets = append(r.targets, target)
	if target.Focused {
		r.focused = target.ID
	}
	disposed := false
	return func() {
		if disposed {
			return
		}
		disposed = true
		for i, candidate := range r.targets {
			if candidate == target {
				r.targets = append(r.targets[:i], r.targets[i+1:]...)
				break
			}
		}
		if r.focused == target.ID {
			r.focused = ""
		}
	}
}

// SetFocus records the composer that most recently held focus; an empty id
// clears it, as focus landing outside every composer card does
// (file-intake.ts:59-64, 92-93).
func (r *PasteRouter) SetFocus(id string) { r.focused = id }

// Handle routes one paste. It leaves the paste untouched when an earlier
// handler or an editable control consumed it, when the payload has no file
// item, or when no composer may accept files now
// (file-intake.ts:65-77, 162-177).
func (r *PasteRouter) Handle(ev PasteEvent) PasteResult {
	if ev.Prevented || ev.Clipboard == nil || ev.OriginEditable {
		return PasteResult{}
	}
	files, directories := ClipboardFiles(*ev.Clipboard)
	if len(files) == 0 {
		return PasteResult{}
	}
	target := r.addressee()
	if target == nil {
		return PasteResult{}
	}
	target.Add(files, directories)
	return PasteResult{
		Handled:     true,
		TargetID:    target.ID,
		Files:       files,
		Directories: directories,
	}
}

// addressee elects the one composer a paste addresses: the focused composer
// when it is addressable and accepting, otherwise the first accepting main
// composer.
func (r *PasteRouter) addressee() *PasteTarget {
	for _, target := range r.targets {
		if target.ID == r.focused && target.addressable() && target.accepts() {
			return target
		}
	}
	for _, target := range r.targets {
		if target.Primary && target.addressable() && target.accepts() {
			return target
		}
	}
	return nil
}

// addressable reports whether the target may receive a paste.
func (t *PasteTarget) addressable() bool {
	return t.Addressable == nil || t.Addressable()
}

// accepts reports whether the target may add files now.
func (t *PasteTarget) accepts() bool {
	return t.Accepts == nil || t.Accepts()
}

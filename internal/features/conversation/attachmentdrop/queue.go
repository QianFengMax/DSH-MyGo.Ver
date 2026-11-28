package attachmentdrop

import (
	"context"
	"errors"
	"strconv"
	"sync"
)

// DefaultConcurrency is the upload concurrency the client uses while the Host
// sends no limit (ui-conversation/src/client/service.ts:153). A file draft's
// upload starts as soon as it is added, in add order, at most this many at once.
const DefaultConcurrency = 2

// Status is the upload lifecycle of one queued draft (`DraftFileUpload`,
// ui-conversation/src/client/contract/slots.ts:67).
type Status int

const (
	// StatusUploading is `{ status: 'uploading', loaded, total? }`.
	StatusUploading Status = iota
	// StatusReady is `{ status: 'ready', receiptId, file? }`.
	StatusReady
	// StatusError is `{ status: 'error', message, reason? }`.
	StatusError
)

// Receipt is the durable reference one upload returns: the official
// `FileUploadValue` or `ImageUploadValue` staged under a receipt id
// (file-upload/src/types.ts:15-27). A file receipt carries a sanitized leaf
// name and byte length; an image receipt carries the normalized raster.
type Receipt struct {
	ReceiptID    string
	AttachmentID string
	Name         string
	Bytes        int64
	MediaType    string
	Width        int
	Height       int
}

// Upload is one draft's live upload state, a value snapshot of the queue.
type Upload struct {
	// ID identifies the draft entry; it is unique per added file.
	ID string
	// File is the queued file.
	File File
	// Status is the current lifecycle state.
	Status Status
	// Loaded is the byte count reported so far.
	Loaded int64
	// Total is the byte count when the reporter knew it; zero means unknown.
	Total int64
	// Receipt is set once Status is StatusReady.
	Receipt Receipt
	// Message is the transport or refusal message of StatusError.
	Message string
	// Reason is the Host refusal code of StatusError; a non-empty reason means
	// retrying the same bytes cannot succeed
	// (ui-conversation/src/client/service.ts:424).
	Reason string
}

// Refusal is a Host refusal that carries the attachment reason code, the
// `session/attachment-invalid` / `subagent/attachment-invalid` failure whose
// `details.reason` the client keeps on the failed draft
// (file-upload/src/index.ts:243, ui-conversation/src/client/service.ts:425).
// The queue marks such an upload non-retryable.
type Refusal struct {
	Message string
	Reason  string
}

// Error implements error.
func (r *Refusal) Error() string {
	if r.Message != "" {
		return r.Message
	}
	return "attachment refused: " + r.Reason
}

// Submitter performs one upload and reports monotone byte progress. It is the
// shell's adapter over the official browser upload service: a Blob body posts
// to the raw route with progress, exact bytes use the Remote fallback
// (file-upload/src/client/runtime.ts:192-212). Returning a *Refusal makes the
// failure final; any other error stays retryable.
type Submitter func(ctx context.Context, file File, progress func(loaded, total int64)) (Receipt, error)

// Queue is the pending-upload queue of one composer: FIFO order, bounded
// concurrency, byte progress, retry, removal with cancellation, and intake
// dedup.
//
// Dedup deviates from the official client on purpose. The official client mints
// a fresh draft id per added File and lets the Host's content-addressed store
// collapse identical bytes under one SHA-256 attachment id
// (attachment/src/types.ts:39); adding the same file twice therefore stages two
// receipts for one object. Here the queue is the receipt registry, so adding a
// file whose intake identity (File.Key) is already queued returns it as a
// duplicate instead of staging it again.
type Queue struct {
	mu       sync.Mutex
	cond     *sync.Cond
	ctx      context.Context
	submit   Submitter
	limit    int
	entries  []*entry
	byKey    map[string]*entry
	waiting  []*entry
	running  int
	sequence int
}

// entry is the mutable queue record behind one Upload snapshot.
type entry struct {
	id      string
	file    File
	status  Status
	loaded  int64
	total   int64
	receipt Receipt
	message string
	reason  string
	attempt int
	removed bool
	cancel  context.CancelFunc
}

// NewQueue returns a queue that starts at most concurrency uploads at once,
// DefaultConcurrency when concurrency is not positive. The context bounds every
// upload the queue starts.
func NewQueue(ctx context.Context, concurrency int, submit Submitter) *Queue {
	if ctx == nil {
		ctx = context.Background()
	}
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	queue := &Queue{
		ctx:    ctx,
		submit: submit,
		limit:  concurrency,
		byKey:  map[string]*entry{},
	}
	queue.cond = sync.NewCond(&queue.mu)
	return queue
}

// Add queues files in source order and returns the ids of the entries it
// created plus the files it skipped as duplicates. It starts uploads while
// concurrency is free.
func (q *Queue) Add(files []File) (added []string, duplicates []File) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, file := range files {
		key := file.Key()
		if _, ok := q.byKey[key]; ok {
			duplicates = append(duplicates, file)
			continue
		}
		q.sequence++
		record := &entry{
			id:     "upload-" + strconv.Itoa(q.sequence),
			file:   file,
			status: StatusUploading,
		}
		q.entries = append(q.entries, record)
		q.byKey[key] = record
		q.waiting = append(q.waiting, record)
		added = append(added, record.id)
	}
	q.pumpLocked()
	return added, duplicates
}

// Uploads returns every live entry in add order.
func (q *Queue) Uploads() []Upload {
	q.mu.Lock()
	defer q.mu.Unlock()
	uploads := make([]Upload, 0, len(q.entries))
	for _, record := range q.entries {
		uploads = append(uploads, record.snapshot())
	}
	return uploads
}

// Upload returns one entry's state.
func (q *Queue) Upload(id string) (Upload, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	record := q.findLocked(id)
	if record == nil {
		return Upload{}, false
	}
	return record.snapshot(), true
}

// Remove drops one draft and cancels its active upload. Removing an unknown id
// is a no-op.
func (q *Queue) Remove(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	record := q.findLocked(id)
	if record == nil {
		return
	}
	record.removed = true
	if record.cancel != nil {
		record.cancel()
	}
	delete(q.byKey, record.file.Key())
	for i, candidate := range q.entries {
		if candidate == record {
			q.entries = append(q.entries[:i], q.entries[i+1:]...)
			break
		}
	}
	for i, candidate := range q.waiting {
		if candidate == record {
			q.waiting = append(q.waiting[:i], q.waiting[i+1:]...)
			break
		}
	}
	q.cond.Broadcast()
}

// Retry restarts one failed upload. A refused upload is not retryable because
// the same bytes cannot succeed (ui-conversation/src/client/service.ts:424).
func (q *Queue) Retry(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	record := q.findLocked(id)
	if record == nil || record.status != StatusError || record.reason != "" {
		return false
	}
	record.status = StatusUploading
	record.loaded = 0
	record.total = 0
	record.message = ""
	q.waiting = append(q.waiting, record)
	q.pumpLocked()
	return true
}

// SetConcurrency changes the upload limit; a raised limit starts queued uploads
// at once, as the official live limit does
// (ui-conversation/src/client/service.ts:193).
func (q *Queue) SetConcurrency(concurrency int) {
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.limit = concurrency
	q.pumpLocked()
}

// Pending reports whether any upload is queued or running, the official
// `uploadsPending`.
func (q *Queue) Pending() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.waiting) > 0 || q.running > 0
}

// Wait blocks until no upload is queued or running. It exists for ordering
// around a shutdown and for tests; a UI keeps rendering Uploads instead.
func (q *Queue) Wait() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.waiting) > 0 || q.running > 0 {
		q.cond.Wait()
	}
}

// findLocked returns the entry of id.
func (q *Queue) findLocked(id string) *entry {
	for _, record := range q.entries {
		if record.id == id {
			return record
		}
	}
	return nil
}

// pumpLocked starts queued uploads while concurrency is free.
func (q *Queue) pumpLocked() {
	for q.running < q.limit && len(q.waiting) > 0 {
		record := q.waiting[0]
		q.waiting = q.waiting[1:]
		if record.removed {
			continue
		}
		q.running++
		record.attempt++
		attempt := record.attempt
		ctx, cancel := context.WithCancel(q.ctx)
		record.cancel = cancel
		record.status = StatusUploading
		go q.run(ctx, cancel, record, attempt)
	}
}

// run executes one attempt and settles the queue records it owns.
func (q *Queue) run(ctx context.Context, cancel context.CancelFunc, record *entry, attempt int) {
	var receipt Receipt
	var err error
	if q.submit == nil {
		err = errors.New("attachmentdrop: queue has no submitter")
	} else {
		receipt, err = q.submit(ctx, record.file, func(loaded, total int64) {
			q.progress(record, attempt, loaded, total)
		})
	}
	q.mu.Lock()
	q.running--
	record.cancel = nil
	if !record.removed && record.attempt == attempt {
		if err == nil {
			record.status = StatusReady
			record.receipt = receipt
			record.loaded = receipt.Bytes
			record.total = receipt.Bytes
			record.message = ""
			record.reason = ""
		} else {
			record.status = StatusError
			record.message = err.Error()
			var refusal *Refusal
			if errors.As(err, &refusal) {
				record.reason = refusal.Reason
			} else {
				record.reason = ""
			}
		}
	}
	if cancel != nil {
		cancel()
	}
	q.cond.Broadcast()
	q.pumpLocked()
	q.mu.Unlock()
}

// progress records one byte-progress report of the current attempt. A report
// from a superseded attempt, or for a removed entry, is dropped, which mirrors
// the official controller-identity check
// (ui-conversation/src/client/service.ts:395).
func (q *Queue) progress(record *entry, attempt int, loaded, total int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if record.removed || record.attempt != attempt || record.status != StatusUploading {
		return
	}
	record.loaded = loaded
	record.total = total
}

// snapshot copies one entry into the read-only Upload value.
func (e *entry) snapshot() Upload {
	return Upload{
		ID:      e.id,
		File:    e.file,
		Status:  e.status,
		Loaded:  e.loaded,
		Total:   e.total,
		Receipt: e.receipt,
		Message: e.message,
		Reason:  e.reason,
	}
}

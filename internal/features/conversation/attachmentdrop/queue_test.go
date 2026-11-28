package attachmentdrop

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// waitFor polls cond until it holds or the deadline expires.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// okSubmitter returns a ready receipt immediately after reporting full progress.
func okSubmitter() Submitter {
	return func(_ context.Context, file File, progress func(loaded, total int64)) (Receipt, error) {
		progress(file.Size, file.Size)
		return Receipt{ReceiptID: "receipt-" + file.Name, AttachmentID: "attachment-" + file.Name, Name: file.Name, Bytes: file.Size}, nil
	}
}

// The intake queue keeps one entry per file identity, where the official Host
// dedups only the stored bytes (attachment/attachment/src/types.ts:39).
func TestQueueDeduplicatesRepeatedIntake(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	queue := NewQueue(ctx, 2, okSubmitter())
	paper := plainFile("paper.pdf", 3)
	added, duplicates := queue.Add([]File{paper, paper, plainFile("notes.txt", 4)})
	if len(added) != 2 {
		t.Fatalf("added = %v", added)
	}
	if len(duplicates) != 1 || duplicates[0].Name != "paper.pdf" {
		t.Fatalf("duplicates = %+v", duplicates)
	}
	queue.Wait()
	uploads := queue.Uploads()
	if len(uploads) != 2 || uploads[0].File.Name != "paper.pdf" || uploads[1].File.Name != "notes.txt" {
		t.Fatalf("uploads = %+v", uploads)
	}
	for _, upload := range uploads {
		if upload.Status != StatusReady || upload.Receipt.ReceiptID != "receipt-"+upload.File.Name {
			t.Fatalf("upload = %+v", upload)
		}
	}
	// Removing the entry retires its identity, so the same file can be added
	// again after the user removed it.
	queue.Remove(uploads[0].ID)
	if added, _ := queue.Add([]File{paper}); len(added) != 1 {
		t.Fatalf("re-add after remove = %v", added)
	}
	queue.Wait()
}

// With one slot the uploads start in add order (ui-conversation/src/client/service.ts:448-460).
func TestQueueKeepsAddOrderAtConcurrencyOne(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan string, 4)
	gate := make(chan struct{}, 4)
	submit := func(ctx context.Context, file File, _ func(loaded, total int64)) (Receipt, error) {
		started <- file.Name
		select {
		case <-gate:
		case <-ctx.Done():
			return Receipt{}, ctx.Err()
		}
		return Receipt{ReceiptID: "receipt-" + file.Name, Name: file.Name, Bytes: file.Size}, nil
	}
	queue := NewQueue(ctx, 1, submit)
	queue.Add([]File{
		plainFile("first.pdf", 3),
		plainFile("second.pdf", 3),
		plainFile("third.pdf", 3),
	})
	for _, want := range []string{"first.pdf", "second.pdf", "third.pdf"} {
		select {
		case name := <-started:
			if name != want {
				t.Fatalf("start order = %q, want %q", name, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s did not start", want)
		}
		gate <- struct{}{}
	}
	queue.Wait()
	uploads := queue.Uploads()
	if len(uploads) != 3 {
		t.Fatalf("uploads = %+v", uploads)
	}
	for i, want := range []string{"first.pdf", "second.pdf", "third.pdf"} {
		if uploads[i].File.Name != want || uploads[i].Status != StatusReady {
			t.Fatalf("upload %d = %+v", i, uploads[i])
		}
	}
}

// A new upload starts only when a concurrency slot frees up.
func TestQueueLimitsConcurrency(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan string, 4)
	gate := make(chan struct{}, 4)
	submit := func(ctx context.Context, file File, _ func(loaded, total int64)) (Receipt, error) {
		started <- file.Name
		select {
		case <-gate:
		case <-ctx.Done():
			return Receipt{}, ctx.Err()
		}
		return Receipt{ReceiptID: "receipt-" + file.Name, Name: file.Name, Bytes: file.Size}, nil
	}
	queue := NewQueue(ctx, 2, submit)
	queue.Add([]File{
		plainFile("first.pdf", 3),
		plainFile("second.pdf", 3),
		plainFile("third.pdf", 3),
	})
	running := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case name := <-started:
			running[name] = true
		case <-time.After(2 * time.Second):
			t.Fatalf("only %d uploads started", len(running))
		}
	}
	if !running["first.pdf"] || !running["second.pdf"] {
		t.Fatalf("started = %v", running)
	}
	select {
	case name := <-started:
		t.Fatalf("%s started above the concurrency limit", name)
	case <-time.After(50 * time.Millisecond):
	}
	gate <- struct{}{}
	select {
	case name := <-started:
		if name != "third.pdf" {
			t.Fatalf("third start = %q", name)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queued upload did not start after a slot freed")
	}
	gate <- struct{}{}
	gate <- struct{}{}
	queue.Wait()
}

// One attempt's failure is retryable; a Host refusal is not, and progress from a
// superseded attempt is ignored (service.ts:382-446).
func TestQueueRetriesFailedUploadsAndIgnoresStaleProgress(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan int, 4)
	progressOf := make(chan func(loaded, total int64), 4)
	release := make(chan struct{}, 4)
	var mu sync.Mutex
	attempts := 0
	submit := func(ctx context.Context, file File, progress func(loaded, total int64)) (Receipt, error) {
		mu.Lock()
		attempts++
		attempt := attempts
		mu.Unlock()
		started <- attempt
		progressOf <- progress
		select {
		case <-release:
		case <-ctx.Done():
			return Receipt{}, ctx.Err()
		}
		if attempt == 1 {
			return Receipt{}, errors.New("network down")
		}
		return Receipt{ReceiptID: "receipt", Name: file.Name, Bytes: file.Size}, nil
	}
	queue := NewQueue(ctx, 1, submit)
	ids, _ := queue.Add([]File{plainFile("paper.pdf", 4)})
	id := ids[0]
	if attempt := <-started; attempt != 1 {
		t.Fatalf("first attempt = %d", attempt)
	}
	firstProgress := <-progressOf
	firstProgress(1, 4)
	waitFor(t, "first progress", func() bool {
		upload, _ := queue.Upload(id)
		return upload.Loaded == 1
	})
	release <- struct{}{}
	waitFor(t, "retryable error", func() bool {
		upload, _ := queue.Upload(id)
		return upload.Status == StatusError && upload.Reason == ""
	})
	if !queue.Retry(id) {
		t.Fatal("retryable failure was not retried")
	}
	if attempt := <-started; attempt != 2 {
		t.Fatalf("second attempt = %d", attempt)
	}
	secondProgress := <-progressOf
	secondProgress(2, 4)
	firstProgress(99, 99) // superseded attempt: dropped
	waitFor(t, "second progress", func() bool {
		upload, _ := queue.Upload(id)
		return upload.Loaded == 2
	})
	if upload, _ := queue.Upload(id); upload.Loaded != 2 {
		t.Fatalf("stale progress applied: %+v", upload)
	}
	secondProgress(4, 4)
	release <- struct{}{}
	queue.Wait()
	upload, _ := queue.Upload(id)
	if upload.Status != StatusReady || upload.Receipt.ReceiptID != "receipt" || upload.Loaded != 4 {
		t.Fatalf("ready = %+v", upload)
	}
	if queue.Retry(id) {
		t.Fatal("a ready upload was retried")
	}
}

// A Host refusal keeps its reason and cannot be retried, because the same bytes
// cannot succeed (ui-conversation/src/client/service.ts:424-427).
func TestQueueKeepsRefusalReasonsAndBlocksRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	submit := func(context.Context, File, func(int64, int64)) (Receipt, error) {
		return Receipt{}, &Refusal{Message: "image too wide", Reason: ReasonImageDimensionTooLarge}
	}
	queue := NewQueue(ctx, 1, submit)
	ids, _ := queue.Add([]File{imageFile("wide.png", 10)})
	queue.Wait()
	upload, _ := queue.Upload(ids[0])
	if upload.Status != StatusError || upload.Reason != ReasonImageDimensionTooLarge || upload.Message != "image too wide" {
		t.Fatalf("refusal = %+v", upload)
	}
	if queue.Retry(ids[0]) {
		t.Fatal("a refusal was retried")
	}
}

// Removing an entry cancels its active upload and forgets it.
func TestQueueRemoveCancelsTheActiveUpload(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
	submit := func(ctx context.Context, _ File, _ func(int64, int64)) (Receipt, error) {
		started <- struct{}{}
		<-ctx.Done()
		cancelled <- struct{}{}
		return Receipt{}, ctx.Err()
	}
	queue := NewQueue(ctx, 1, submit)
	ids, _ := queue.Add([]File{plainFile("slow.pdf", 3)})
	<-started
	queue.Remove(ids[0])
	if _, ok := queue.Upload(ids[0]); ok {
		t.Fatal("removed upload is still listed")
	}
	queue.Wait()
	select {
	case <-cancelled:
	default:
		t.Fatal("removal did not cancel the upload")
	}
	if queue.Pending() {
		t.Fatal("queue still pending after the upload settled")
	}
}

// Raising the concurrency starts queued uploads at once
// (ui-conversation/src/client/service.ts:193, 448-460).
func TestQueueSetConcurrencyStartsQueuedUploads(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan string, 4)
	gate := make(chan struct{}, 4)
	submit := func(ctx context.Context, file File, _ func(int64, int64)) (Receipt, error) {
		started <- file.Name
		select {
		case <-gate:
		case <-ctx.Done():
			return Receipt{}, ctx.Err()
		}
		return Receipt{ReceiptID: "r", Name: file.Name}, nil
	}
	queue := NewQueue(ctx, 1, submit)
	queue.Add([]File{plainFile("one.pdf", 1), plainFile("two.pdf", 1), plainFile("three.pdf", 1)})
	<-started
	queue.SetConcurrency(3)
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("queued upload did not start after the limit was raised")
		}
	}
	gate <- struct{}{}
	gate <- struct{}{}
	gate <- struct{}{}
	queue.Wait()
}

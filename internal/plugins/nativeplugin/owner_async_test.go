package nativeplugin

import (
	"context"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOwnerActionPromiseWritesFileAndPublishesCompletion(t *testing.T) {
	ir, _ := loadCounter(t)
	path := filepath.Join(t.TempDir(), "owner-result.txt")
	completed := false
	action := AsyncOwnerAction(func(args []any) OwnerActionTask {
		if len(args) != 2 || args[0] != "write" || args[1] != "selected-application" {
			t.Fatalf("selected arguments=%v", args)
		}
		return OwnerActionTask{Work: func(ctx context.Context) (any, error) {
			if err := os.WriteFile(path, []byte("written by owner action"), 0644); err != nil {
				return nil, err
			}
			data, err := os.ReadFile(path)
			return string(data), err
		}, Complete: func(any, error) { completed = true }}
	})
	runtime, err := New(ir, counterLogic(`function(ctx){var value=ctx.props.onAction('write','selected-application');if(!(value instanceof Promise))throw new Error('owner must return Promise');return value.then(function(result){ctx.setState(0,result)})}`), Options{OwnerProps: func(string) map[string]any { return map[string]any{"onAction": action} }})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !completed && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		view.Frame()
	}
	if !completed || !view.HasText("written by owner action") {
		t.Fatalf("completion did not reach JS UI: %v, problems=%+v", view.Texts(), runtime.Problems())
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "written by owner action" {
		t.Fatalf("real file result=%q error=%v", data, err)
	}
	if problems := nonLogProblems(runtime); len(problems) > 0 {
		t.Fatalf("problems=%+v", problems)
	}
}
func TestOwnerActionUnloadReleasesNativePendingCompletion(t *testing.T) {
	ir, _ := loadCounter(t)
	started, canceled := make(chan struct{}), make(chan struct{})
	completions := 0
	var completionError error
	action := AsyncOwnerAction(func([]any) OwnerActionTask {
		return OwnerActionTask{
			Work: func(ctx context.Context) (any, error) {
				close(started)
				<-ctx.Done()
				close(canceled)
				return nil, ctx.Err()
			},
			Complete: func(value any, err error) { completions++; completionError = err },
		}
	})
	runtime, err := New(ir, counterLogic(`function(ctx){ctx.props.onAction('open')}`), Options{OwnerProps: func(string) map[string]any { return map[string]any{"onAction": action} }})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("owner action did not start")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if completions != 1 || completionError != context.Canceled {
		t.Fatalf("native pending cleanup after VM unload: completions=%d err=%v", completions, completionError)
	}
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("owner action context survived VM unload")
	}
	if completions != 1 {
		t.Fatalf("owner action completed %d times", completions)
	}
}

func TestOwnerLifetimeSignalIsLiveStableAndDisposable(t *testing.T) {
	ir, _ := loadCounter(t)
	signal := NewLifetimeSignal()
	logic := counterLogic(`function(ctx){var signal=ctx.props.signal;globalThis.heldSignal=globalThis.heldSignal||signal;if(globalThis.heldSignal!==signal)throw Error('unstable signal');signal.onabort=function(){globalThis.onabortCalls=(globalThis.onabortCalls||0)+1};signal.addEventListener('abort',function(){var caught;try{signal.throwIfAborted()}catch(reason){caught=reason}if(caught!==signal.reason)throw Error('abort reason identity lost');ctx.setState(0,'aborted='+signal.aborted+' reason='+signal.reason)},{once:true})}`)
	runtime, err := New(ir, logic, Options{OwnerProps: func(string) map[string]any { return map[string]any{"signal": signal} }})
	if err != nil {
		t.Fatal(err)
	}
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	signal.Abort("tab closed")
	view.Frame()
	if !view.HasText("aborted=true reason=tab closed") {
		t.Fatalf("held signal did not observe close: %v, problems=%+v", view.Texts(), runtime.Problems())
	}
	if problems := nonLogProblems(runtime); len(problems) > 0 {
		t.Fatalf("problems=%+v", problems)
	}
	host := runtime.logic.(*gojaHost)
	if err := host.flight(func() error {
		_, err := host.vm.RunString("if(globalThis.onabortCalls!==1)throw Error('onabort count '+globalThis.onabortCalls)")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	signal.mu.Lock()
	listeners, faces := len(signal.listeners), len(signal.faces)
	signal.mu.Unlock()
	if listeners != 0 || faces != 0 {
		t.Fatalf("VM unload retained signal callbacks: listeners=%d faces=%d", listeners, faces)
	}
}

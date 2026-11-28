package nativeplugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type nativeFetchHTTPTestProvider struct{ base string }

func (p *nativeFetchHTTPTestProvider) PrepareNativeFetch(address, method string) (func(context.Context) (NativeFetchResult, error), error) {
	return func(ctx context.Context) (NativeFetchResult, error) {
		request, err := http.NewRequestWithContext(ctx, method, p.base+address, nil)
		if err != nil {
			return NativeFetchResult{}, err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return NativeFetchResult{}, err
		}
		defer response.Body.Close()
		var body any
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			return NativeFetchResult{}, err
		}
		return NativeFetchResult{Status: response.StatusCode, Body: body}, nil
	}, nil
}
func nativeFetchWaitText(t *testing.T, view *ui.Tester, runtime *Runtime, text string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !view.HasText(text) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		view.Frame()
	}
	if !view.HasText(text) {
		t.Fatalf("fetch outcome not visible: want %q, got %v; problems %+v", text, view.Texts(), runtime.Problems())
	}
}
func TestNativeFetchResponsePassesRealHTTPMetadataToGoja(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/metadata" {
			t.Errorf("unexpected HTTP request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"id":"actual-http-result"}]`)
	}))
	defer server.Close()
	ir, _ := loadCounter(t)
	source := counterLogic(`function(ctx){return fetch('/metadata').then(function(response){if(!response.ok||response.status!==200)throw Error('response status');return response.json()}).then(function(body){if(!Array.isArray(body))throw Error('not an array');ctx.setState(0,body[0].id)})}`)
	runtime, err := New(ir, source, Options{Services: map[string]any{"nativeDocumentFetch": &nativeFetchHTTPTestProvider{server.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	nativeFetchWaitText(t, view, runtime, "actual-http-result")
	if problems := nonLogProblems(runtime); len(problems) > 0 {
		t.Fatalf("problems=%+v", problems)
	}
}
func TestNativeFetchAbortAndUnloadCancelRealHTTPRequests(t *testing.T) {
	for _, unload := range []bool{false, true} {
		t.Run(fmt.Sprint("unload=", unload), func(t *testing.T) {
			entered, canceled := make(chan struct{}), make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(entered)
				<-r.Context().Done()
				close(canceled)
			}))
			defer server.Close()
			ir, _ := loadCounter(t)
			source := counterLogic(`function(ctx){if(globalThis.cancelFetch){globalThis.cancelFetch();return}var controller=new AbortController();globalThis.cancelFetch=function(){controller.abort('tab request canceled')};fetch('/wait',{signal:controller.signal}).then(function(){ctx.setState(0,'unexpected success')},function(reason){ctx.setState(0,'rejected:'+String(reason))})}`)
			runtime, err := New(ir, source, Options{Services: map[string]any{"nativeDocumentFetch": &nativeFetchHTTPTestProvider{server.URL}}})
			if err != nil {
				t.Fatal(err)
			}
			defer runtime.Close()
			view := ui.NewTester(runtime.View, 900, 600)
			if err := view.Click("加一"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				t.Fatal("fetch never reached HTTP server")
			}
			if unload {
				if err := runtime.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := view.Click("加一"); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case <-canceled:
			case <-time.After(5 * time.Second):
				t.Fatal("HTTP request survived abort/unload")
			}
			if !unload {
				nativeFetchWaitText(t, view, runtime, "rejected:tab request canceled")
			}
			if problems := nonLogProblems(runtime); len(problems) > 0 {
				t.Fatalf("problems=%+v", problems)
			}
		})
	}
}

package main

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
)

type storageTestKeeper struct{ destroyed int }

func (k *storageTestKeeper) Destroy() { k.destroyed++ }

type storageTestCreation struct {
	keeper  *storageTestKeeper
	ready   func(error)
	stopped int
}

// Only ownership/notification logic is substituted here. These tests do not
// claim to exercise native WebView2 or prove real cookie retention.
func storageTestCache() (*browserStorageCache, *[]*storageTestCreation) {
	var creations []*storageTestCreation
	c := &browserStorageCache{}
	c.newKeeper = func(_ *desktop, s *mygo.Session, ready func(error)) (browserStorageKeeper, func(), error) {
		creation := &storageTestCreation{keeper: &storageTestKeeper{}, ready: ready}
		creations = append(creations, creation)
		return creation.keeper, func() { creation.stopped++ }, nil
	}
	return c, &creations
}

func TestBrowserStorageRetainsKeeperWhenVisibleStateDisposed(t *testing.T) {
	cache, created := storageTestCache()
	a := &desktop{window: &mygo.Window{}}
	t.Cleanup(func() { cache.dispose(a) })
	session := cache.session(a, "workspace:one")
	if !session.IsEphemeral() || session == mygo.DefaultSession() {
		t.Fatal("browser storage must be ephemeral and separate from default")
	}
	tab := browserPanelState{session: session}
	tab.dispose()
	if reopened := cache.session(a, "workspace:one"); reopened != session {
		t.Fatal("closing visible Browser state changed workspace partition")
	}
	if len(*created) != 1 || (*created)[0].keeper.destroyed != 0 {
		t.Fatal("closing visible Browser state released or replaced its main-window keeper")
	}
	if cache.session(a, "workspace:two") == session {
		t.Fatal("different workspaces shared a partition")
	}
}

func TestBrowserStorageOwnersShareScopeAndReleaseIndependently(t *testing.T) {
	cache, created := storageTestCache()
	a, b := &desktop{window: &mygo.Window{}}, &desktop{window: &mygo.Window{}}
	t.Cleanup(func() { cache.dispose(a); cache.dispose(b) })
	session := cache.session(a, "workspace:one")
	if cache.session(b, "workspace:one") != session {
		t.Fatal("same workspace in another owner did not share partition")
	}
	if len(*created) != 2 {
		t.Fatal("each native main window must retain its own hidden controller")
	}
	cache.dispose(a)
	if (*created)[0].keeper.destroyed != 1 || (*created)[1].keeper.destroyed != 0 {
		t.Fatal("disposal crossed main-window ownership")
	}
	if cache.session(b, "workspace:one") != session || len(*created) != 2 {
		t.Fatal("remaining owner lost its partition or keeper")
	}
	cache.dispose(b)
	if len(cache.scopes) != 0 || (*created)[1].keeper.destroyed != 1 {
		t.Fatal("last owner did not clear the partition and destroy its keeper")
	}
	if cache.session(b, "workspace:one") == session {
		t.Fatal("a new main-window lifetime reused disposed storage")
	}
}

func TestBrowserStorageReadyReportsControllerResultAndSupportsUnsubscribe(t *testing.T) {
	for _, wantErr := range []error{nil, errors.New("controller HRESULT 0x8000ffff")} {
		name := "ready"
		if wantErr != nil {
			name = "failed"
		}
		t.Run(name, func(t *testing.T) {
			cache, created := storageTestCache()
			a := &desktop{window: &mygo.Window{}}
			t.Cleanup(func() { cache.dispose(a) })
			session := cache.session(a, "workspace:one")
			calls, canceled := 0, 0
			cache.whenReady(a, session, func(got error) {
				calls++
				if got != wantErr {
					t.Fatalf("controller result = %v, want %v", got, wantErr)
				}
			})
			off := cache.whenReady(a, session, func(error) { canceled++ })
			off()
			if calls != 0 {
				t.Fatal("reported keeper ready before native completion")
			}
			(*created)[0].ready(wantErr)
			(*created)[0].ready(errors.New("duplicate result"))
			if calls != 1 || canceled != 0 {
				t.Fatalf("callbacks=%d canceled=%d", calls, canceled)
			}
			cache.whenReady(a, session, func(got error) {
				calls++
				if got != wantErr {
					t.Fatal("late subscriber lost controller result")
				}
			})
			if calls != 2 {
				t.Fatal("late subscriber did not observe settled state")
			}
		})
	}
}

func TestBrowserStorageDisposalCancelsPendingSubscribers(t *testing.T) {
	cache, created := storageTestCache()
	a := &desktop{window: &mygo.Window{}}
	session := cache.session(a, "workspace:one")
	calls := 0
	cache.whenReady(a, session, func(error) { calls++ })
	cache.dispose(a)
	cache.dispose(a)
	(*created)[0].ready(errors.New("late native callback"))
	if calls != 0 || (*created)[0].stopped != 1 || (*created)[0].keeper.destroyed != 1 || len(cache.scopes) != 0 {
		t.Fatalf("dispose: calls=%d stop=%d destroy=%d scopes=%d", calls, (*created)[0].stopped, (*created)[0].keeper.destroyed, len(cache.scopes))
	}
}

func TestBrowserStorageReportsImmediateCreationFailure(t *testing.T) {
	want := errors.New("cannot create hidden native webview")
	cache := &browserStorageCache{newKeeper: func(*desktop, *mygo.Session, func(error)) (browserStorageKeeper, func(), error) {
		return nil, nil, want
	}}
	a := &desktop{window: &mygo.Window{}}
	t.Cleanup(func() { cache.dispose(a) })
	session := cache.session(a, "workspace:one")
	calls := 0
	cache.whenReady(a, session, func(got error) {
		calls++
		if got != want {
			t.Fatalf("creation error=%v, want %v", got, want)
		}
	})
	if calls != 1 {
		t.Fatal("synchronous creation failure was not observable")
	}
}

func TestBrowserStorageRetriesFailureOnlyOnNextAcquisition(t *testing.T) {
	cache, created := storageTestCache()
	a := &desktop{window: &mygo.Window{}}
	t.Cleanup(func() { cache.dispose(a) })
	session := cache.session(a, "workspace:one")
	want := errors.New("controller failed")
	calls := 0
	cache.whenReady(a, session, func(got error) {
		calls++
		if got != want {
			t.Fatalf("first result = %v, want %v", got, want)
		}
	})
	(*created)[0].ready(want)
	if calls != 1 || len(*created) != 1 {
		t.Fatal("one failed request automatically retried")
	}
	if cache.session(a, "workspace:one") != session {
		t.Fatal("retry changed the workspace session")
	}
	if len(*created) != 2 || (*created)[0].keeper.destroyed != 1 || (*created)[0].stopped != 1 {
		t.Fatal("explicit retry did not replace and release failed keeper")
	}
	retried := 0
	cache.whenReady(a, session, func(got error) {
		retried++
		if got != nil {
			t.Fatalf("retry inherited stale error: %v", got)
		}
	})
	if retried != 0 {
		t.Fatal("new attempt reported an error or ready before native completion")
	}
	(*created)[0].ready(errors.New("late old callback"))
	(*created)[1].ready(nil)
	if retried != 1 {
		t.Fatalf("retry callbacks = %d, want 1", retried)
	}
}

func TestBrowserStorageCanGroupWithoutWindowThenStartKeeper(t *testing.T) {
	cache, created := storageTestCache()
	a := &desktop{}
	t.Cleanup(func() { cache.dispose(a) })
	session := cache.session(a, "workspace:one")
	if len(*created) != 0 {
		t.Fatal("window-less fixture attempted native creation")
	}
	a.window = &mygo.Window{}
	if cache.session(a, "workspace:one") != session || len(*created) != 1 {
		t.Fatal("native window attachment replaced partition or failed to start keeper")
	}
}

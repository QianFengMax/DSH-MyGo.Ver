package main

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
)

// Browser storage lives for the main window, not for any visible Browser tab.
// A real hidden controller is necessary: retaining only mygo.Session or its
// store still lets WebView2 discard InPrivate cookies with its last controller.
var browserSessions browserStorageCache

type browserStorageKeeper interface{ Destroy() }
type browserStorageKeeperFactory func(*desktop, *mygo.Session, func(error)) (browserStorageKeeper, func(), error)

type browserStorageCache struct {
	scopes    map[string]*browserStorageScope
	newKeeper browserStorageKeeperFactory
}

type browserStorageScope struct {
	session *mygo.Session
	owners  map[*desktop]*browserStorageOwner
}

type browserStorageOwner struct {
	keeper                   browserStorageKeeper
	stop                     func()
	started, ready, disposed bool
	err                      error
	waiters                  map[*browserStorageWaiter]struct{}
}

type browserStorageWaiter struct{ call func(error) }

// All cache operations and readiness callbacks run on MyGo's main thread.
// Multiple chat sessions of a workspace share the partition. Each native main
// window retains its own keeper, so closing another window cannot release it.
func (c *browserStorageCache) session(a *desktop, key string) *mygo.Session {
	if c.scopes == nil {
		c.scopes = map[string]*browserStorageScope{}
	}
	scope := c.scopes[key]
	if scope == nil {
		scope = &browserStorageScope{session: mygo.NewEphemeralSession(), owners: map[*desktop]*browserStorageOwner{}}
		c.scopes[key] = scope
	}
	owner := scope.owners[a]
	// A new explicit navigation reacquires the session. Retry a failed keeper
	// only here; reporting its result never starts another attempt by itself.
	if owner != nil && owner.ready && owner.err != nil {
		owner.dispose()
		owner = nil
	}
	if owner == nil {
		owner = &browserStorageOwner{}
		scope.owners[a] = owner
	}
	// Unit fixtures have no window; they still exercise the same scope mapping.
	if !owner.started && a.window != nil {
		owner.started = true
		makeKeeper := c.newKeeper
		if makeKeeper == nil {
			makeKeeper = newBrowserStorageKeeper
		}
		keeper, stop, err := makeKeeper(a, scope.session, owner.complete)
		owner.keeper, owner.stop = keeper, stop
		if err != nil {
			owner.complete(err)
		}
	}
	return scope.session
}

func (owner *browserStorageOwner) complete(err error) {
	if owner.disposed || owner.ready {
		return
	}
	owner.ready, owner.err = true, err
	waiters := owner.waiters
	owner.waiters = nil
	for waiter := range waiters {
		if owner.disposed {
			return
		}
		waiter.call(err)
	}
}

func (c *browserStorageCache) whenReady(a *desktop, session *mygo.Session, fn func(error)) func() {
	if fn == nil {
		return func() {}
	}
	for _, scope := range c.scopes {
		if scope.session != session {
			continue
		}
		owner := scope.owners[a]
		if owner == nil || !owner.started {
			break
		}
		if owner.ready {
			fn(owner.err)
			return func() {}
		}
		waiter := &browserStorageWaiter{call: fn}
		if owner.waiters == nil {
			owner.waiters = map[*browserStorageWaiter]struct{}{}
		}
		owner.waiters[waiter] = struct{}{}
		return func() { delete(owner.waiters, waiter) }
	}
	fn(errors.New("browser storage keeper has no native window"))
	return func() {}
}

// dispose releases only this main window's keepers. Call after disposeRightbar
// has destroyed its visible pages, before closing the desktop's native window.
// Pending readiness subscribers are canceled without calling a disposed UI.
func (c *browserStorageCache) dispose(a *desktop) {
	for key, scope := range c.scopes {
		owner := scope.owners[a]
		if owner == nil {
			continue
		}
		delete(scope.owners, a)
		if len(scope.owners) == 0 {
			delete(c.scopes, key)
		}
		owner.dispose()
	}
}

func (owner *browserStorageOwner) dispose() {
	if owner.disposed {
		return
	}
	owner.disposed = true
	owner.waiters = nil
	if owner.stop != nil {
		owner.stop()
	}
	if owner.keeper != nil {
		owner.keeper.Destroy()
		owner.keeper = nil
	}
}

// whenBrowserSessionReady observes the keeper's native controller. A nil error
// means it is alive; controller creation errors reach the callback unchanged.
// The callback runs on the main thread, immediately if already settled. The
// returned function unsubscribes, and desktop disposal cancels pending calls.
func (a *desktop) whenBrowserSessionReady(session *mygo.Session, fn func(error)) func() {
	return browserSessions.whenReady(a.rightbarWindowRoot(), session, fn)
}

func (a *desktop) disposeBrowserStorage() { browserSessions.dispose(a) }

func newBrowserStorageKeeper(a *desktop, session *mygo.Session, ready func(error)) (browserStorageKeeper, func(), error) {
	view, err := a.window.NewWebView(mygo.WebViewOptions{URL: "about:blank", Page: mygo.PageOptions{Untrusted: true, Session: session}})
	if err != nil {
		return nil, nil, err
	}
	// Never pass this view to ui.WebView. NewWebView already starts its native
	// controller; mounting controls visibility only (mygo/webview.go:99-107;
	// internal/windows/webview_embed.go:234,428). Its host owns it until shutdown.
	offTitle := view.Page().OnPageTitleUpdated(func(event *mygo.TitleEvent) { event.PreventDefault() })
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_, err := view.Page().EvalContext(ctx, "true")
		mygo.RunOnMain(func() { ready(err) })
	}()
	return view, func() { cancel(); offTitle() }, nil
}

// Package contextmenus implements the client context-menu registration and
// opening protocol exposed as ctx.contextMenus.
package contextmenus

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Scope names one legacy static menu scope.
type Scope string

const (
	ScopeSession   Scope = "session"
	ScopeWorkspace Scope = "workspace"
)

// Target is the object captured by a context-menu gesture.
type Target struct {
	Kind  string
	Value map[string]any
}

// Item is one rendered menu entry. Key and Content are aliases used by the
// official dynamic contribution form; ID and Label remain for static menus.
type Item struct {
	ID              string
	Key             string
	Label           string
	Content         string
	IconKey         string
	Icon            ui.ImageSource
	SeparatorBefore bool
	Disabled        bool
	Submenu         []Item
	Run             func(session Session)
	RunValue        func(Target) error
	FailureLabel    string
	CommandID       string
	Danger          bool
	AfterContent    bool
}

// Session is the client session scope an item may act on.
type Session interface{ SessionID() string }

// Menu is the compatibility form used by native file/session/workspace menus.
type Menu struct {
	Scope Scope
	Items []Item
}

// Contribution is the official target/id/order/resolve registration form.
// Resolve is called for each open target and observes cancel until it returns.
type Contribution struct {
	Target  string
	ID      string
	Order   int
	Resolve func(Target, <-chan struct{}) ([]Item, error)
	Observe func(func()) func()
	// ObserveTarget subscribes to inputs captured for this occurrence.
	ObserveTarget func(Target, func()) func()
	// ResolveAsync settles on the plugin execution lane without blocking the UI.
	ResolveAsync func(Target, <-chan struct{}, func([]Item, error))
}

type registration struct {
	scope Scope
	items []Item
}
type dynamicRegistration struct {
	value    Contribution
	lifetime *providerLifetime
}

// ActiveSnapshot is a copy of the currently open menu state.
type ActiveSnapshot struct {
	Target   Target
	Items    []Item
	Revision uint64
}

// Registry is the ctx.contextMenus service face.
type Registry struct {
	mu           sync.Mutex
	order        []registration
	dynamic      []dynamicRegistration
	byID         map[string]map[string]struct{}
	active       *ActiveSnapshot
	cancel       chan struct{}
	revision     uint64
	observers    map[int]func()
	nextObserver int
}

var ErrDuplicateItem = errors.New("contextmenus: duplicate item id")
var ErrCancelled = errors.New("contextmenus: menu resolution cancelled")

func New() *Registry {
	return &Registry{byID: map[string]map[string]struct{}{}, observers: map[int]func(){}}
}

// Register adds one legacy static menu registration and returns its disposer.
func (r *Registry) Register(menu Menu) (func(), error) {
	if menu.Scope == "" {
		return nil, errors.New("contextmenus: menu needs a scope")
	}
	seen := map[string]struct{}{}
	for _, item := range menu.Items {
		if item.ID == "" {
			return nil, fmt.Errorf("contextmenus: %s item needs an id", menu.Scope)
		}
		if _, ok := seen[item.ID]; ok {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateItem, item.ID)
		}
		seen[item.ID] = struct{}{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	scopeIDs := r.byID[string(menu.Scope)]
	if scopeIDs == nil {
		scopeIDs = map[string]struct{}{}
		r.byID[string(menu.Scope)] = scopeIDs
	}
	for id := range seen {
		if _, ok := scopeIDs[id]; ok {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateItem, id)
		}
	}
	copied := append([]Item(nil), menu.Items...)
	r.order = append(r.order, registration{scope: menu.Scope, items: copied})
	for id := range seen {
		scopeIDs[id] = struct{}{}
	}
	disposed := false
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if disposed {
			return
		}
		disposed = true
		r.removeLocked(menu.Scope, copied)
	}, nil
}

// RegisterContribution adds an official dynamic contribution.
func (r *Registry) RegisterContribution(value Contribution) (func(), error) {
	if value.Target == "" {
		return nil, errors.New("contextmenus: contribution needs a target")
	}
	if value.ID == "" {
		return nil, errors.New("contextmenus: contribution needs an id")
	}
	if value.Resolve == nil && value.ResolveAsync == nil {
		return nil, errors.New("contextmenus: contribution needs a resolve callback")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.dynamic {
		if row.value.Target == value.Target && row.value.ID == value.ID {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateItem, value.ID)
		}
	}
	lifetime := newProviderLifetime()
	r.dynamic = append(r.dynamic, dynamicRegistration{value: value, lifetime: lifetime})
	sort.SliceStable(r.dynamic, func(i, j int) bool { return r.dynamic[i].value.Order < r.dynamic[j].value.Order })
	disposed := false
	return func() {
		r.mu.Lock()
		if disposed {
			r.mu.Unlock()
			return
		}
		disposed = true
		for i, row := range r.dynamic {
			if row.value.ID == value.ID && row.value.Target == value.Target {
				r.dynamic = append(r.dynamic[:i], r.dynamic[i+1:]...)
				break
			}
		}
		r.mu.Unlock()
		lifetime.dispose()
	}, nil
}

func (r *Registry) removeLocked(scope Scope, items []Item) {
	for i := range r.order {
		if r.order[i].scope == scope && len(r.order[i].items) == len(items) && (len(items) == 0 || r.order[i].items[0].ID == items[0].ID) {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
	ids := r.byID[string(scope)]
	for _, item := range items {
		delete(ids, item.ID)
	}
}

// Items returns flattened legacy items for one scope.
func (r *Registry) Items(scope Scope) []Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]Item, 0, 8)
	for _, entry := range r.order {
		if entry.scope == scope {
			items = append(items, append([]Item(nil), entry.items...)...)
		}
	}
	return items
}
func (r *Registry) Has(scope Scope) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, entry := range r.order {
		if entry.scope == scope {
			return true
		}
	}
	return false
}

// Resolve evaluates dynamic contributions for a captured target. A target kind
// matches a contribution target; resolve order is stable by order then registration.
func (r *Registry) Resolve(target Target) ([]Item, error) {
	r.mu.Lock()
	rows := append([]dynamicRegistration(nil), r.dynamic...)
	cancel := r.cancel
	r.mu.Unlock()
	result := make([]Item, 0)
	for _, row := range rows {
		if row.value.Target != target.Kind {
			continue
		}
		if cancel != nil {
			select {
			case <-cancel:
				return nil, ErrCancelled
			default:
			}
		}
		items, err := row.value.Resolve(target, cancel)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil, ErrCancelled
			}
			return nil, fmt.Errorf("contextmenus: resolve %s: %w", row.value.ID, err)
		}
		for _, item := range items {
			if item.ID == "" {
				item.ID = row.value.ID
			}
			if item.Key == "" {
				item.Key = item.ID
			}
			result = append(result, item)
		}
	}
	return result, nil
}

// Open captures target, cancels the previous open, resolves rows, and publishes active.
func (r *Registry) Open(target Target) (*ActiveSnapshot, error) {
	r.mu.Lock()
	if r.cancel != nil {
		close(r.cancel)
	}
	cancel := make(chan struct{})
	r.cancel = cancel
	r.mu.Unlock()
	rows, err := r.resolveWithCancel(target, cancel)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != cancel {
		return nil, ErrCancelled
	}
	r.revision++
	active := &ActiveSnapshot{Target: target, Items: append([]Item(nil), rows...), Revision: r.revision}
	r.active = active
	return cloneActive(active), nil
}
func (r *Registry) resolveWithCancel(target Target, cancel <-chan struct{}) ([]Item, error) {
	r.mu.Lock()
	rows := append([]dynamicRegistration(nil), r.dynamic...)
	r.mu.Unlock()
	result := make([]Item, 0)
	for _, row := range rows {
		if row.value.Target != target.Kind {
			continue
		}
		select {
		case <-cancel:
			return nil, ErrCancelled
		default:
		}
		items, err := row.value.Resolve(target, cancel)
		if err != nil {
			return nil, err
		}
		result = append(result, items...)
	}
	return result, nil
}
func cloneActive(value *ActiveSnapshot) *ActiveSnapshot {
	if value == nil {
		return nil
	}
	copy := *value
	copy.Items = append([]Item(nil), value.Items...)
	copy.Target.Value = cloneMap(value.Target.Value)
	return &copy
}
func cloneMap(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	copy := make(map[string]any, len(value))
	for key, item := range value {
		copy[key] = item
	}
	return copy
}

// Active returns the captured target and current rows, or nil when closed.
func (r *Registry) Active() *ActiveSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneActive(r.active)
}

// Notify invalidates the current open target and increments its revision.
func (r *Registry) Notify() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.revision++
	if r.active != nil {
		r.active.Revision = r.revision
	}
	for _, callback := range r.observers {
		callback()
	}
	return r.revision
}

// Close cancels and clears the active menu.
func (r *Registry) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		close(r.cancel)
		r.cancel = nil
	}
	r.active = nil
}

// Observe registers a change observer and returns its disposer.
func (r *Registry) Observe(callback func()) func() {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextObserver
	r.nextObserver++
	r.observers[id] = callback
	return func() { r.mu.Lock(); defer r.mu.Unlock(); delete(r.observers, id) }
}

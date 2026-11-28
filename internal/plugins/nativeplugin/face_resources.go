package nativeplugin

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

// ResourceSnapshot is the immutable state of an address. Failed frames retain Value.
type ResourceSnapshot struct {
	Status  string
	Value   any
	Failure any
	value   *resourceValue
}
type resourceValue struct{ data any }

// ResourceFrame is one provider result; failures are data, never a stream error.
type ResourceFrame struct {
	OK      bool
	Value   any
	Failure any
}

// ResourceProvider starts a stream without blocking. Open must respect ctx and
// publish only through emit; a returned error is a provider programming error.
type ResourceProvider struct {
	Protocol string
	Open     func(address string, ctx context.Context, emit func(ResourceFrame)) error
}

type resourceRegistration struct{ provider ResourceProvider }
type resourceRun struct {
	ctx    context.Context
	cancel context.CancelFunc
}
type resourceRecord struct {
	address, protocol string
	source            *ResourceSource
	snapshot          *ResourceSnapshot
	holders           map[uint64]context.Context
	next              uint64
	listeners         map[uint64]func()
	run               *resourceRun
}

// ResourceRegistry is owned once by the host, shared by every plugin VM.
// VM disposal releases that VM's contributions, never this registry.
type ResourceRegistry struct {
	mu        sync.Mutex
	providers map[string]*resourceRegistration
	records   map[string]*resourceRecord
	closed    bool
}

func NewResourceRegistry() *ResourceRegistry {
	return &ResourceRegistry{providers: map[string]*resourceRegistration{}, records: map[string]*resourceRecord{}}
}

func resourceProtocol(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || strings.ToLower(parsed.Scheme) != "dsh-resource" || parsed.Hostname() == "" {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}

func (r *ResourceRegistry) idleLocked(record *resourceRecord) *ResourceSnapshot {
	status := "none"
	if !r.closed && r.providers[record.protocol] != nil {
		status = "loading"
	}
	return &ResourceSnapshot{Status: status}
}
func (r *ResourceRegistry) recordLocked(address string) *resourceRecord {
	record := r.records[address]
	if record == nil {
		record = &resourceRecord{address: address, protocol: resourceProtocol(address), listeners: map[uint64]func(){}, holders: map[uint64]context.Context{}}
		record.source = &ResourceSource{owner: r, record: record}
		record.snapshot = r.idleLocked(record)
		r.records[address] = record
	}
	return record
}
func resourceNotify(listeners []func()) {
	for _, listener := range listeners {
		listener()
	}
}
func resourceListeners(record *resourceRecord) []func() {
	out := make([]func(), 0, len(record.listeners))
	for _, listener := range record.listeners {
		out = append(out, listener)
	}
	return out
}
func (r *ResourceRegistry) stopLocked(record *resourceRecord) func() {
	run := record.run
	record.run = nil
	if run != nil {
		return run.cancel
	}
	return func() {}
}
func (r *ResourceRegistry) startLocked(record *resourceRecord) func() {
	registration := r.providers[record.protocol]
	if r.closed || registration == nil || record.run != nil || len(record.holders) == 0 {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &resourceRun{ctx: ctx, cancel: cancel}
	record.run = run
	if record.snapshot.Status != "loading" {
		record.snapshot = &ResourceSnapshot{Status: "loading"}
	}
	return func() {
		if ctx.Err() != nil {
			return
		}
		// Provider failures are not resource failure frames. The VM adapter reports them.
		if err := registration.provider.Open(record.address, ctx, func(frame ResourceFrame) { r.emit(record, run, frame) }); err != nil {
			cancel()
		}
	}
}
func (r *ResourceRegistry) emit(record *resourceRecord, run *resourceRun, frame ResourceFrame) {
	r.mu.Lock()
	if stop := r.reapLocked(record); stop != nil {
		r.mu.Unlock()
		stop()
		return
	}
	if record.run != run || run.ctx.Err() != nil || len(record.holders) == 0 {
		r.mu.Unlock()
		return
	}
	snapshot := &ResourceSnapshot{Status: "live", Value: frame.Value, value: &resourceValue{data: frame.Value}}
	if !frame.OK {
		snapshot = &ResourceSnapshot{Status: "failed", Value: record.snapshot.Value, Failure: frame.Failure, value: record.snapshot.value}
	}
	record.snapshot = snapshot
	listeners := resourceListeners(record)
	r.mu.Unlock()
	resourceNotify(listeners)
}

// RegisterResource installs one live protocol owner until the returned disposer runs.
func (r *ResourceRegistry) RegisterResource(provider ResourceProvider) (func(), error) {
	if provider.Protocol == "" || provider.Open == nil {
		return nil, fmt.Errorf("resources: provider requires protocol and open")
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, fmt.Errorf("resources: service is disposed")
	}
	if r.providers[provider.Protocol] != nil {
		r.mu.Unlock()
		return nil, fmt.Errorf("resources: protocol %q already has a provider", provider.Protocol)
	}
	registration := &resourceRegistration{provider: provider}
	r.providers[provider.Protocol] = registration
	var actions []func()
	var listeners []func()
	for _, record := range r.records {
		if record.protocol == provider.Protocol {
			if stop := r.reapLocked(record); stop != nil {
				actions = append(actions, stop)
			}
			record.snapshot = r.idleLocked(record)
			actions = append(actions, r.startLocked(record))
			listeners = append(listeners, resourceListeners(record)...)
		}
	}
	r.mu.Unlock()
	resourceNotify(listeners)
	for _, action := range actions {
		action()
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			r.mu.Lock()
			if r.providers[provider.Protocol] != registration {
				r.mu.Unlock()
				return
			}
			delete(r.providers, provider.Protocol)
			var stops []func()
			var listeners []func()
			for _, record := range r.records {
				if record.protocol == provider.Protocol {
					stops = append(stops, r.stopLocked(record))
					record.snapshot = r.idleLocked(record)
					listeners = append(listeners, resourceListeners(record)...)
				}
			}
			r.mu.Unlock()
			for _, stop := range stops {
				stop()
			}
			resourceNotify(listeners)
		})
	}, nil
}

// Source returns the same observable for an address across release and reacquisition.
// Reading Snapshot does not hold the resource.
func (r *ResourceRegistry) Source(address string) *ResourceSource {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recordLocked(address).source
}

// PinResource holds an address until ctx is cancelled, independently of any VM.
func (r *ResourceRegistry) PinResource(address string, ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("resources: pin needs a lifetime context")
	}
	if ctx.Err() != nil {
		return nil
	}
	release, err := r.holdContext(address, nil, ctx)
	if err != nil {
		return err
	}
	context.AfterFunc(ctx, release)
	return nil
}

// reapLocked makes a synchronously cancelled tab lifetime visible before a
// restore can acquire the address, even when context.AfterFunc has not run yet.
func (r *ResourceRegistry) reapLocked(record *resourceRecord) func() {
	expired := false
	for id, lifetime := range record.holders {
		if lifetime != nil && lifetime.Err() != nil {
			delete(record.holders, id)
			delete(record.listeners, id)
			expired = true
		}
	}
	if expired && len(record.holders) == 0 {
		stop := r.stopLocked(record)
		record.snapshot = r.idleLocked(record)
		return stop
	}
	return nil
}
func (r *ResourceRegistry) hold(address string, listener func()) (func(), error) {
	return r.holdContext(address, listener, nil)
}
func (r *ResourceRegistry) holdContext(address string, listener func(), lifetime context.Context) (func(), error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, fmt.Errorf("resources: service is disposed")
	}
	record := r.recordLocked(address)
	stopExpired := r.reapLocked(record)
	record.next++
	id := record.next
	record.holders[id] = lifetime
	if listener != nil {
		record.listeners[id] = listener
	}
	start := r.startLocked(record)
	r.mu.Unlock()
	if stopExpired != nil {
		stopExpired()
	}
	start()
	var once sync.Once
	return func() {
		once.Do(func() {
			r.mu.Lock()
			if _, active := record.holders[id]; !active {
				r.mu.Unlock()
				return
			}
			delete(record.listeners, id)
			delete(record.holders, id)
			var stop func()
			if len(record.holders) == 0 {
				stop = r.stopLocked(record)
				record.snapshot = r.idleLocked(record)
			}
			r.mu.Unlock()
			if stop != nil {
				stop()
			}
		})
	}, nil
}

// Dispose stops the host service. It must not be called when one VM exits.
func (r *ResourceRegistry) Dispose() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	var stops []func()
	var listeners []func()
	for _, record := range r.records {
		stops = append(stops, r.stopLocked(record))
		record.snapshot = r.idleLocked(record)
		listeners = append(listeners, resourceListeners(record)...)
	}
	r.providers = map[string]*resourceRegistration{}
	r.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
	resourceNotify(listeners)
}

// ResourceSource is one host-owned observable, shared by source readers and pins.
type ResourceSource struct {
	owner  *ResourceRegistry
	record *resourceRecord
}

func (s *ResourceSource) Snapshot() *ResourceSnapshot {
	s.owner.mu.Lock()
	stop := s.owner.reapLocked(s.record)
	value := s.record.snapshot
	s.owner.mu.Unlock()
	if stop != nil {
		stop()
	}
	return value
}
func (s *ResourceSource) Subscribe(listener func()) func() {
	release, err := s.owner.hold(s.record.address, listener)
	if err != nil {
		return func() {}
	}
	return release
}

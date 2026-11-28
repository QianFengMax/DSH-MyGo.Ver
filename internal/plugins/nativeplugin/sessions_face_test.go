package nativeplugin

import "testing"

type fakeSessionLease struct {
	id       string
	events   *fakeSessionEvents
	released *int
}

func (l *fakeSessionLease) SessionID() string      { return l.id }
func (l *fakeSessionLease) Ready() <-chan struct{} { ch := make(chan struct{}); close(ch); return ch }
func (l *fakeSessionLease) Snapshot() map[string]any {
	return map[string]any{"sessionId": l.id, "running": false, "blank": false, "openState": "open"}
}
func (l *fakeSessionLease) Events() SessionEventSource { return l.events }
func (l *fakeSessionLease) Release() {
	if l.released != nil {
		*l.released++
	}
}

type fakeSessionEvents struct{}

func (s *fakeSessionEvents) Snapshot() map[string]any {
	return map[string]any{"entries": []any{}, "hasMore": false, "revision": 0, "change": map[string]any{"kind": "replace", "entries": []any{}}}
}
func (s *fakeSessionEvents) Subscribe(func(map[string]any)) func() { return func() {} }

type fakeSessionsCatalog struct{ retained, released int }

func (c *fakeSessionsCatalog) List() []map[string]any {
	return []map[string]any{{"id": "s1", "displayTitle": "One", "running": false}}
}
func (c *fakeSessionsCatalog) Snapshot(string) (map[string]any, bool) {
	return map[string]any{"sessionId": "s1", "openState": "open"}, true
}
func (c *fakeSessionsCatalog) Open(string) error { return nil }
func (c *fakeSessionsCatalog) Retain(id, source string, connection bool, facets []string) (SessionLease, error) {
	c.retained++
	return &fakeSessionLease{id: id, events: &fakeSessionEvents{}, released: &c.released}, nil
}
func (c *fakeSessionsCatalog) Create(cwd, preset string) (string, error)   { return "created", nil }
func (c *fakeSessionsCatalog) Fork(id string, atSeq int64) (string, error) { return "forked", nil }
func (c *fakeSessionsCatalog) Search(query string) (map[string]any, error) {
	return map[string]any{"items": []any{map[string]any{"sessionId": "s1", "snippet": query}}, "hasMore": false}, nil
}
func (c *fakeSessionsCatalog) RetainInfo(string) map[string]any {
	return map[string]any{"referenceCount": 0, "retainedBy": map[string]any{}}
}

const sessionsFaceDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/sessions-face", "entry": "logic.js", "root": "r0"},
	"nodes": {"r0": {"kind": "text", "value": "sessions-face"}}
}`

func TestSessionsFaceRetainAndCalls(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	runtime, host := newSessionsFaceHarness(t, catalog)
	defer runtime.Close()
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'fixture'});
 if(ref.binding.session.sessionId!=='s1')throw new Error('missing session');
 ref.release();
 var completed=false;
 Promise.all([
  sessions.create({cwd:'/tmp'}).then(id=>{if(id!=='created')throw new Error('create');}),
  sessions.fork({sessionId:'s1'}).then(id=>{if(id!=='forked')throw new Error('fork');}),
  sessions.search('needle').then(result=>{if(result.items[0].snippet!=='needle')throw new Error('search');}),
  sessions.using('s1',{source:'using'},ref=>ref.ready.then(binding=>binding.sessionId))
 ]).then(values=>{if(values[3]!=='s1')throw new Error('using');completed=true;});
 if(sessions.list.get().length!==1)throw new Error('legacy list');`)
	pumpSessionsUntil(t, host, "completed")
}

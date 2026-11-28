package nativeplugin

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSessionsJSONNumbersStayNumericInSnapshotsCallbacksAndActions(t *testing.T) {
	catalog := newSessionsTestCatalog()
	snapshot := map[string]any{"sessionId": "s1", "time": json.Number("1700000000123"), "data": map[string]any{"tokens": json.Number("19"), "ratio": json.Number("0.25"), "list": []any{json.Number("2")}}}
	window := map[string]any{"revision": json.Number("4"), "entries": []any{map[string]any{"event": map[string]any{"seq": int64(9), "time": json.Number("1700000000123"), "data": map[string]any{"tokens": json.Number("19")}}}}}
	projection := map[string]any{"tokens": json.Number("19"), "nested": []any{map[string]any{"count": json.Number("2")}}}
	catalog.snapshot.set(snapshot)
	catalog.events.value.set(window)
	catalog.projection.set(projection)
	catalog.list.set(map[string]any{"rows": []map[string]any{{"tokens": json.Number("19")}}})
	catalog.operation = func(context.Context, string, []any) (any, error) {
		return map[string]any{"ok": true, "value": map[string]any{"time": json.Number("1700000000123"), "tokens": json.Number("19"), "fraction": json.Number("0.25")}}, nil
	}
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'numbers'}),binding=ref.binding,session=binding.session,projection=session.projections.faceOf('tokens');
 function numeric(value,label){if(typeof value!=='number')throw Error(label+' has type '+typeof value);}
 function inspectSnapshot(value){numeric(value.time,'time');numeric(value.data.tokens,'data.tokens');numeric(value.data.ratio,'ratio');numeric(value.data.list[0],'array token');if(value.time!==1700000000123||value.data.tokens!==19)throw Error('numeric value changed');}
 function inspectWindow(value){numeric(value.revision,'revision');numeric(value.entries[0].event.seq,'seq');numeric(value.entries[0].event.time,'event.time');numeric(value.entries[0].event.data.tokens,'event.data.tokens');}
 function inspectProjection(value){numeric(value.tokens,'projection tokens');numeric(value.nested[0].count,'projection nested count');}
 inspectSnapshot(session.get());inspectSnapshot(session.getSnapshot());inspectWindow(binding.eventSource.get());inspectWindow(binding.eventSource.getSnapshot());inspectProjection(projection.get());
 numeric(sessions.list.get().rows[0].tokens,'catalog tokens');
 var callbacks=[];session.subscribe(value=>{inspectSnapshot(value);callbacks.push('session');});binding.eventSource.subscribe(value=>{inspectWindow(value);callbacks.push('events');});projection.subscribe(value=>{inspectProjection(value);callbacks.push('projection');});
 var actionDone=false;session.command('/tokens').then(result=>{numeric(result.value.time,'action time');numeric(result.value.tokens,'action tokens');numeric(result.value.fraction,'action fraction');actionDone=true;});`)
	catalog.snapshot.set(snapshot)
	catalog.events.value.set(window)
	catalog.projection.set(projection)
	pumpSessionsUntil(t, host, "actionDone&&callbacks.length===3")
}

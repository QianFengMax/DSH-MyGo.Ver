package nativeplugin

import (
	"testing"
)

func resourceHarness(t *testing.T, owner *ResourceRegistry) (*Runtime, *gojaHost) {
	t.Helper()
	runtime := newHandRuntime(t, commandCopyDocument, serviceWireOfficialStore(t)+
		"globalThis.__np={apply(ctx){globalThis.resources=ctx.resources}};", Options{Services: map[string]any{"resources": owner}})
	return runtime, runtime.logic.(*gojaHost)
}

func TestResourcesCrossVMHoldsAndLiveProviderRegistration(t *testing.T) {
	owner := NewResourceRegistry()
	defer owner.Dispose()
	producer, host := resourceHarness(t, owner)
	first, firstHost := resourceHarness(t, owner)
	_, secondHost := resourceHarness(t, owner)
	commandMenuJS(t, firstHost, `var source=resources.source('dsh-resource://file/session/shared');var off=source.subscribe(()=>{});var navigation=resources.source('sidebar://file/guide');var nofetch=navigation.subscribe(()=>{});if(navigation.getSnapshot().status!=='none')throw Error('navigation fetched');`)
	commandMenuJS(t, secondHost, `var signal=new AbortController();resources.pin('dsh-resource://file/session/shared',signal.signal);var shared=resources.source('dsh-resource://file/session/shared');`)
	commandMenuJS(t, host, `
 var opens=0,aborts=0;
 var unregister=resources.register({protocol:'file',open(address,ctx){opens++;ctx.signal.addEventListener('abort',()=>{aborts++});var first=true;return {[Symbol.asyncIterator](){return this},next(){if(first){first=false;return Promise.resolve({done:false,value:{ok:true,value:{content:'shared content',data:new Uint8Array([0,128,255])}}})}return new Promise(()=>{})}}}});
 var rejected=false;try{resources.register({protocol:'file',open(){}})}catch(error){rejected=String(error).includes('already has a provider')};if(!rejected)throw Error('duplicate protocol accepted');
 `)
	host.PumpHostCalls()
	firstHost.PumpHostCalls()
	secondHost.PumpHostCalls()
	commandMenuJS(t, firstHost, `if(source.getSnapshot().value.content!=='shared content')throw Error('late provider did not update existing subscriber');if(navigation.getSnapshot().status!=='none')throw Error('navigation fetched via matching protocol host');`)
	commandMenuJS(t, secondHost, `if(shared.getSnapshot().value.content!=='shared content')throw Error('VM pins did not share address');if(!(shared.getSnapshot().value.data instanceof Uint8Array)||shared.getSnapshot().value.data.join(',')!=='0,128,255')throw Error('cross VM transient resource bytes lost');`)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	commandMenuJS(t, host, `if(opens!==1||aborts!==0)throw Error('closing another VM aborted live pin');`)
	commandMenuJS(t, secondHost, `if(shared.getSnapshot().status!=='live')throw Error('other VM close discarded pinned content');`)
	commandMenuJS(t, host, `unregister();`)
	host.PumpHostCalls()
	secondHost.PumpHostCalls()
	commandMenuJS(t, secondHost, `if(shared.getSnapshot().status!=='none')throw Error('provider unload not live');`)
	commandMenuJS(t, host, `unregister=resources.register({protocol:'file',open(address,ctx){opens++;ctx.signal.addEventListener('abort',()=>aborts++);return {[Symbol.asyncIterator](){return this},next(){return new Promise(()=>{})}}}});`)
	host.PumpHostCalls()
	secondHost.PumpHostCalls()
	commandMenuJS(t, host, `if(opens!==2)throw Error('provider reload did not restart held address');`)
	if err := producer.Close(); err != nil {
		t.Fatal(err)
	}
	secondHost.PumpHostCalls()
	commandMenuJS(t, secondHost, `if(shared.getSnapshot().status!=='none')throw Error('provider VM unload kept stale content');resources.dispose();resources.dispose();`)
}

func TestResourcesPublicFaceAsyncFramesFeedOfficialStore(t *testing.T) {
	owner := NewResourceRegistry()
	defer owner.Dispose()
	_, host := resourceHarness(t, owner)
	commandMenuJS(t, host, `
 var address='dsh-resource://file/session/s1/proof.txt',source=resources.source(address);
 if(source!==resources.source(address)||source.getSnapshot()!==source.getSnapshot())throw Error('source/snapshot unstable');
 if(source.getSnapshot().status!=='none')throw Error('unregistered address fetched');
 var controller=new AbortController(),opens=0,aborts=0,send,pending;
 var provider={protocol:'file',open(address,ctx){opens++;ctx.signal.addEventListener('abort',()=>{aborts++;if(pending)pending({done:true})});
  return {[Symbol.asyncIterator](){return this},next(){return new Promise(resolve=>{pending=resolve;send=frame=>{pending=undefined;resolve({done:false,value:frame})}})}};
 }};
 var stopProvider=resources.register(provider);
 var cancelled=new AbortController();cancelled.abort();resources.pin('dsh-resource://file/pre-aborted',cancelled.signal);
 if(source.getSnapshot().status!=='loading'||opens!==0)throw Error('getSnapshot opened stream');
 var store=serviceOfficialStore.createSnapshotStore(null),changes=0;
 var loading=source.getSnapshot();
 var off=source.subscribe(()=>{changes++;store.set(source.getSnapshot())});
 resources.pin(address,controller.signal);
 if(source.getSnapshot()!==loading)throw Error('unchanged loading snapshot lost identity');
 `)
	host.PumpHostCalls()
	commandMenuJS(t, host, `
 if(opens!==1)throw Error('subscription plus pin opened duplicate streams');
 send({ok:true,value:{content:'first good'}});
 `)
	host.PumpHostCalls()
	commandMenuJS(t, host, `
 var first=source.getSnapshot();
 if(first.status!=='live'||first.value.content!=='first good'||store.getSnapshot().value.content!=='first good'||!Object.isFrozen(store.getSnapshot()))throw Error('async provider did not feed official Store');
 send({ok:false,error:{code:'TEMPORARY',message:'offline'}});
 `)
	host.PumpHostCalls()
	commandMenuJS(t, host, `
 if(source.getSnapshot().status!=='failed'||source.getSnapshot().value!==first.value||source.getSnapshot().failure.code!=='TEMPORARY')throw Error('failure discarded last good');
 off();off();if(aborts)throw Error('pin lost background content');
 if(resources.source(address)!==source)throw Error('source identity changed');
 send({ok:true,value:null});
 `)
	host.PumpHostCalls()
	commandMenuJS(t, host, `
 if(source.getSnapshot().status!=='live'||source.getSnapshot().value!==null)throw Error('null value treated as unloaded');
 controller.abort();
 `)
	pumpSessionsUntil(t, host, "aborts===1")
	commandMenuJS(t, host, `
 if(aborts!==1||source.getSnapshot().status!=='loading'||source.getSnapshot().value!==undefined)throw Error('last release did not abort/discard');
 var restored=new AbortController();resources.pin(address,restored.signal);
 `)
	host.PumpHostCalls()
	commandMenuJS(t, host, `
 if(opens!==2)throw Error('restore did not refetch');
 stopProvider();stopProvider();if(source.getSnapshot().status!=='none')throw Error('provider unload did not publish none');
 restored.abort();
 `)
	host.PumpHostCalls()
	if problems := host.api.(*Runtime).Problems(); len(problems) != 0 {
		t.Fatalf("resource flow problems: %+v", problems)
	}
}

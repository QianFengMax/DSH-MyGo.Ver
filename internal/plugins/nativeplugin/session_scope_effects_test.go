package nativeplugin

import (
	"strings"
	"testing"
)

func TestSessionBindingEffectsFollowLastReferenceAndManualDispose(t *testing.T) {
	runtime, host := newSessionsFaceHarness(t, &fakeSessionsCatalog{})
	uiSessionJS(t, host, `
 var first=sessions.retain('s1',{source:'first'}),second=sessions.retain('s1',{source:'second'}),scope=first.binding.ctx,cleaned=[];
 var manual=scope.effect(()=>()=>cleaned.push('manual'),'manual scope resource');manual();manual();
 scope.effect(()=>()=>cleaned.push('last'),'binding owned resource');
 first.release();if(cleaned.join(',')!=='manual')throw Error('first lease disposed shared binding');
 `)
	if _, err := host.Apply(); err != nil {
		t.Fatal(err)
	}
	uiSessionJS(t, host, `
 if(cleaned.join(',')!=='manual')throw Error('root apply stole binding effect ownership');
 second.release();if(cleaned.join(',')!=='manual,last')throw Error('last reference did not clean the binding');
 var rejected=false;try{scope.effect(()=>{cleaned.push('late');return()=>{}})}catch(error){rejected=true}if(!rejected||cleaned.includes('late'))throw Error('disposed scope acquired a resource');
 var next=sessions.retain('s1',{source:'new-generation'});if(next.binding.ctx===scope)throw Error('reused retired scope');next.binding.ctx.effect(()=>()=>cleaned.push('new'));next.release();if(cleaned.join(',')!=='manual,last,new')throw Error('new generation cleanup');
 `)
	if len(runtime.Problems()) != 0 {
		t.Fatalf("scope effects: %+v", runtime.Problems())
	}
}
func TestSessionBindingEffectsCollectPendingAndIterableResourcesAndReportFailures(t *testing.T) {
	runtime, host := newSessionsFaceHarness(t, &fakeSessionsCatalog{})
	uiSessionJS(t, host, `
 var ref=sessions.retain('s1',{source:'effects'}),scope=ref.binding.ctx,cleaned=[],late;
 scope.effect(()=>[()=>cleaned.push('array-one'),Promise.resolve(()=>cleaned.push('array-two'))]);
 scope.effect(()=>({[Symbol.asyncIterator](){let step=0;return {next(){step++;return Promise.resolve(step<=2?{done:false,value:()=>cleaned.push('iterator-'+step)}:{done:true})}}}}));
 scope.effect(()=>new Promise(resolve=>late=resolve));
 scope.effect(()=>()=>{cleaned.push('throw');throw Error('scope cleanup failure marker')});
 scope.effect(()=>()=>{cleaned.push('async-throw');return Promise.reject(Error('async scope cleanup failure marker'))});
 ref.release();late(()=>cleaned.push('late'));var settled=false;Promise.resolve().then(()=>Promise.resolve()).then(()=>settled=true);
 `)
	pumpSessionsUntil(t, host, "settled&&cleaned.length===7")
	uiSessionJS(t, host, `if(new Set(cleaned).size!==7)throw Error('an iterable resource cleaned twice');`)
	found := false
	asyncFound := false
	for _, problem := range runtime.Problems() {
		if strings.Contains(problem.Message, "async scope cleanup failure marker") {
			asyncFound = true
		}
		if strings.Contains(problem.Message, "scope cleanup failure marker") {
			found = true
		}
	}
	if !found || !asyncFound {
		t.Fatalf("cleanup failure was not reported: %+v", runtime.Problems())
	}
}
func TestSessionBindingEffectsDisposeBeforeVMIsDiscarded(t *testing.T) {
	runtime, host := newSessionsFaceHarness(t, &fakeSessionsCatalog{})
	uiSessionJS(t, host, `var cleaned=0;var ref=sessions.retain('s1',{source:'vm-close'});ref.binding.ctx.effect(()=>()=>cleaned++);`)
	vm := host.vm
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	value, err := vm.RunString("cleaned")
	if err != nil {
		t.Fatal(err)
	}
	if value.ToInteger() != 1 {
		t.Fatalf("VM close cleanup = %s", value.String())
	}
}

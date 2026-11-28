package nativeplugin

import (
	"testing"
)

// This resource port exercises the exact installed CSS bootstrap contract; it
// also verifies that absence is real and unsupported queries still fail.
func TestNativeDOMInjectStylesheetResources(t *testing.T) {
	runtime, host := loadInjectCallback(t, `
 globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;}};
 var selector=id=>'style[data-plugin-css='+JSON.stringify(id)+']';
 var id='generic-plugin/style"].css', css='body{color:red}';
 if(document.querySelector(selector(id))!==null)throw Error('uncreated style exists');
 var tag=document.createElement('style');tag.dataset.plugin='generic-plugin';tag.dataset.pluginCss=id;tag.textContent=css;
 if(document.querySelector(selector(id))!==null)throw Error('detached style exists');
 if(document.head.appendChild(tag)!==tag)throw Error('append lost resource identity');
 if(document.querySelector(selector(id))!==tag||tag.textContent!==css)throw Error('style missing after append');
 if(tag.ownerDocument!==document||document.head.ownerDocument!==document||document.body!==document.documentElement)throw Error('native document identity changed');
 tag.textContent='body{color:blue}';
 if(document.querySelector(selector(id)).textContent!=='body{color:blue}')throw Error('style update lost');
 var duplicate=false;if(document.querySelector(selector(id))===null)duplicate=true;
 if(duplicate)throw Error('installed CSS would duplicate');
 document.head.removeChild(tag);
 if(document.querySelector(selector(id))!==null)throw Error('removed style still exists');
 var refused=0;
 for(var query of ['button','[data-plugin-css="x"]','style[data-plugin-css=x]','style[data-plugin-css=null]']){
   try{document.querySelector(query)}catch(error){if(!(error instanceof TypeError))throw error;refused++}
 }
 if(refused!==4)throw Error('unsupported selector silently answered absent');
 try{document.createElement('div');throw Error('unsupported node accepted')}catch(error){if(!(error instanceof TypeError))throw error}
 try{document.head.appendChild({dataset:{pluginCss:'forged'}});throw Error('forged node accepted')}catch(error){if(!(error instanceof TypeError))throw error}
 globalThis.firstStyle=tag;globalThis.selector=selector;
 `, Options{})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("resource problems: %+v", problems)
	}
	_, other := loadInjectCallback(t, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}};`, Options{})
	if !injectCallbackJS(t, other, `document.querySelector('style[data-plugin-css="other"]')===null`).ToBoolean() {
		t.Fatal("fresh VM inherited stylesheet resources")
	}
	injectCallbackJS(t, host, `document.head.appendChild(firstStyle);if(document.querySelector(selector(firstStyle.dataset.pluginCss))!==firstStyle)throw Error('resource did not reattach')`)
}

func TestNativeDOMInjectMissingShortcutProviderStaysPending(t *testing.T) {
	runtime, host := loadInjectCallback(t, `globalThis.__np={apply:function(ctx){
 globalThis.ctx=ctx;globalThis.ran=0;globalThis.legacyCallback=0;
 globalThis.legacy=ctx.inject('shortcuts',function(){legacyCallback++});
 globalThis.array=ctx.inject(['shortcuts'],function(scope){ran++;scope.shortcuts.registerFixed({id:'should.not.run'})});
 globalThis.map=ctx.inject({shortcuts:{}},function(){ran++});
 globalThis.mixed=ctx.inject(['notServed','shortcuts','shortcuts'],function(){ran++});
 }}`, Options{})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("pending injection became a problem: %+v", problems)
	}
	if !injectCallbackJS(t, host, `ran===0&&legacyCallback===0&&legacy===ctx.shortcuts&&ctx.get('shortcuts')===legacy&&array.pending===true&&map.pending===true&&array.missing.join(',')==='shortcuts'&&mixed.missing.join(',')==='notServed,shortcuts'&&!ctx.hasService('shortcuts')&&ctx.serviceNames().indexOf('shortcuts')===-1`).ToBoolean() {
		t.Fatal("callback presence or legacy lookup semantics changed")
	}
	injectCallbackJS(t, host, `array.dispose();array.dispose();map.dispose();mixed.dispose();var directFailed=false;try{legacy.registerFixed({id:'direct'})}catch(error){directFailed=String(error).indexOf('service_missing')>=0};if(!directFailed)throw Error('legacy direct operation no longer reports absent provider')`)
}

func TestNativeDOMInjectWrongShortcutProviderStaysPending(t *testing.T) {
	runtime, host := loadInjectCallback(t, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.ran=false;globalThis.fiber=ctx.inject(['shortcuts'],function(){ran=true})}}`, Options{Services: map[string]any{"nativeShortcuts": struct{}{}}})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("wrong provider activated callback: %+v", problems)
	}
	if !injectCallbackJS(t, host, "!ran&&fiber.pending===true&&!ctx.hasService('shortcuts')").ToBoolean() {
		t.Fatal("wrong provider counted as a usable service")
	}
}

func TestNativeDOMInjectProviderKeepsOriginalApprovalContract(t *testing.T) {
	service := newInjectShortcutRecorder()
	runtime, host := loadInjectCallback(t, injectApprovalBlockLogic, Options{Services: map[string]any{"nativeShortcuts": service}})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("provided injection failed: %+v", problems)
	}
	if !injectCallbackJS(t, host, "injection.pending===false&&scopeIsApplyCtx===true").ToBoolean() || service.activeRows() != 2 {
		t.Fatalf("backed callback did not activate: rows=%+v", service.snapshot())
	}
	if !runtime.serviceProvided("shortcuts") {
		t.Fatal("real shortcut service reported absent")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if service.activeRows() != 0 || service.disposedCount() != 2 {
		t.Fatalf("provided rows leaked: active=%d disposed=%d", service.activeRows(), service.disposedCount())
	}
}

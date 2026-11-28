package nativeplugin

import "testing"

func TestNativeDOMInjectStylesheetVMOwner(t *testing.T) {
	_, owner := loadInjectCallback(t, `globalThis.__np={apply:function(ctx){}};
 var id='same-plugin/same-style.css', selector='style[data-plugin-css='+JSON.stringify(id)+']';
 var style=document.createElement('style');style.dataset.pluginCss=id;style.textContent='owner';document.head.appendChild(style);
 if(document.querySelector(selector)!==style)throw Error('owner style missing');`, Options{})
	_, other := loadInjectCallback(t, `globalThis.__np={apply:function(ctx){}};
 var id='same-plugin/same-style.css', selector='style[data-plugin-css='+JSON.stringify(id)+']';
 if(document.querySelector(selector)!==null)throw Error('another VM inherited an attached style');
 var style=document.createElement('style');style.dataset.pluginCss=id;style.textContent='other';document.head.appendChild(style);
 if(document.querySelector(selector)!==style)throw Error('fresh VM could not own same stylesheet id');`, Options{})
	injectCallbackJS(t, owner, `if(document.querySelector(selector)!==style||style.textContent!=='owner')throw Error('other VM overwrote owner style');document.head.removeChild(style);if(document.querySelector(selector)!==null)throw Error('detached owner style retained')`)
	injectCallbackJS(t, other, `if(document.querySelector(selector)!==style||style.textContent!=='other')throw Error('owner detach removed other VM style')`)
}

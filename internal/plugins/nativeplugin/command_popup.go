package nativeplugin

import (
	"fmt"
	"github.com/dop251/goja"
)

type commandUIVM struct {
	host         *gojaHost
	runtime      *Runtime
	controllers  map[*sessionGeneration]*goja.Object
	closed       bool
	disposers    []func()
	specs        map[string]*goja.Object
	nativePopups map[string]*nativeCommandPopup
}

func (c *commandUIVM) dispose() {
	c.closed = true
	for _, popup := range c.nativePopups {
		popup.release()
	}
	c.nativePopups = nil
	for _, dispose := range c.disposers {
		dispose()
	}
	c.disposers = nil
	for _, object := range c.controllers {
		if dispose, ok := goja.AssertFunction(object.Get("dispose")); ok {
			_, _ = dispose(object)
		}
	}
	c.controllers = map[*sessionGeneration]*goja.Object{}
}
func (r *Runtime) popupFor(vm *goja.Runtime, scope goja.Value) goja.Value {
	host, ok := r.logic.(*gojaHost)
	if !ok || host.sessions == nil {
		panic(vm.NewTypeError("command.popupFor: sessions service unavailable"))
	}
	generation := host.sessions.scopeGeneration(scope)
	if generation == nil {
		panic(vm.NewTypeError("command.popupFor requires a retained Session scope"))
	}
	if host.commandUI == nil {
		host.commandUI = &commandUIVM{host: host, runtime: r, controllers: map[*sessionGeneration]*goja.Object{}}
	}
	owner := host.commandUI
	if existing := owner.controllers[generation]; existing != nil {
		return existing
	}
	if err := installSessionsAbort(vm); err != nil {
		panic(vm.NewGoError(err))
	}
	factory, err := vm.RunString(commandPopupFactory)
	if err != nil {
		panic(vm.NewGoError(err))
	}
	create, _ := goja.AssertFunction(factory)
	deps := vm.NewObject()
	_ = deps.Set("consume", func(segment goja.Value) bool {
		if r.options.Host.ConsumeCommandToken == nil {
			return false
		}
		value, _ := exportValue(segment).(map[string]any)
		return r.options.Host.ConsumeCommandToken(generation.id, value)
	})
	_ = deps.Set("focusComposer", func() {
		if r.options.Host.FocusCommandComposer != nil {
			r.options.Host.FocusCommandComposer(generation.id)
		}
	})
	raw, err := create(goja.Undefined(), deps)
	if err != nil {
		panic(vm.NewGoError(err))
	}
	controller := raw.ToObject(vm)
	owner.controllers[generation] = controller
	go func() {
		select {
		case <-generation.ctx.Done():
			host.queueCompletion(func() {
				if owner.closed {
					return
				}
				if dispose, ok := goja.AssertFunction(controller.Get("dispose")); ok {
					_, err := dispose(controller)
					if err != nil {
						r.report(fmt.Errorf("command popup dispose: %w", err))
					}
				}
				delete(owner.controllers, generation)
			})
		case <-host.closedCh:
		}
	}()
	return controller
}
func (r *Runtime) dismissCommandPopups(name string) {
	host, ok := r.logic.(*gojaHost)
	if !ok || host.commandUI == nil {
		return
	}
	for _, object := range host.commandUI.controllers {
		state := object.Get("state").ToObject(host.vm)
		get, _ := goja.AssertFunction(state.Get("getSnapshot"))
		snapshot, err := get(state)
		if err != nil {
			r.report(err)
			continue
		}
		if ctxString(snapshot.ToObject(host.vm), "command") == name {
			dismiss, _ := goja.AssertFunction(object.Get("dismiss"))
			_, _ = dismiss(object, host.vm.ToValue(map[string]any{"focusComposer": true}))
		}
	}
}

const commandPopupFactory = `(function(deps){
 var CLOSED={open:false,command:null,status:'pending',options:[],search:'',searchLabels:null,active:0,submitting:false,confirming:null,acknowledged:false,error:null};
 var state=CLOSED,binding=null,listeners=new Set();
 function publish(value){state=value;Array.from(listeners).forEach(function(fn){fn()})}
 function patch(value){publish(Object.assign({},state,value))}
 function normalized(text){return String(text||'').normalize('NFKD').replace(/[̀-ͯ]/g,'').toLowerCase()}
 function score(option,terms){var name=normalized(option.label),detail=normalized(option.detail);var score=0;for(var term of terms){if(name.indexOf(term)===0)continue;if(name.indexOf(term)>=0){score=Math.max(score,1);continue}var fuzzy=false;for(var start=0;start<name.length;start++){if(start>0&&/[a-z0-9]/.test(name[start-1]))continue;var position=start,found=true;for(var character of term){position=name.indexOf(character,position);if(position<0){found=false;break}position++}if(found){fuzzy=true;break}}if(fuzzy){score=Math.max(score,2);continue}if(detail.indexOf(term)>=0){score=3;continue}return null}return score}
 function filtered(options,search){var groups=new Map();options.forEach(function(option){var key=option.group?option.group.name:undefined;if(!groups.has(key))groups.set(key,[]);groups.get(key).push(option)});var terms=normalized(search).trim().split(/\s+/).filter(Boolean),result=[];groups.forEach(function(rows){rows.map(function(option,index){return {option:option,index:index,score:score(option,terms)}}).filter(function(row){return row.score!==null}).sort(function(a,b){return a.score-b.score||a.index-b.index}).forEach(function(row){result.push(row.option)})});return result}
 function rows(){return filtered(state.options,state.search)}
 function load(b){var value;try{value=b.spec.options(b.context,b.abort.signal)}catch(error){value=Promise.reject(error)}Promise.resolve(value).then(function(options){if(binding!==b)return;patch({status:'ready',options:options,active:Math.max(0,filtered(options,state.search).findIndex(function(option){return option.active===true})),error:null})},function(error){if(binding!==b)return;patch({status:'failed',options:[],active:0,error:String(error.message||error)})})}
 function settle(b,option){if(binding!==b||!state.open||state.submitting)return Promise.resolve();patch({submitting:true,confirming:null,acknowledged:false,error:null});var value;try{value=b.spec.onSelect(option,b.context)}catch(error){value=Promise.reject(error)}return Promise.resolve(value).then(function(){if(binding!==b)return;deps.consume(b.segment);binding=null;publish(CLOSED);deps.focusComposer()},function(error){if(binding!==b)return;patch({submitting:false,error:String(error.message||error)})})}
 return {
  state:{getSnapshot:function(){return state},subscribe:function(fn){listeners.add(fn);return function(){listeners.delete(fn)}}},
  visibleOptions:function(){return rows()},
  open:function(command,spec,context,segment){var labels=spec.searchLabels?spec.searchLabels():null;if(binding)binding.abort.abort();var b={command:command,spec:spec,context:context,segment:segment,abort:new AbortController()};binding=b;publish(Object.assign({},CLOSED,{open:true,command:command,searchLabels:labels}));load(b)},
  retry:function(){if(binding&&state.open&&state.status==='failed'){patch({status:'pending',error:null});load(binding)}},
  setSearch:function(search){if(state.open&&!state.submitting&&!state.confirming&&search!==state.search)patch({search:search,active:0})},
  move:function(dir){if(!state.open||state.status!=='ready'||state.submitting||state.confirming)return;var list=rows();if(list.length)patch({active:(state.active+dir+list.length)%list.length})},
  highlight:function(index){if(state.open&&state.status==='ready'&&!state.submitting&&!state.confirming&&index>=0&&index<rows().length)patch({active:index})},
  select:function(index){if(!binding||!state.open||state.status!=='ready'||state.submitting||state.confirming)return Promise.resolve();var option=rows()[index];if(!option)return Promise.resolve();if(option.confirmation){patch({confirming:option,acknowledged:false,error:null});return Promise.resolve()}return settle(binding,option)},
  acknowledge:function(value){if(state.open&&!state.submitting&&state.confirming)patch({acknowledged:value})},
  cancelConfirmation:function(){if(state.open&&!state.submitting&&state.confirming)patch({confirming:null,acknowledged:false})},
  confirm:function(){if(!binding||!state.open||state.submitting||!state.confirming||!state.acknowledged)return Promise.resolve();return settle(binding,state.confirming)},
  dismiss:function(options){if(!binding)return;binding.abort.abort();binding=null;publish(CLOSED);if(options&&options.focusComposer)deps.focusComposer()},
  dispose:function(){if(binding)binding.abort.abort();binding=null;publish(CLOSED);listeners.clear()}
 }
})`

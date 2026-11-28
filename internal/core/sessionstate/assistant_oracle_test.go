package sessionstate

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// Expected publication decisions come from the installed official reducer, not
// from this implementation. No transport or publication decision is substituted.
func TestInstalledSDKAssistantReducerParity(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for installed official reducer parity")
	}
	module := filepath.Join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-api-session-controller", "lib", "types", "client", "sessions", "assistant-stream.js")
	program := `import {pathToFileURL} from 'node:url';
const {ClientAssistantStream}=await import(pathToFileURL(process.argv[2]).href);
const event=(seq,type,turn=1,step=1,extra={})=>({type:'event',event:{seq,type,time:100,data:{turn,step,...extra},...(type==='assistant/message'?{surfaceOp:'append'}:{})}});
const start=(attemptId,revision,turn=1,step=1,startedAfterSeq=0)=>({type:'start',attemptId,revision,turn,step,startedAfterSeq});
const chunk=(attemptId,revision,index,text)=>({type:'chunk',attemptId,revision,index,time:20+index,chunk:{type:'text-delta',index:0,text}});
const end=(attemptId,revision,index,kind='committed',eventType='assistant/message',seq=1)=>({type:'end',attemptId,revision,index,outcome:kind==='abandoned'?{kind}:{kind,eventType,seq}});
const compact=[{type:'chunk',time:7,chunk:{type:'block-start',index:0,blockType:'text'}},{type:'text-chunks',time0:8,index:0,dt:[-2],texts:['one','二']},{type:'reasoning-chunks',time0:9,index:1,dt:[],texts:['reason']},{type:'tool-call-chunks',time0:10,index:2,dt:[3],id:'call',name:'read',args:['{','}']}];
const scenarios=[
 {name:'success, wrong step, retirement and next attempt',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,0,'first')],['durable',event(1,'assistant/message')],['frame',end('a',3,1)],['durable',event(2,'step/end',2)],['durable',event(3,'step/end')],['frame',start('b',4,2,1,3)],['frame',chunk('b',5,0,'second')]]},
 {name:'interrupted message',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,0,'partial')],['durable',event(1,'assistant/message',1,1,{interrupted:true})],['frame',end('a',3,1)]]},
 {name:'failed attempt and retry same step',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,0,'partial')],['durable',event(1,'assistant/attempt')],['frame',end('a',3,1,'committed','assistant/attempt')],['frame',start('b',4,1,1,1)],['frame',chunk('b',5,0,'retry')]]},
 {name:'abandonment',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,0,'partial')],['frame',end('a',3,1,'abandoned')]]},
 {name:'compact reconnect baseline and continuation',records:[event(4,'step/start')],baseline:{revision:7,activeAttempt:{attemptId:'base',startedAfterSeq:4,turn:3,step:2,nextIndex:6,stream:compact}},actions:[['frame',chunk('base',8,6,' suffix')],['durable',event(5,'assistant/message',3,2)],['frame',end('base',9,7,'committed','assistant/message',5)],['durable',event(6,'step/end',3,2)]]},
 {name:'unseen attempt suffix ignored',records:[event(0,'user/message')],actions:[['frame',chunk('unknown',1,4,'suffix')],['durable',event(1,'assistant/message')],['frame',end('unknown',2,5)]]},
 {name:'wrong turn and non-append do not stage',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,0,'live')],['durable',event(1,'assistant/message',9)],['durable',{type:'event',event:{...event(2,'assistant/message').event,surfaceOp:{op:'replace',startSeq:0,endSeq:0},sourceEventSeqs:[0]}}]]},
 {name:'dense index gap requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',chunk('a',2,2,'missing')]]},
 {name:'duplicate pending settlement requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['durable',event(1,'assistant/attempt')],['durable',event(1,'assistant/attempt')]]},
 {name:'new attempt before step retirement requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['durable',event(1,'assistant/message')],['frame',end('a',2,0)],['frame',start('b',3,2,1,1)]]},
 {name:'abandonment with pending settlement requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['durable',event(1,'assistant/attempt')],['frame',end('a',2,0,'abandoned')]]},
 {name:'missing committed settlement requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',end('a',2,0)]]},
 {name:'wrong committed settlement type requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['durable',event(1,'assistant/attempt')],['frame',end('a',2,0)]]},
 {name:'terminal index mismatch requests baseline',records:[event(0,'user/message')],actions:[['frame',start('a',1)],['frame',end('a',2,1,'abandoned')]]},
];
const normalize=result=>{if(!result)return {};if(result.type==='rebaseline')return {rebaseline:true};const value={};if(result.entry)value.entry=result.entry;if(result.attemptId)value.retire=result.attemptId;if(result.retireAttemptId)value.retire=result.retireAttemptId;return value;};
for(const scenario of scenarios){const reducer=new ClientAssistantStream();scenario.visible=reducer.replace(scenario.records,scenario.baseline);scenario.expected=scenario.actions.map(([kind,value])=>normalize(kind==='frame'?reducer.acceptFrame(value):reducer.acceptDurable(value)));}
console.log(JSON.stringify(scenarios));`
	script := filepath.Join(t.TempDir(), "official-assistant-oracle.mjs")
	if err := os.WriteFile(script, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("node", script, module)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("installed reducer: %v\n%s", err, output)
	}
	var scenarios []struct {
		Name     string              `json:"name"`
		Records  []json.RawMessage   `json:"records"`
		Baseline json.RawMessage     `json:"baseline"`
		Actions  [][]json.RawMessage `json:"actions"`
		Visible  []json.RawMessage   `json:"visible"`
		Expected []json.RawMessage   `json:"expected"`
	}
	if err := json.Unmarshal(output, &scenarios); err != nil {
		t.Fatalf("decode installed oracle: %v; node=%s; bytes=%d; output=%q", err, command.Path, len(output), output)
	}
	for _, scenario := range scenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			entries, err := nativeWindowRecords(scenario.Records)
			if err != nil {
				t.Fatal(err)
			}
			var reducer Assistant
			transient, err := reducer.replace(entries, scenario.Baseline)
			if err != nil {
				t.Fatal(err)
			}
			actual := nativeWindowValues(append(entries, transient...))
			expected := []any{}
			for _, raw := range scenario.Visible {
				var value any
				_ = json.Unmarshal(raw, &value)
				expected = append(expected, value)
			}
			assistantCompareJSON(t, "baseline", actual, expected)
			for index, action := range scenario.Actions {
				var kind string
				_ = json.Unmarshal(action[0], &kind)
				var result nativeAssistantResult
				if kind == "frame" {
					result = reducer.acceptFrame(action[1])
				} else {
					entry, ok, err := nativeWindowRecord(action[1])
					if err != nil || !ok {
						t.Fatalf("durable parse: %v", err)
					}
					result = reducer.acceptDurable(entry)
				}
				decision := map[string]any{}
				if result.rebaseline {
					decision["rebaseline"] = true
				}
				if result.entry != nil {
					decision["entry"] = result.entry.value
				}
				if result.retire != "" {
					decision["retire"] = result.retire
				}
				var expected any
				_ = json.Unmarshal(scenario.Expected[index], &expected)
				assistantCompareJSON(t, kind, decision, expected)
			}
		})
	}
	if err := os.MkdirAll(filepath.Join("..", "..", "..", ".cache"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("..", "..", "..", ".cache", "session-assistant-official-oracle.json"), output, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("compared %d installed official reducer scenarios", len(scenarios))
}
func assistantCompareJSON(t *testing.T, label string, actual, expected any) {
	t.Helper()
	a, _ := json.Marshal(actual)
	b, _ := json.Marshal(expected)
	var av, bv any
	_ = json.Unmarshal(a, &av)
	_ = json.Unmarshal(b, &bv)
	if !reflect.DeepEqual(av, bv) {
		t.Fatalf("%s decision differs from installed official reducer:\nactual %s\nexpected %s", label, a, b)
	}
}

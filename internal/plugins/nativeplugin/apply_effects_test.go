package nativeplugin

import (
	"reflect"
	"testing"
)

func TestApplyEffectsDisposeOnceInReverseRegistrationOrder(t *testing.T) {
	runtime := loadApplyFixture(t, applyDocument, `(function(){globalThis.__np={apply:function(ctx){var first=ctx.effect(function(){ctx.log("start-a");return function(){ctx.log("stop-a")}});ctx.effect(function(){ctx.log("start-b");return [function(){ctx.log("stop-b1")},function(){ctx.log("stop-b2")} ]});first();first();}}})()`)
	logs := func() []string {
		var values []string
		for _, problem := range runtime.Problems() {
			if problem.Code == "plugin_log" {
				values = append(values, problem.Message)
			}
		}
		return values
	}
	if got := logs(); !reflect.DeepEqual(got, []string{"start-a", "start-b", "stop-a"}) {
		t.Fatalf("effect setup/manual dispose=%v", got)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if got := logs(); !reflect.DeepEqual(got, []string{"start-a", "start-b", "stop-a", "stop-b2", "stop-b1"}) {
		t.Fatalf("unload cleanup=%v", got)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if len(logs()) != 5 {
		t.Fatalf("cleanup repeated: %v", logs())
	}
}

func TestApplyFailureRollsBackEffectsBeforeTheFallbackRenders(t *testing.T) {
	runtime := loadApplyFixture(t, applyDocument, `(function(){globalThis.__np={apply:function(ctx){ctx.effect(function(){ctx.log("acquired");return function(){ctx.log("released")}});throw new Error("apply failed");}}})()`)
	var logs []string
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" {
			logs = append(logs, problem.Message)
		}
	}
	if !reflect.DeepEqual(logs, []string{"acquired", "released"}) {
		t.Fatalf("failed apply leaked effect: %v", runtime.Problems())
	}
}

func TestApplyEffectsIgnoreIncidentalCleanupReturnValues(t *testing.T) {
	runtime := loadApplyFixture(t, applyDocument, `(function(){globalThis.__np={apply:function(ctx){ctx.effect(function(){return [function(){ctx.log("first")},function(){ctx.log("second");return true}]});ctx.effect(function(){return Promise.resolve(function(){ctx.log("async")})});}}})()`)
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	var logs []string
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" {
			logs = append(logs, problem.Message)
		}
	}
	if !reflect.DeepEqual(logs, []string{"async", "second", "first"}) {
		t.Fatalf("effect cleanup sequence: %v", runtime.Problems())
	}
}

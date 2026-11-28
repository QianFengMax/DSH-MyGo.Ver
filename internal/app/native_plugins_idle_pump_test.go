package app

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

const idleFrameDocument = `{"version":0,"plugin":{"name":"@mygo-fixture/idle-frame","entry":"logic.js","root":"r0"},"components":{"c0":{"render":"r0","hooks":[]}},"nodes":{"r0":{"kind":"text","value":"root"}}}`
const idleFrameLogic = `globalThis.__np={apply:function(){},start:function(ctx){ctx.hostCall('fixture.frame',{}).then(function(value){ctx.log(value)})}};`

func TestDesktopFramePumpsVisibleAndUnrenderedPluginWork(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	newRuntime := func() *nativeplugin.Runtime {
		host := nativeplugin.NewGojaHost(nativeplugin.GojaOptions{})
		instance, err := nativeplugin.LoadDocument([]byte(idleFrameDocument), []byte(idleFrameLogic), nativeplugin.Options{NewLogic: func() nativeplugin.LogicHost { return host }, Host: nativeplugin.HostServices{HostCall: func(string, any) (any, error) {
			started <- struct{}{}
			<-release
			return "idle-frame-call-finished", nil
		}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = instance.Close() })
		if _, err := host.Call("start", nativeplugin.Call{Component: "c0"}); err != nil {
			t.Fatal(err)
		}
		return instance
	}
	hidden, visible := newRuntime(), newRuntime()
	guard := time.NewTimer(time.Minute)
	defer guard.Stop()
	for range 2 {
		select {
		case <-started:
		case <-guard.C:
			t.Fatal("plugin host work did not start")
		}
	}
	frame := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Children(func() { visible.View(c) })
	}, 720, 480)
	frame.Frame()
	a := pluginTestDesktop()
	a.nativePlugins.Runtimes = []*nativeplugin.Runtime{hidden, visible}
	close(release)
	for hidden.PendingHostCalls() != 0 || visible.PendingHostCalls() != 0 {
		select {
		case <-guard.C:
			t.Fatal("host completions were not queued")
		default:
			runtime.Gosched()
		}
	}
	// This existing hook runs before the normal desktop shell frame is built.
	a.syncNativePluginSession()
	for label, instance := range map[string]*nativeplugin.Runtime{"unrendered": hidden, "visible": visible} {
		if got := instance.ProblemsText(); !strings.Contains(got, "idle-frame-call-finished") {
			t.Errorf("%s plugin work did not settle during desktop frame: %q", label, got)
		}
	}
}

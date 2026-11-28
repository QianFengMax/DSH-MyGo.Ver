package app

import (
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"

	"github.com/egoist/mygo/ui"
)

func TestNativeLayoutServiceSelection(t *testing.T) {
	a := &desktop{}
	service := a.nativeLayoutFace()
	if service.snapshot()["activePanelId"] != nil {
		t.Fatal("initial panel must be Conversation")
	}
	if err := service.selectPanel("missing-plugin-panel"); err == nil {
		t.Fatal("missing contribution was accepted")
	}
	if service.snapshot()["activePanelId"] != nil {
		t.Fatal("invalid selection changed the panel")
	}
	if err := service.selectPanel(nil); err != nil {
		t.Fatal(err)
	}
}

func TestNativeMainPanelFallsBackWhenKeyIsGone(t *testing.T) {
	a := &desktop{nativeMainPanelKey: "removed-plugin-panel"}
	rendered := false
	view := ui.NewTester(func(c *ui.Context) {
		if !a.nativeMainPanel(c) {
			rendered = true
			ui.Text(c, "conversation")
		}
	}, 320, 200)
	if !rendered || !view.HasText("conversation") {
		t.Fatalf("missing main panel did not fall back: %v", view.Texts())
	}
	if a.nativeMainPanelKey != "" {
		t.Fatalf("stale main panel key = %q", a.nativeMainPanelKey)
	}
}

func TestNativeLayoutNavigationSignalSupersedesAndCancelsRealPluginWork(t *testing.T) {
	a := &desktop{}
	document := `{"version":0,"plugin":{"name":"layout-navigation","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[]}},"styles":{"page":{"display":"flex","flexDirection":"column","width":640,"height":400,"gap":8},"button":{"width":240,"height":32}},"nodes":{
 "root":{"kind":"element","tag":"div","style":"page","children":["begin","invalid","select","status","reason"]},
 "begin":{"kind":"element","tag":"button","style":"button","events":{"onClick":"begin"},"children":["beginText"]},"beginText":{"kind":"text","value":"Begin navigation"},
 "invalid":{"kind":"element","tag":"button","style":"button","events":{"onClick":"invalid"},"children":["invalidText"]},"invalidText":{"kind":"text","value":"Invalid panel"},
 "select":{"kind":"element","tag":"button","style":"button","events":{"onClick":"select"},"children":["selectText"]},"selectText":{"kind":"text","value":"Select conversation"},
 "status":{"kind":"text","expr":"status"},"reason":{"kind":"text","expr":"reason"}}}`
	source := `(function(){var layout,current,previous,events=0,onabort=0,removed=0,throws=0,rejected=0,reasonName="pending",reasonSame=false,pendingUndefined=false;
 globalThis.__np={apply:function(ctx){layout=ctx.layout},
 begin:function(){previous=current;current=layout.beginNavigation();pendingUndefined=current.reason===undefined;current.addEventListener('abort',function(){events++},{once:true});var removedFn=function(){removed++};current.addEventListener('abort',removedFn);current.removeEventListener('abort',removedFn);var observed=current;current.onabort=function(){onabort++;var expected=observed.reason;try{observed.throwIfAborted()}catch(e){reasonName=e.name;reasonSame=e===expected&&observed.reason===expected}};if(previous){try{previous.throwIfAborted()}catch(e){throws++}}},
 invalid:function(){try{layout.selectPanel('not-registered')}catch(e){rejected++}},
 select:function(){layout.selectPanel(null)},
 reason:function(){return 'reason '+reasonName+' same '+reasonSame+' pendingUndefined '+pendingUndefined},
 status:function(){return 'aborted '+Boolean(current&&current.aborted)+' previous '+Boolean(previous&&previous.aborted)+' events '+events+' onabort '+onabort+' removed '+removed+' throws '+throws+' rejected '+rejected}
 };})();`
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"layout": a.nativeLayoutFace()}})
	view := ui.NewTester(runtime.View, 640, 400)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	click("Begin navigation")
	if !view.HasText("aborted false previous false events 0 onabort 0 removed 0 throws 0 rejected 0") {
		t.Fatalf("initial signal: %v", view.Texts())
	}
	click("Invalid panel")
	if !view.HasText("aborted false previous false events 0 onabort 0 removed 0 throws 0 rejected 1") {
		t.Fatalf("invalid selection cancelled pending navigation: %v", view.Texts())
	}
	click("Begin navigation")
	if !view.HasText("aborted false previous true events 1 onabort 1 removed 0 throws 1 rejected 1") {
		t.Fatalf("superseding signal did not cancel work: %v", view.Texts())
	}
	if !view.HasText("reason AbortError same true pendingUndefined true") {
		t.Fatalf("AbortSignal reason/throw identity mismatch: %v", view.Texts())
	}
	click("Select conversation")
	if !view.HasText("aborted true previous true events 2 onabort 2 removed 0 throws 1 rejected 1") {
		t.Fatalf("valid repeated selection did not cancel work: %v", view.Texts())
	}
	click("Begin navigation")
	a.disposeNativeLayout()
	view.Frame()
	if !view.HasText("aborted true previous true events 3 onabort 3 removed 0 throws 2 rejected 1") {
		t.Fatalf("layout disposal did not cancel work: %v", view.Texts())
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeLayoutRightbarReportsDriveFrameGeometryWithoutChangingDockOwner(t *testing.T) {
	a := &desktop{sessionID: "layout-session", sidebarCollapsed: true}
	savedWidth := rightbarWidthPreference
	rightbarWidthPreference = rightbarWidthState{}
	t.Cleanup(func() { rightbarWidthPreference = savedWidth })
	face := a.nativeLayoutFace().BindNativeService(nil).(map[string]any)
	open := face["openRightbar"].(func(bool, bool))
	closePanel := face["closeRightbar"].(func())
	var width float32
	var fullscreen, shown bool
	view := ui.NewTester(func(c *ui.Context) {
		width = a.rightbarColumnWidth(c)
		fullscreen = a.rightbarIsFullscreen(c)
		shown = a.rightbarPaneOpen()
		ui.Text(c, "layout")
	}, 1200, 700)
	open(true, false)
	view.Frame()
	if width != 540 || fullscreen || !shown {
		t.Fatalf("open: width=%v fullscreen=%v shown=%v", width, fullscreen, shown)
	}
	open(true, true)
	view.Frame()
	if width != 540 || !fullscreen || !shown {
		t.Fatalf("fullscreen retaining track: width=%v fullscreen=%v shown=%v", width, fullscreen, shown)
	}
	open(false, true)
	view.Frame()
	if width != 0 || !fullscreen || !shown {
		t.Fatalf("fullscreen without track: width=%v fullscreen=%v shown=%v", width, fullscreen, shown)
	}
	closePanel()
	view.Frame()
	if width != 0 || fullscreen || shown {
		t.Fatalf("close: width=%v fullscreen=%v shown=%v", width, fullscreen, shown)
	}
	if len(a.rightbar.sessions) != 0 || len(a.nativeWorkspace.sessions) != 0 {
		t.Fatal("presentation report created a second tab/expanded owner")
	}
	open(true, false)
	a.sessionID = "different-session"
	view.Frame()
	if width != 0 || shown {
		t.Fatal("previous Session report leaked into a different Session")
	}
	a.sessionID = "layout-session"
	a.clearNativeRightbarPresentation(a.project.Path, a.sessionID)
	view.Frame()
	if width != 0 || shown {
		t.Fatal("cleared occupant report still reserves frame space")
	}
}

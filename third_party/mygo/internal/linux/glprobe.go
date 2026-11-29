//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/platform"
)

// Surfaces draw with OpenGL only where it runs on a GPU. A software
// renderer, such as Mesa's llvmpipe in virtual machines and in WSL, redraws
// the whole window on the CPU every frame, many times the work of drawing
// in memory, which redraws what changed; and once a window has a GL
// context, GTK composites the window with OpenGL, so the choice is made
// before: with a context GDK makes for a window that never shows, as the
// surfaces' would be, as the first window of native UI is made.

var glProbe struct {
	device, probe  sync.Once
	hasDevice, gpu bool
	mode           string // "auto" (or ""), "gpu", "cpu": platform.AppOptions.NativeUIMode
	report         func(platform.RenderProbe)
	reported       bool
}

// setNativeUIMode records how native UI should draw, and where to report what
// the probe found. It runs before the first window exists.
func setNativeUIMode(mode string, report func(platform.RenderProbe)) {
	switch mode {
	case "gpu", "cpu":
		glProbe.mode = mode
	default:
		glProbe.mode = "auto"
	}
	glProbe.report = report
}

// hasGPUDevice reports whether the system has a device OpenGL could draw
// on (gpuDevice), saying once when it has none.
func hasGPUDevice() bool {
	glProbe.device.Do(func() {
		glProbe.hasDevice = gpuDevice()
	})
	return glProbe.hasDevice
}

// gdkWindowAttr is GdkWindowAttr, for gdk_window_new.
type gdkWindowAttr struct {
	title                     ptr
	eventMask                 int32
	x, y, width, height       int32
	wclass                    int32
	visual                    ptr
	windowType                int32
	cursor                    ptr
	wmclassName, wmclassClass ptr
	overrideRedirect          int32
	typeHint                  int32
}

// gpuGL reports whether GDK's OpenGL contexts draw on a GPU.
//
// The mode decides first: "cpu" never draws with a context, and "gpu" draws
// with one even where the probe would have said the CPU does, since a user who
// chose hardware knows better than a heuristic. "auto" — the default — asks the
// machine once, and the answer is silent unless it is a fallback the user may
// want to know about: a working GPU is the expected case, not news.
func gpuGL() bool {
	glProbe.probe.Do(func() {
		// MYGO_GPU=1 draws with OpenGL wherever GDK makes a context, on
		// the CPU too: tests of the GL surface run so without a GPU. The
		// renderer calls OpenGL through libepoxy all the same, which GTK
		// links but a program run by an emulator, as box64, may not load:
		// a GtkGLArea would then show nothing.
		forced := os.Getenv("MYGO_GPU")
		switch {
		case forced == "0":
			glProbe.gpu = false
			reportProbe(platform.RenderProbe{Failure: "MYGO_GPU=0"})
			return
		case forced == "1":
			if _, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				reportProbe(platform.RenderProbe{Failure: "no libepoxy"})
				return
			}
			glProbe.gpu = true
			reportProbe(platform.RenderProbe{Hardware: true, Renderer: "forced (MYGO_GPU=1)"})
			return
		}
		switch glProbe.mode {
		case "cpu":
			reportProbe(platform.RenderProbe{Failure: "software rendering chosen in settings"})
			return
		case "gpu":
			if !hasGPUDevice() {
				reportProbe(platform.RenderProbe{Failure: "hardware rendering chosen, but the system has no GPU device"})
				return
			}
			renderer, failure, es := probeGL()
			if renderer == "" || softwareGL(renderer) {
				glProbe.gpu = true // the user asked for the GPU: a GL area either way
				reportProbe(platform.RenderProbe{Renderer: renderer, Failure: failure, ES: es})
				log.Printf("mygo: native UI draws with OpenGL as chosen: %s", describeProbe(renderer, failure))
				return
			}
			glProbe.gpu = true
			reportProbe(platform.RenderProbe{Hardware: true, Renderer: renderer, ES: es})
			return
		}
		if !hasGPUDevice() {
			failure := "no GPU device"
			if _, err := os.Stat("/dev/dxg"); err == nil {
				failure = "Mesa draws on the CPU in WSL, unless GALLIUM_DRIVER=d3d12"
			}
			reportProbe(platform.RenderProbe{Failure: failure})
			log.Printf("mygo: native UI draws on the CPU: %s", failure)
			return
		}
		renderer, failure, es := probeGL()
		switch {
		case renderer == "":
			reportProbe(platform.RenderProbe{Failure: failure})
			log.Printf("mygo: native UI draws on the CPU: %s", describeProbe(renderer, failure))
		case softwareGL(renderer):
			reportProbe(platform.RenderProbe{Renderer: renderer, ES: es})
			log.Printf("mygo: native UI draws on the CPU: the only context drew with %s", renderer)
		default:
			glProbe.gpu = true
			reportProbe(platform.RenderProbe{Hardware: true, Renderer: renderer, ES: es})
		}
	})
	return glProbe.gpu
}

// reportProbe hands the answer to the app once, on the UI thread, whatever the
// probe found.
func reportProbe(p platform.RenderProbe) {
	if glProbe.reported || glProbe.report == nil {
		return
	}
	glProbe.reported = true
	glProbe.report(p)
}

// describeProbe names what the probe found for a log line.
func describeProbe(renderer, failure string) string {
	switch {
	case failure != "" && renderer != "":
		return failure + " (" + renderer + ")"
	case failure != "":
		return failure
	case renderer != "":
		return "OpenGL drew with " + renderer
	}
	return "no OpenGL context"
}

// gpuHardware reports whether the GPU is what draws, for a diagnostic.
func gpuHardware() bool { return glProbe.gpu }

func softwareGL(renderer string) bool {
	r := strings.ToLower(renderer)
	for _, s := range []string{"llvmpipe", "softpipe", "swrast", "software rasterizer"} {
		if strings.Contains(r, s) {
			return true
		}
	}
	return false
}

// gdkGL holds GDK's functions of OpenGL contexts.
var gdkGL struct {
	once           sync.Once
	ok             bool
	createContext  func(w ptr, err *ptr) ptr
	requireVersion func(c ptr, major, minor int32)
	setUseES       func(c ptr, use int32) // GTK 3.22
	realize        func(c ptr, err *ptr) bool
	currentOnce    sync.Once
	currentOK      bool
	makeCurrent    func(c ptr)
	clearCurrent   func()
}

func loadGDKGL() bool {
	g := &gdkGL
	g.once.Do(func() {
		g.ok = bind(libGDK, &g.createContext, "gdk_window_create_gl_context") &&
			bind(libGDK, &g.requireVersion, "gdk_gl_context_set_required_version") &&
			bind(libGDK, &g.realize, "gdk_gl_context_realize")
		if !bind(libGDK, &g.setUseES, "gdk_gl_context_set_use_es") {
			g.setUseES = nil
		}
	})
	return g.ok
}

// loadGDKGLMakeCurrent binds the two calls that activate a context, which
// only the probe and the context choice need.
func loadGDKGLMakeCurrent() bool {
	g := &gdkGL
	g.currentOnce.Do(func() {
		g.currentOK = bind(libGDK, &g.makeCurrent, "gdk_gl_context_make_current") &&
			bind(libGDK, &g.clearCurrent, "gdk_gl_context_clear_current")
	})
	return g.currentOK
}

// epoxyGL is libepoxy's glGetString, the one way to read the renderer of a
// context GTK made: the function is exported as a pointer to the real one.
var epoxyGL struct {
	once      sync.Once
	ok        bool
	getString func(name uint32) ptr
}

func loadEpoxyGL() bool {
	epoxyGL.once.Do(func() {
		lib, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		sym, err := purego.Dlsym(lib, "epoxy_glGetString")
		if err != nil || sym == 0 {
			return
		}
		purego.RegisterFunc(&epoxyGL.getString, **(**uintptr)(unsafe.Pointer(&sym)))
		epoxyGL.ok = epoxyGL.getString != nil
	})
	return epoxyGL.ok
}

// glRendererEnum is GL_RENDERER.
const glRendererEnum = 0x1F01

// glFlavor records which flavor of OpenGL the probe found drawing on
// hardware. Most ARM SoCs expose OpenGL ES alone, and asking GDK for desktop
// OpenGL there does not fail — Mesa answers with llvmpipe, drawing on the CPU —
// so the flavor has to be decided once, by probing, and then reused.
var glFlavor struct {
	once  sync.Once
	known bool
	es    bool
}

// setGLFlavor records the flavor the probe settled on.
func setGLFlavor(es bool) {
	glFlavor.once.Do(func() { glFlavor.known, glFlavor.es = true, es })
}

// glContext makes and realizes an OpenGL context for a GdkWindow, as the
// renderer draws with, ignoring which renderer it settled on.
func glContext(win ptr) (ctx, gerr ptr) {
	ctx, gerr, _ = glContextWithRenderer(win)
	return ctx, gerr
}

// glContextWithRenderer makes and realizes an OpenGL context for a GdkWindow,
// as the renderer draws with, and reports the renderer drawing with it.
//
// The flavor the probe chose is used when it has run, since it already knows
// whether this GPU has desktop OpenGL or only OpenGL ES. Otherwise both are
// tried and a hardware renderer wins, so a context GDK would have drawn with
// llvmpipe on the CPU is not the one returned.
func glContextWithRenderer(win ptr) (ctx, gerr ptr, renderer string) {
	if !loadGDKGL() {
		return 0, 0, ""
	}
	forced := os.Getenv("MYGO_GL")
	if gdkGL.setUseES != nil && (forced == "es" || forced == "gl") {
		es := forced == "es"
		c, e, name := realizeGLContext(win, es)
		if c != 0 {
			// A forced flavor is still the flavor this process draws with, so
			// later windows reuse it and the probe reports it.
			setGLFlavor(es)
		}
		return c, e, name
	}
	if glFlavor.known && gdkGL.setUseES != nil {
		es := glFlavor.es
		ctx, gerr, _ = realizeGLContext(win, es)
		if ctx != 0 {
			return ctx, 0, ""
		}
		// The chosen flavor cannot draw here after all; fall through and let
		// the other one try rather than report a failure nothing explains.
		if gerr != 0 {
			gErrorFree(gerr)
			gerr = 0
		}
	}
	var fallback ptr
	var fallbackErr ptr
	var fallbackRenderer string
	for _, es := range []bool{false, true} {
		if es && gdkGL.setUseES == nil {
			break
		}
		c, e, name := realizeGLContext(win, es)
		if c == 0 {
			if fallback == 0 && fallbackErr == 0 {
				fallbackErr = e
			}
			continue
		}
		if name != "" && !softwareGL(name) {
			if fallback != 0 {
				gObjectUnref(fallback)
			}
			if fallbackErr != 0 {
				gErrorFree(fallbackErr)
			}
			setGLFlavor(es)
			return c, 0, name
		}
		// GDK fell back to the CPU for this flavor. Keep the first such context
		// in case the other flavor is software too, and still try the other.
		if fallback == 0 {
			fallback, fallbackRenderer = c, name
			continue
		}
		gObjectUnref(c)
	}
	return fallback, fallbackErr, fallbackRenderer
}

// realizeGLContext makes, realizes and activates one context of a flavor.
// It returns the context, the GError of a failure, and the name of the
// renderer drawing with it, which is empty when the context cannot be made
// current on this machine.
func realizeGLContext(win ptr, es bool) (ctx, gerr ptr, renderer string) {
	g := &gdkGL
	if ctx = g.createContext(win, &gerr); ctx == 0 {
		return 0, gerr, ""
	}
	if es {
		g.setUseES(ctx, 1)
		g.requireVersion(ctx, 3, 0)
	} else {
		g.requireVersion(ctx, 3, 3)
	}
	if !g.realize(ctx, &gerr) {
		gObjectUnref(ctx)
		return 0, gerr, ""
	}
	// Realizing is not enough to know what draws: the renderer of a context
	// says whether it is the GPU or Mesa on the CPU, and only a current
	// context answers.
	if !loadGDKGLMakeCurrent() || !loadEpoxyGL() {
		return ctx, 0, ""
	}
	gdkGL.makeCurrent(ctx)
	renderer = goStr(epoxyGL.getString(glRendererEnum))
	gdkGL.clearCurrent()
	return ctx, 0, renderer
}

// probeGL makes an OpenGL context as a GtkGLArea would and returns the name of
// its renderer, why there is none, and whether that context was OpenGL ES.
func probeGL() (renderer, failure string, es bool) { return probeGLWith(nil) }

// probeGLWith is probeGL, which passes the window it makes to made, when
// set, for tests to watch.
func probeGLWith(made func(win ptr)) (renderer, failure string, es bool) {
	var (
		windowNew     func(parent ptr, attr *gdkWindowAttr, mask int32) ptr
		windowDestroy func(w ptr)
		haveSyms      = loadGDKGL() && loadGDKGLMakeCurrent()
	)
	for name, fn := range map[string]any{
		"gdk_window_new": &windowNew, "gdk_window_destroy": &windowDestroy,
	} {
		haveSyms = bind(libGDK, fn, name) && haveSyms
	}
	if !haveSyms {
		return "", "GDK has no OpenGL", false
	}
	if !loadEpoxyGL() {
		return "", "no libepoxy", false
	}

	const inputOutput, toplevel = 0, 1
	win := windowNew(0, &gdkWindowAttr{width: 1, height: 1, wclass: inputOutput, windowType: toplevel}, 0)
	if win == 0 {
		return "", "cannot make a window", false
	}
	if made != nil {
		made(win)
	}
	// gdk_window_destroy drops the reference gdk_window_new gave, and the
	// GL context GDK made for painting the window. GDK keeps one of its
	// own until the window system says the window is gone, X11 with a
	// DestroyNotify GDK handles later in the main loop: dropping that one
	// too would free the window before, and have GDK handle the event on
	// freed memory.
	defer windowDestroy(win)
	// glContext already prefers a hardware renderer over the software one
	// GDK falls back to, and answers with the renderer it chose.
	ctx, gerr, chosen := glContextWithRenderer(win)
	if ctx == 0 {
		return "", failed(gerr), false
	}
	defer gObjectUnref(ctx)
	es = glFlavor.known && glFlavor.es
	if chosen != "" {
		return chosen, "", es
	}
	// GDK realizes contexts it cannot make current on some machines
	// without a GPU: OpenGL then tells nothing, and libepoxy aborts the
	// first call of most of its functions.
	gdkGL.makeCurrent(ctx)
	defer gdkGL.clearCurrent()
	if renderer = goStr(epoxyGL.getString(glRendererEnum)); renderer == "" {
		return "", "OpenGL has no current context", es
	}
	return renderer, "", es
}

// failed describes a GError of GDK's OpenGL.
func failed(gerr ptr) string {
	if err := gErr(gerr); err != nil {
		return err.Error()
	}
	return "no OpenGL context"
}

// gpuDevice reports whether the system has a device OpenGL could draw on:
// NVIDIA's, or a render node of a DRM driver with 3D. Mesa draws on the
// CPU, loading as much as the probe would for nothing, on display-only
// drivers, as virtual machines and servers have, and on WSL's device
// unless GALLIUM_DRIVER=d3d12 gives it the GPU.
func gpuDevice() bool { return gpuDeviceIn("/", os.Getenv("GALLIUM_DRIVER")) }

// displayOnly are DRM drivers that only show what the CPU drew.
var displayOnly = map[string]bool{
	"simpledrm": true, "simple-framebuffer": true, "bochs": true, "bochs-drm": true, "cirrus": true,
	"cirrus-qemu": true, "vboxvideo": true, "hyperv_drm": true, "ast": true, "mgag200": true, "udl": true,
	"vkms": true,
}

func gpuDeviceIn(root, gallium string) bool {
	if m, _ := filepath.Glob(filepath.Join(root, "dev", "nvidia*")); len(m) > 0 {
		return true
	}
	nodes, _ := filepath.Glob(filepath.Join(root, "sys", "class", "drm", "renderD*"))
	for _, node := range nodes {
		driver, err := os.Readlink(filepath.Join(node, "device", "driver"))
		if err != nil || !displayOnly[filepath.Base(driver)] {
			return true // a GPU's, or one to probe
		}
	}
	if _, err := os.Stat(filepath.Join(root, "dev", "dxg")); err == nil {
		return gallium == "d3d12"
	}
	return false
}

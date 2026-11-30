package app

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"dsh-mygo/internal/core/workspace"
	_ "dsh-mygo/packages/mygo-ui"
	_ "dsh-mygo/packages/plugin-default-model"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// Main runs the native desktop application and its update-helper mode.
func Main() {
	if handled, err := runAppBundleUpdateHelper(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		reportStartupError(err)
		os.Exit(1)
	}
}

func run() error {
	stateDir := flag.String("state", "", "DSH-MyGo data directory")
	project := flag.String("project", "", "open a project folder")
	runtimeDir := flag.String("runtime", os.Getenv("DSH_MYGO_RUNTIME"), "DSH runtime install directory")
	node := flag.String("node", os.Getenv("DSH_MYGO_NODE"), "Node.js executable")
	providerEnv := flag.Bool("use-provider-env", false, "opt in to provider configuration in this process environment")
	readOnly := flag.Bool("read-only", false, "run DSH with the read-only sandbox policy")
	flag.Parse()

	// Built-in plugin packages register their slot contributions from init; the
	// kernel only stores and renders what was registered.

	// A packaging bug that ends startup before the first window would otherwise
	// look like "nothing happens": resolve a writable directory, keep the exact
	// reason, and surface it in a dialog instead of exiting silently.
	absoluteState, err := resolveStateDir(*stateDir)
	if err != nil {
		return err
	}
	if *node == "" {
		*node = discoverNode()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	app := &desktop{ctx: ctx, runtimeDir: *runtimeDir, node: *node, stateDir: absoluteState, providerEnv: *providerEnv, permissionMode: "workspace-write", launchedWithProject: *project != "", onboardingPreview: os.Getenv("DSH_MYGO_ONBOARDING") != ""}
	if *readOnly {
		app.permissionMode = "read-only"
	}
	app.store, err = workspace.Open(filepath.Join(absoluteState, "workspace.json"))
	if err != nil {
		app.storageError = err.Error()
	} else {
		app.projects = app.store.Snapshot().Projects
	}

	mygo.App.SetName("DSH-MyGo")
	mygo.App.SetLanguages("zh-CN", "en", "ja", "es", "fr", "de", "ru", "pt")
	mygo.Theme.SetSource(mygo.ThemeDark)
	mygo.App.SetPath(mygo.PathUserData, absoluteState)
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	// The renderer is chosen before any window exists, so the sidecar file is
	// read here rather than with the rest of the preferences.
	app.loadRenderMode()
	app.applyRenderMode()
	if app.runtimeDir == "" {
		// A runtime installed by the in-app updater wins over discovery: the
		// explicit -runtime flag still overrides it. The saved preference is
		// validated like any other candidate — a stale path to a deleted or
		// half-installed runtime must fall through to discovery instead of
		// poisoning every later host start.
		app.loadClientPreferences()
		if preferred := app.settings.runtimeDirPreference; isInstalledRuntimeRoot(preferred) {
			app.runtimeDir = preferred
		}
	}
	if app.runtimeDir == "" {
		app.runtimeDir = discoverRuntime(absoluteState)
	}
	transparent, material := app.prepareHostDisplayWindow(runtime.GOOS)
	mygo.App.WhenReady(func() {
		app.window = mygo.NewWindow(nativeMainWindowOptions(app, transparent, material))
		// Closing hides into the tray and an ordinary quit asks the Host first;
		// both belong to the window chrome (official_window.go, official_tray.go).
		app.installWindowChrome()
		// Native plugins load from their own goroutine once the window exists:
		// binding the official primitives, reading <stateDir>/native-plugins and
		// starting each logic module never sits between the user and the first
		// frame, and a broken plugin reports itself in the plugin page instead of
		// stopping startup.
		app.registerOFMSection()
		app.startNativePlugins()
		mygo.App.OnSecondInstance(func(args []string, cwd string) {
			app.activate()
			for i, arg := range args {
				if (arg == "--project" || arg == "-project") && i+1 < len(args) {
					path := args[i+1]
					if !filepath.IsAbs(path) {
						path = filepath.Join(cwd, path)
					}
					app.window.Update(func() { app.selectProject(path) })
					break
				}
			}
		})
		if app.store != nil {
			switch {
			case *project != "":
				app.selectProject(*project)
			case len(app.projects) > 0:
				if selected := app.store.Snapshot().SelectedPath; selected != "" {
					app.selectProject(selected)
				}
			default:
				// First launch: own a default workspace and connect immediately,
				// the way the installed desktop opens into its default workspace
				// instead of leaving the window without a kernel.
				if dir, err := ensureDefaultWorkspace(absoluteState); err == nil {
					app.selectProject(dir)
				}
			}
		}
		app.activate()
		app.startDesktopLifecycle()
	})
	startUploadProbe(app)
	err = mygo.App.Run()
	cancel()
	app.closeRuntime()
	return err
}

// apps/desktop/src/main.ts:264-276 configures whole-window DIP dimensions and
// the Windows caption overlay. Native UI is the counterpart here, never a URL.
func nativeMainWindowOptions(app *desktop, transparent bool, material mygo.Vibrancy) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title: "DSH-MyGo", Width: 1280, Height: 820, MinWidth: 520, MinHeight: 600,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 40,
		Transparent: transparent, Vibrancy: material,
		BackgroundColor: "#1b1b1c", Content: ui.View(app.view),
		// The official desktop keeps DevTools available in packaged builds:
		// F12 and Ctrl+Shift+I toggle the native UI inspector.
		Page: mygo.PageOptions{DevTools: mygo.DevToolsEnabled},
	}
}

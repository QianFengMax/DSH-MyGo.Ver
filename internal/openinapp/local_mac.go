package openinapp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

const platformDarwin = "darwin"

const (
	locatorMacBundle locatorKind = locatorGitHubDesktop + 1 + iota
	locatorMacFixed
	locatorMacXcode
)

func macBundle(id string, names ...string) localAppSpec {
	return localAppSpec{id: id, locators: []locator{{kind: locatorMacBundle, candidates: names}}}
}

// localMacCatalog mirrors catalog.ts's darwin sources and menu order. Fixed
// entries ship with macOS; named bundles are verified under the application roots.
var localMacCatalog = []localAppSpec{
	{id: "finder", locators: []locator{{kind: locatorMacFixed, name: "open", root: "/System/Library/CoreServices/Finder.app"}}},
	macBundle("cursor", "Cursor.app"),
	macBundle("vscode", "Visual Studio Code.app"),
	macBundle("vscodeinsiders", "Visual Studio Code - Insiders.app"),
	macBundle("windsurf", "Windsurf.app"),
	macBundle("zed", "Zed.app", "Zed Preview.app"),
	macBundle("sublimetext", "Sublime Text.app"),
	{id: "xcode", locators: []locator{{kind: locatorMacXcode}}},
	macBundle("androidstudio", "Android Studio.app"),
	macBundle("intellij", "IntelliJ IDEA.app", "IntelliJ IDEA Ultimate.app", "IntelliJ IDEA CE.app"),
	macBundle("pycharm", "PyCharm.app", "PyCharm Professional.app", "PyCharm CE.app", "PyCharm Community.app"),
	macBundle("webstorm", "WebStorm.app"),
	macBundle("phpstorm", "PhpStorm.app"),
	macBundle("goland", "GoLand.app"),
	macBundle("rider", "Rider.app", "JetBrains Rider.app"),
	macBundle("rustrover", "RustRover.app"),
	macBundle("fork", "Fork.app"),
	macBundle("sourcetree", "Sourcetree.app"),
	macBundle("github", "GitHub Desktop.app"),
	macBundle("tower", "Tower.app"),
	macBundle("gitkraken", "GitKraken.app"),
	macBundle("smartgit", "SmartGit.app"),
	macBundle("sublimemerge", "Sublime Merge.app"),
	macBundle("ghostty", "Ghostty.app"),
	macBundle("warp", "Warp.app"),
	macBundle("iterm", "iTerm.app"),
	macBundle("kitty", "kitty.app"),
	{id: "terminal", locators: []locator{{kind: locatorMacFixed, name: "open", args: []string{"-a", "Terminal"}, root: "/System/Applications/Utilities/Terminal.app"}}},
}

func localCatalogFor(platform string) []localAppSpec {
	switch platform {
	case platformWindows:
		return localCatalog
	case platformDarwin:
		return localMacCatalog
	default:
		return nil
	}
}

func localEntryFor(platform, id string) (localAppSpec, bool) {
	if platform == platformWindows {
		return localEntry(id)
	}
	for _, entry := range localCatalogFor(platform) {
		if entry.id == id {
			return entry, true
		}
	}
	return localAppSpec{}, false
}

func (o *LocalOpener) locateMac(ctx context.Context, entry localAppSpec) (localLaunch, bool) {
	for _, source := range entry.locators {
		switch source.kind {
		case locatorMacFixed:
			return localLaunch{command: source.name, args: source.args, iconPath: source.root}, true
		case locatorMacBundle:
			for _, root := range o.internals.applicationRoots {
				for _, name := range source.candidates {
					bundle := filepath.Join(root, name)
					if isDirectory(bundle) {
						return localLaunch{command: "open", args: []string{"-a", bundle}, iconPath: bundle}, true
					}
				}
			}
		case locatorMacXcode:
			developer, err := o.internals.runHostCommand(ctx, "xcode-select", "-p")
			if err != nil {
				continue
			}
			bundle := filepath.Dir(filepath.Dir(strings.TrimSpace(developer)))
			if !strings.HasSuffix(bundle, ".app") || !isDirectory(bundle) {
				continue
			}
			return localLaunch{command: "xed", iconPath: bundle,
				fallback: &localLaunch{command: "open", args: []string{"-a", bundle}}}, true
		}
	}
	return localLaunch{}, false
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// runLocalLaunch applies Xcode's official xed -> open -a fallback, while other
// applications retain their single verified launcher.
func (o *LocalOpener) runLocalLaunch(ctx context.Context, launch localLaunch) error {
	err := o.internals.runLaunch(ctx, launch)
	if err == nil || launch.fallback == nil {
		return err
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return o.internals.runLaunch(ctx, *launch.fallback)
}

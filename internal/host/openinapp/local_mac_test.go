package openinapp

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLocalMacResolvesVerifiedBundlesInOfficialOrder(t *testing.T) {
	f := newLocalFixture(t)
	system := f.mkdir("Applications")
	user := f.mkdir("home", "Applications")
	for _, bundle := range []string{"Zed Preview.app", "IntelliJ IDEA CE.app", "JetBrains Rider.app", "Cursor.app"} {
		if err := os.Mkdir(filepath.Join(user, bundle), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(system, "Cursor.app"), 0700); err != nil {
		t.Fatal(err)
	}
	// A file with a bundle name is not an installed application.
	f.writeFile("Applications", "Visual Studio Code.app")
	internals := f.internals()
	internals.platform = platformDarwin
	internals.applicationRoots = []string{system, user}
	opener := newLocalOpener(internals)
	apps, err := opener.List(context.Background())
	want := []string{"finder", "cursor", "zed", "intellij", "rider", "terminal"}
	if err != nil || !slices.Equal(appIDs(apps), want) {
		t.Fatalf("List = %v, %v; want %v", appIDs(apps), err, want)
	}
	target := f.mkdir("workspace with spaces")
	if err := opener.Open(context.Background(), "cursor", target); err != nil {
		t.Fatal(err)
	}
	launch := f.launches[len(f.launches)-1]
	wantArgs := []string{"-a", filepath.Join(system, "Cursor.app"), target}
	if launch.command != "open" || !slices.Equal(launch.args, wantArgs) {
		t.Fatalf("launch = %s %v; want open %v", launch.command, launch.args, wantArgs)
	}
	for _, id := range []string{"finder", "terminal"} {
		if err := opener.Open(context.Background(), id, target); err != nil {
			t.Fatal(err)
		}
	}
	finder := f.launches[1]
	terminal := f.launches[2]
	if finder.command != "open" || !slices.Equal(finder.args, []string{target}) ||
		terminal.command != "open" || !slices.Equal(terminal.args, []string{"-a", "Terminal", target}) {
		t.Fatalf("fixed launches = %+v / %+v", finder, terminal)
	}
	for _, command := range f.hostCommands {
		if command != "xcode-select -p" {
			t.Fatalf("macOS probed a Windows source: %q", command)
		}
	}
	if err := os.Remove(filepath.Join(system, "Cursor.app")); err != nil {
		t.Fatal(err)
	}
	f.launchErrors = []error{fs.ErrNotExist}
	if err := opener.Open(context.Background(), "cursor", target); err != nil {
		t.Fatal(err)
	}
	refreshed := f.launches[len(f.launches)-1]
	if !slices.Equal(refreshed.args, []string{"-a", filepath.Join(user, "Cursor.app"), target}) {
		t.Fatalf("refresh did not switch to the remaining installed bundle: %v", refreshed.args)
	}
}

func TestLocalMacXcodeUsesSelectedBundleAndLaunchFallback(t *testing.T) {
	f := newLocalFixture(t)
	bundle := f.mkdir("Developer Apps", "Xcode Beta.app")
	developer := filepath.Join(bundle, "Contents", "Developer")
	internals := f.internals()
	internals.platform = platformDarwin
	internals.applicationRoots = []string{}
	internals.runHostCommand = func(_ context.Context, command string, args ...string) (string, error) {
		if command == "xcode-select" && slices.Equal(args, []string{"-p"}) {
			return developer + "\n", nil
		}
		return "", errors.New("unexpected command")
	}
	opener := newLocalOpener(internals)
	apps, err := opener.List(context.Background())
	if err != nil || !slices.Equal(appIDs(apps), []string{"finder", "xcode", "terminal"}) {
		t.Fatalf("List = %v, %v", appIDs(apps), err)
	}
	target := f.mkdir("workspace")
	f.launchErrors = []error{fs.ErrNotExist, nil}
	if err := opener.Open(context.Background(), "xcode", target); err != nil {
		t.Fatal(err)
	}
	if len(f.launches) != 2 || f.launches[0].command != "xed" || !slices.Equal(f.launches[0].args, []string{target}) ||
		f.launches[1].command != "open" || !slices.Equal(f.launches[1].args, []string{"-a", bundle, target}) {
		t.Fatalf("Xcode launches = %+v", f.launches)
	}
	f.launchErrors = []error{nil}
	if err := opener.Open(context.Background(), "xcode", target); err != nil || len(f.launches) != 3 {
		t.Fatalf("successful xed should not use fallback: %v, %+v", err, f.launches)
	}
}

func TestLocalMacCommandLineToolsDoNotAdvertiseXcode(t *testing.T) {
	f := newLocalFixture(t)
	internals := f.internals()
	internals.platform = platformDarwin
	internals.applicationRoots = []string{}
	internals.runHostCommand = func(context.Context, string, ...string) (string, error) {
		return "/Library/Developer/CommandLineTools\n", nil
	}
	apps, err := newLocalOpener(internals).List(context.Background())
	if err != nil || !slices.Equal(appIDs(apps), []string{"finder", "terminal"}) {
		t.Fatalf("List = %v, %v; command-line tools are not an Xcode bundle", appIDs(apps), err)
	}
}

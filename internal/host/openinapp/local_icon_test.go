package openinapp

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalBundleIconRequiresAnInstalledResource(t *testing.T) {
	f := newLocalFixture(t)
	bundle := f.mkdir("Editor.app")
	internals := f.internals()
	internals.platform = platformDarwin
	internals.runHostCommand = func(context.Context, string, ...string) (string, error) {
		return "", errors.New("plist unavailable")
	}
	opener := newLocalOpener(internals)
	if icon, err := opener.bundleIcon(context.Background(), bundle); !errors.Is(err, fs.ErrNotExist) || len(icon.Bytes) != 0 {
		t.Fatalf("bundle without resources = %+v, %v", icon, err)
	}
	resources := filepath.Join(bundle, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "unrelated.png"), []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	if icon, err := opener.bundleIcon(context.Background(), bundle); !errors.Is(err, fs.ErrNotExist) || len(icon.Bytes) != 0 {
		t.Fatalf("bundle without icns = %+v, %v", icon, err)
	}
}

func TestLocalBundleIconCleansTemporaryOutputAfterConverterFailure(t *testing.T) {
	f := newLocalFixture(t)
	bundle := f.mkdir("App with spaces.app")
	resources := filepath.Join(bundle, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0700); err != nil {
		t.Fatal(err)
	}
	resource := filepath.Join(resources, "Real Icon.icns")
	if err := os.WriteFile(resource, []byte("invalid icns"), 0600); err != nil {
		t.Fatal(err)
	}
	var output string
	internals := f.internals()
	internals.platform = platformDarwin
	internals.runHostCommand = func(_ context.Context, command string, args ...string) (string, error) {
		if command == "plutil" {
			return `{"CFBundleIconFile":"Real Icon"}`, nil
		}
		if command == "sips" {
			if len(args) != 8 || args[5] != resource || args[6] != "--out" {
				t.Fatalf("converter must receive the actual declared resource as one argument: %v", args)
			}
			output = args[7]
			if err := os.WriteFile(output, []byte("partial output"), 0600); err != nil {
				t.Fatal(err)
			}
			return "", errors.New("sips rejected the invalid resource")
		}
		t.Fatalf("unexpected command %q", command)
		return "", nil
	}
	icon, err := newLocalOpener(internals).bundleIcon(context.Background(), bundle)
	if err == nil || len(icon.Bytes) != 0 || output == "" {
		t.Fatalf("failed conversion returned %+v, %v (output %q)", icon, err, output)
	}
	if _, err := os.Stat(filepath.Dir(output)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("temporary conversion workspace was retained: %v", err)
	}
}

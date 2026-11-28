package attachmentdrop

import (
	"os"
	"path/filepath"
	"testing"
)

// FileFromPath reads the members a desktop drop knows without browser File
// objects: the leaf name, byte length, modification time, and absolute path.
func TestFileFromPathReadsTheFilesystem(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := FileFromPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if file.Name != "notes.md" || file.Size != 5 || file.Path != path || file.Dir {
		t.Fatalf("file = %+v", file)
	}
	if file.MediaType != "text/markdown" {
		t.Fatalf("media type = %q", file.MediaType)
	}
	if file.ModifiedMS == 0 {
		t.Fatal("modification time missing")
	}
	folder, err := FileFromPath(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !folder.Dir || folder.Size != 0 || folder.Path != dir {
		t.Fatalf("folder = %+v", folder)
	}
	if _, err := FileFromPath(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing path did not fail")
	}
}

// The declared media type comes from the file name, and an unknown name stays
// untyped, as a browser File does.
func TestMediaTypeForName(t *testing.T) {
	cases := map[string]string{
		"shot.PNG":      "image/png",
		"photo.jpeg":    "image/jpeg",
		"anim.webp":     "image/webp",
		"paper.pdf":     "application/pdf",
		"notes.md":      "text/markdown",
		"unknown":       "",
		"archive.weird": "",
		".env":          "",
	}
	for name, want := range cases {
		if got := MediaTypeForName(name); got != want {
			t.Errorf("MediaTypeForName(%q) = %q, want %q", name, got, want)
		}
	}
}

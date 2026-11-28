package sidebarfiles

import "testing"

func TestFileAddressRoundTrip(t *testing.T) {
	cases := []struct {
		address string
		scope   FileScope
		session string
		path    string
	}{
		{SessionFileAddress("s1", "src/main.go"), FileScopeSession, "s1", "src/main.go"},
		{SessionFileAddress("s 1", "./src/a b.go"), FileScopeSession, "s 1", "src/a b.go"},
		{SessionFileAddress("s1", "/w/文件.go"), FileScopeSession, "s1", "/w/文件.go"},
		{AbsoluteFileAddress("/home/x/notes.txt"), FileScopeAbsolute, "", "/home/x/notes.txt"},
		{AbsoluteFileAddress("C:/x/y.txt"), FileScopeAbsolute, "", "C:/x/y.txt"},
		{AbsoluteFileAddress(`\\server\share\x.txt`), FileScopeAbsolute, "", "//server/share/x.txt"},
	}
	for _, test := range cases {
		parsed, ok := ParseFileAddress(test.address)
		if !ok {
			t.Errorf("ParseFileAddress(%q) refused the address", test.address)
			continue
		}
		if parsed.Scope != test.scope || parsed.SessionID != test.session || parsed.Path != test.path {
			t.Errorf("ParseFileAddress(%q) = %+v, want scope %v session %q path %q",
				test.address, parsed, test.scope, test.session, test.path)
		}
	}
}

func TestParseFileAddressRejects(t *testing.T) {
	for _, address := range []string{
		"",
		"https://example.com/x",
		"dsh-resource://file/",
		"dsh-resource://file/other/x",
		"dsh-resource://file/session",
		"dsh-resource://file/session/s1",
		"dsh-resource://file/session//x",
		"dsh-resource://file/absolute/",
		"dsh-resource://file/absolute/a%zzb",
		"dsh-resource://file/session/s1/a%zzb",
	} {
		if parsed, ok := ParseFileAddress(address); ok {
			t.Errorf("ParseFileAddress(%q) = %+v, want a refusal", address, parsed)
		}
	}
}

func TestParseFileAddressIgnoresQueryAndFragment(t *testing.T) {
	parsed, ok := ParseFileAddress("dsh-resource://file/absolute/a.txt?x=1#y")
	if !ok || parsed.Path != "/a.txt" {
		t.Fatalf("parsed = %+v ok=%v, want /a.txt", parsed, ok)
	}
}

func TestIsAbsoluteWorkspacePath(t *testing.T) {
	cases := map[string]bool{
		"/a/b":       true,
		"C:/a":       true,
		`C:\a`:       true,
		`\\server\a`: true,
		"src/a":      false,
		"":           false,
		"c:relative": false,
	}
	for path, want := range cases {
		if got := IsAbsoluteWorkspacePath(path); got != want {
			t.Errorf("IsAbsoluteWorkspacePath(%q) = %v, want %v", path, got, want)
		}
	}
}

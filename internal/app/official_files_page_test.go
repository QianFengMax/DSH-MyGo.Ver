package app

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"dsh-mygo/internal/features/sidebar/sidebarfiles"
)

// TestFilesSearchAppliesGitignore checks the local stand-in for the Host's
// `workspaceFiles.search` against the official ignore-file expectations
// (packages/api/workspace-files/tests/search.spec.ts:113-143): nested
// `.gitignore` files govern their own subtree, negation re-includes a name, a
// trailing `/` is a directory rule, and the root `.git/info/exclude` applies.
//
// A path the walk never enters is left out for good, so an ignored directory
// takes its subtree with it, as ripgrep's `--files` does (search.ts:77-88).
func TestFilesSearchAppliesGitignore(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".gitignore":          "*.log\n!keep.log\nbuild/\n",
		".git/info/exclude":   "excluded.txt\n",
		"sub/.gitignore":      "secret.txt\n!sub-keep.log\n",
		"debug.log":           "",
		"keep.log":            "",
		"secret.txt":          "",
		"excluded.txt":        "",
		"sub/secret.txt":      "",
		"sub/sub-keep.log":    "",
		"sub/other.log":       "",
		"other/secret.txt":    "",
		"out/build/target.go": "",
		"tools/build":         "",
	})
	search := (&desktop{}).localWorkspaceSearch(root)
	cases := []struct {
		name    string
		request sidebarfiles.WorkspaceSearchRequest
		want    []string
	}{
		{
			name: ".log files, negation and the ignored directory",
			request: sidebarfiles.WorkspaceSearchRequest{
				Query: ".log", RespectGitignore: true,
			},
			want: []string{"keep.log", "sub/sub-keep.log"},
		},
		{
			name: "the same query without ignore files lists every .log",
			request: sidebarfiles.WorkspaceSearchRequest{
				Query: ".log", RespectGitignore: false,
			},
			want: []string{"debug.log", "keep.log", "sub/other.log", "sub/sub-keep.log"},
		},
		{
			name: "an ignored directory is never entered",
			request: sidebarfiles.WorkspaceSearchRequest{
				Query: "target", RespectGitignore: true,
			},
			want: nil,
		},
		{
			name: "the root exclude file applies",
			request: sidebarfiles.WorkspaceSearchRequest{
				Query: "excluded", RespectGitignore: true,
			},
			want: nil,
		},
		{
			name: "a nested ignore file governs its own subtree",
			request: sidebarfiles.WorkspaceSearchRequest{
				Query: "secret", RespectGitignore: true,
			},
			want: []string{"secret.txt", "other/secret.txt"},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			answer, failure := search("session", test.request, nil)
			if failure != nil {
				t.Fatalf("search failed: %+v", failure)
			}
			got := make([]string, len(answer.Matches))
			for i, match := range answer.Matches {
				got[i] = match.Path
			}
			sort.Strings(got)
			want := append([]string(nil), test.want...)
			sort.Strings(want)
			if len(got) != len(want) {
				t.Fatalf("matches = %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("matches = %v, want %v", got, want)
				}
			}
		})
	}
}

// TestFilesSearchAppliesExcludedPaths covers the request's exclusion rules
// (workspace-files/src/types.ts:136-141): a name excludes that name at any
// depth, and a path excludes that exact workspace-relative path.
func TestFilesSearchAppliesExcludedPaths(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"node_modules/pkg/index.go":     "",
		"app/node_modules/dep/index.go": "",
		"app/index.go":                  "",
		"a/b/target.txt":                "",
		"c/a/b/target.txt":              "",
		"a/target.txt":                  "",
	})
	search := (&desktop{}).localWorkspaceSearch(root)
	cases := []struct {
		name     string
		query    string
		excluded []string
		want     []string
	}{
		{
			name:     "a name at any depth",
			query:    "index",
			excluded: []string{"node_modules"},
			want:     []string{"app/index.go"},
		},
		{
			name:     "one exact relative path",
			query:    "target",
			excluded: []string{"a/b"},
			want:     []string{"a/target.txt", "c/a/b/target.txt"},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			answer, failure := search("session", sidebarfiles.WorkspaceSearchRequest{
				Query:         test.query,
				ExcludedPaths: test.excluded,
			}, nil)
			if failure != nil {
				t.Fatalf("search failed: %+v", failure)
			}
			got := make([]string, len(answer.Matches))
			for i, match := range answer.Matches {
				got[i] = match.Path
			}
			sort.Strings(got)
			want := append([]string(nil), test.want...)
			sort.Strings(want)
			if len(got) != len(want) {
				t.Fatalf("matches = %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("matches = %v, want %v", got, want)
				}
			}
		})
	}
}

// writeFiles creates each workspace-relative path under root with its content.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
}

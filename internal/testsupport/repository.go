// Package testsupport contains filesystem helpers for repository integration tests.
package testsupport

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// SourceFiles lists Go files beneath each explicit source root. Empty roots fail
// so a directory move cannot silently disable a source-based regression gate.
func SourceFiles(roots ...string) ([]string, error) {
	var files []string
	for _, root := range roots {
		start := len(files)
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if len(files) == start {
			return nil, fmt.Errorf("no Go sources under %s", root)
		}
	}
	return files, nil
}

// RepositoryRoot finds this repository without depending on a test package's depth.
func RepositoryRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		data, readErr := os.ReadFile(filepath.Join(dir, "go.mod"))
		if readErr == nil && strings.HasPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "module dsh-mygo\n") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("dsh-mygo repository not found from working directory")
		}
		dir = parent
	}
}

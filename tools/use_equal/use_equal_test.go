package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/shoenig/test/must"
)

func TestShouldSkipPath(t *testing.T) {
	t.Parallel()
	tests := map[string]bool{
		".":                          false,
		"./.rumdl_cache":             true,
		"./.rumdl_cache/foo":         true,
		"./pkg/equal/equal.go":       true,
		"./vendor/a.go":              true,
		"internal":                   false,
		"internal/foo.go":            false,
		"pkg":                        false,
		"pkg/equal":                  true,
		"pkg/equal/equal.go":         true,
		"pkg/equal/sub/sub.go":       true,
		"pkg/equalish/foo.go":        false,
		"pkg/prelude/prelude.go":     false,
		"vendor":                     true,
		"vendor/":                    true,
		"vendor/github.com/foo":      true,
		"vendor/github.com/foo/a.go": true,
		"vendorfoo":                  false,
		"vendorfoo.go":               false,
	}
	for give, want := range tests {
		t.Run(give, func(t *testing.T) {
			t.Parallel()
			have := isIgnoredPath(filepath.FromSlash(give))
			must.EqOp(t, want, have)
		})
	}
}

//nolint:paralleltest // changes the current working directory
func TestWalkGoFiles(t *testing.T) {
	t.Run("does not descend into the pkg/equal folder", func(t *testing.T) {
		skipIfRoot(t)
		skipIfWindows(t)
		createFiles(t, "main.go", "pkg/equal/equal.go")
		// make the pkg/equal folder inaccessible by removing all its permissions: descending into it would cause an error
		equalDir := filepath.Join(".", "pkg", "equal")
		must.NoError(t, os.Chmod(equalDir, 0o000))
		t.Cleanup(func() {
			_ = os.Chmod(equalDir, 0o755)
		})
		have := []string{}
		err := walkGoFiles(func(path string) error {
			have = append(have, filepath.ToSlash(path))
			return nil
		})
		must.NoError(t, err)
		must.Eq(t, []string{"main.go"}, have)
	})

	t.Run("does not descend into the vendor folder", func(t *testing.T) {
		skipIfRoot(t)
		skipIfWindows(t)
		createFiles(t, "main.go", "vendor/foo/foo.go")
		// make the vendor folder inaccessible by removing all its permissions: descending into it would cause an error
		vendorDir := filepath.Join(".", "vendor")
		must.NoError(t, os.Chmod(vendorDir, 0o000))
		t.Cleanup(func() {
			_ = os.Chmod(vendorDir, 0o755)
		})
		have := []string{}
		err := walkGoFiles(func(path string) error {
			have = append(have, filepath.ToSlash(path))
			return nil
		})
		must.NoError(t, err)
		must.Eq(t, []string{"main.go"}, have)
	})

	t.Run("empty directory", func(t *testing.T) {
		createFiles(t)
		have := []string{}
		err := walkGoFiles(func(path string) error {
			have = append(have, path)
			return nil
		})
		must.NoError(t, err)
		must.SliceEmpty(t, have)
	})

	t.Run("lints Go files and skips the vendor and pkg/equal folders", func(t *testing.T) {
		createFiles(
			t,
			"main.go",
			"README.md",
			"internal/one.go",
			"internal/two.go",
			"internal/notes.txt",
			"internal/sub/three.go",
			"pkg/equal/equal.go",
			"pkg/equal/equal_test.go",
			"pkg/prelude/prelude.go",
			"vendor/github.com/foo/foo.go",
			"vendor/modules.txt",
		)
		have := []string{}
		err := walkGoFiles(func(path string) error {
			have = append(have, filepath.ToSlash(path))
			return nil
		})
		must.NoError(t, err)
		want := []string{
			"internal/one.go",
			"internal/sub/three.go",
			"internal/two.go",
			"main.go",
			"pkg/prelude/prelude.go",
		}
		must.Eq(t, want, have)
	})

	t.Run("returns errors encountered while walking", func(t *testing.T) {
		skipIfRoot(t)
		skipIfWindows(t)
		createFiles(t, "main.go", "internal/foo.go")
		internalDir := filepath.Join(".", "internal")
		must.NoError(t, os.Chmod(internalDir, 0o000))
		t.Cleanup(func() {
			_ = os.Chmod(internalDir, 0o755)
		})
		err := walkGoFiles(func(string) error { return nil })
		must.Error(t, err)
	})
}

// creates the given files in a new temporary directory and makes it the current working directory
func createFiles(t *testing.T, paths ...string) {
	t.Helper()
	rootDir := t.TempDir()
	for _, path := range paths {
		fullPath := filepath.Join(rootDir, filepath.FromSlash(path))
		must.NoError(t, os.MkdirAll(filepath.Dir(fullPath), 0o755))
		must.NoError(t, os.WriteFile(fullPath, []byte("package foo\n"), 0o600))
	}
	t.Chdir(rootDir)
}

// skips the given test if it runs as root, because root can read folders without read permissions
func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running as root ignores file permissions")
	}
}

// skips the given test if it runs on Windows, because Windows ignores file permissions
func skipIfWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("running on Windows ignores file permissions")
	}
}

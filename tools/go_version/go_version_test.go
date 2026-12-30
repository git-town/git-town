package main_test

import (
	"os"
	"path/filepath"
	"testing"

	syncGoVersion "github.com/git-town/git-town/tools/go_version"
	"github.com/shoenig/test/must"
)

func TestSyncGoVersion(t *testing.T) {
	t.Parallel()

	t.Run("FindSubmoduleGoModFiles", func(t *testing.T) {
		t.Parallel()
		rootDir := t.TempDir()
		writeFile(t, filepath.Join(rootDir, "go.mod"), "go 1.27\n")
		writeFile(t, filepath.Join(rootDir, "tools", "one", "go.mod"), "go 1.27\n")
		writeFile(t, filepath.Join(rootDir, "tools", "two", "go.mod"), "go 1.27\n")
		writeFile(t, filepath.Join(rootDir, "tools", "two", "main.go"), "package main\n")
		writeFile(t, filepath.Join(rootDir, "vendor", "example.com", "lib", "go.mod"), "go 1.20\n")
		writeFile(t, filepath.Join(rootDir, "node_modules", "lib", "go.mod"), "go 1.20\n")
		have, err := syncGoVersion.FindSubmoduleGoModFiles(rootDir)
		must.NoError(t, err)
		want := []string{
			filepath.Join(rootDir, "tools", "one", "go.mod"),
			filepath.Join(rootDir, "tools", "two", "go.mod"),
		}
		must.Eq(t, want, have)
	})

	t.Run("GoVersion.MajorMinor", func(t *testing.T) {
		t.Parallel()
		tests := map[syncGoVersion.GoVersion]string{
			"1":        "1",
			"1.27":     "1.27",
			"1.27.0.1": "1.27",
			"1.27.5":   "1.27",
			"1.28rc1":  "1.28rc1",
		}
		for give, want := range tests {
			have := give.MajorMinor()
			must.EqOp(t, want, have)
		}
	})

	t.Run("ParseGoVersion", func(t *testing.T) {
		t.Parallel()
		t.Run("go.mod with patch version", func(t *testing.T) {
			t.Parallel()
			give := "module github.com/git-town/git-town/v24\n\ngo 1.27.5\n\nrequire (\n\tcode.gitea.io/sdk/gitea v0.25.1\n)\n"
			have, err := syncGoVersion.ParseGoVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "1.27.5", have)
		})
		t.Run("go.mod with toolchain directive", func(t *testing.T) {
			t.Parallel()
			give := "module example.com/foo\n\ngo 1.27\n\ntoolchain go1.27.5\n"
			have, err := syncGoVersion.ParseGoVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "1.27", have)
		})
		t.Run("go.mod with CRLF line endings", func(t *testing.T) {
			t.Parallel()
			give := "module example.com/foo\r\n\r\ngo 1.27.5\r\n\r\ntoolchain go1.27.5\r\n"
			have, err := syncGoVersion.ParseGoVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "1.27.5", have)
		})
		t.Run("no go directive", func(t *testing.T) {
			t.Parallel()
			_, err := syncGoVersion.ParseGoVersion("module example.com/foo\n")
			must.Error(t, err)
		})
	})

	t.Run("SyncGoVersion", func(t *testing.T) {
		t.Parallel()
		rootDir := t.TempDir()
		writeFile(t, filepath.Join(rootDir, "go.mod"), "module example.com/main\n\ngo 1.27.5\n")
		writeFile(t, filepath.Join(rootDir, "go.work"), "go 1.27\n\nuse (\n\t.\n\t./tools/one\n)\n")
		writeFile(t, filepath.Join(rootDir, "mise.toml"), "[tools]\ngo = \"1.26\"\n")
		writeFile(t, filepath.Join(rootDir, "run-that-app"), "ghokin 3.10.0\ngo 1.26.1\ngofumpt 0.12.0\ngoreleaser 1.26.2\n")
		writeFile(t, filepath.Join(rootDir, ".devcontainer", "Dockerfile"), "FROM mcr.microsoft.com/devcontainers/go:1.23\n\nRUN echo hello\n")
		writeFile(t, filepath.Join(rootDir, "docs", "DEVELOPMENT.md"), "## Setup\n\n1. install [Go](https://golang.org) version 1.26\n2. install Make\n")
		writeFile(t, filepath.Join(rootDir, "tools", "one", "go.mod"), "module example.com/one\n\ngo 1.23\n")
		writeFile(t, filepath.Join(rootDir, "tools", "two", "go.mod"), "module example.com/two\n\ngo 1.27\n\nrequire example.com/lib v1.0.0\n")
		err := syncGoVersion.SyncGoVersion(rootDir)
		must.NoError(t, err)
		must.EqOp(t, "module example.com/main\n\ngo 1.27.5\n", readFile(t, filepath.Join(rootDir, "go.mod")))
		must.EqOp(t, "go 1.27.5\n\nuse (\n\t.\n\t./tools/one\n)\n", readFile(t, filepath.Join(rootDir, "go.work")))
		must.EqOp(t, "[tools]\ngo = \"1.27.5\"\n", readFile(t, filepath.Join(rootDir, "mise.toml")))
		must.EqOp(t, "ghokin 3.10.0\ngo 1.27.5\ngofumpt 0.12.0\ngoreleaser 1.26.2\n", readFile(t, filepath.Join(rootDir, "run-that-app")))
		must.EqOp(t, "FROM mcr.microsoft.com/devcontainers/go:1.27\n\nRUN echo hello\n", readFile(t, filepath.Join(rootDir, ".devcontainer", "Dockerfile")))
		must.EqOp(t, "## Setup\n\n1. install [Go](https://golang.org) version 1.27\n2. install Make\n", readFile(t, filepath.Join(rootDir, "docs", "DEVELOPMENT.md")))
		must.EqOp(t, "module example.com/one\n\ngo 1.27.5\n", readFile(t, filepath.Join(rootDir, "tools", "one", "go.mod")))
		must.EqOp(t, "module example.com/two\n\ngo 1.27.5\n\nrequire example.com/lib v1.0.0\n", readFile(t, filepath.Join(rootDir, "tools", "two", "go.mod")))
	})

	t.Run("UpdateDevelopmentDoc", func(t *testing.T) {
		t.Parallel()
		t.Run("older minor version", func(t *testing.T) {
			t.Parallel()
			give := "## Setup\n\n1. install [Go](https://golang.org) version 1.27\n2. install [Make](https://www.gnu.org/software/make)\n"
			have, err := syncGoVersion.UpdateDevelopmentDoc(give, "1.28.1")
			must.NoError(t, err)
			must.EqOp(t, "## Setup\n\n1. install [Go](https://golang.org) version 1.28\n2. install [Make](https://www.gnu.org/software/make)\n", have)
		})
		t.Run("patch version in the docs", func(t *testing.T) {
			t.Parallel()
			give := "1. install [Go](https://go.dev) version 1.27.2\n"
			have, err := syncGoVersion.UpdateDevelopmentDoc(give, "1.27.5")
			must.NoError(t, err)
			must.EqOp(t, "1. install [Go](https://go.dev) version 1.27\n", have)
		})
		t.Run("no Go installation instructions", func(t *testing.T) {
			t.Parallel()
			_, err := syncGoVersion.UpdateDevelopmentDoc("## Setup\n\n1. install Make\n", "1.27.5")
			must.Error(t, err)
		})
	})

	t.Run("UpdateDockerfile", func(t *testing.T) {
		t.Parallel()
		t.Run("plain tag", func(t *testing.T) {
			t.Parallel()
			give := "FROM mcr.microsoft.com/devcontainers/go:1.23\n\nRUN locale-gen\n"
			have, err := syncGoVersion.UpdateDockerfile(give, "1.27.5")
			must.NoError(t, err)
			must.EqOp(t, "FROM mcr.microsoft.com/devcontainers/go:1.27\n\nRUN locale-gen\n", have)
		})
		t.Run("tag with variant suffix", func(t *testing.T) {
			t.Parallel()
			give := "FROM mcr.microsoft.com/devcontainers/go:1.23-bookworm\n"
			have, err := syncGoVersion.UpdateDockerfile(give, "1.27.5")
			must.NoError(t, err)
			must.EqOp(t, "FROM mcr.microsoft.com/devcontainers/go:1.27-bookworm\n", have)
		})
		t.Run("no Go base image", func(t *testing.T) {
			t.Parallel()
			_, err := syncGoVersion.UpdateDockerfile("FROM ubuntu:24.04\n", "1.27.5")
			must.Error(t, err)
		})
	})

	t.Run("UpdateGoDirective", func(t *testing.T) {
		t.Parallel()
		t.Run("go.mod", func(t *testing.T) {
			t.Parallel()
			give := "module example.com/foo\n\ngo 1.27\n\nrequire (\n\tgolang.org/x/tools v0.30.0\n)\n"
			have, err := syncGoVersion.UpdateGoDirective(give, "1.27.5")
			must.NoError(t, err)
			want := "module example.com/foo\n\ngo 1.27.5\n\nrequire (\n\tgolang.org/x/tools v0.30.0\n)\n"
			must.EqOp(t, want, have)
		})
		t.Run("go.work", func(t *testing.T) {
			t.Parallel()
			give := "go 1.27\n\nuse (\n\t.\n\t./tools/format_self\n)\n"
			have, err := syncGoVersion.UpdateGoDirective(give, "1.27.5")
			must.NoError(t, err)
			want := "go 1.27.5\n\nuse (\n\t.\n\t./tools/format_self\n)\n"
			must.EqOp(t, want, have)
		})
		t.Run("go.mod with CRLF line endings", func(t *testing.T) {
			t.Parallel()
			give := "module example.com/foo\r\n\r\ngo 1.27\r\n\r\nrequire golang.org/x/tools v0.30.0\r\n"
			have, err := syncGoVersion.UpdateGoDirective(give, "1.27.5")
			must.NoError(t, err)
			want := "module example.com/foo\r\n\r\ngo 1.27.5\r\n\r\nrequire golang.org/x/tools v0.30.0\r\n"
			must.EqOp(t, want, have)
		})
		t.Run("leaves the toolchain directive alone", func(t *testing.T) {
			t.Parallel()
			give := "go 1.27\n\ntoolchain go1.27.1\n"
			have, err := syncGoVersion.UpdateGoDirective(give, "1.27.5")
			must.NoError(t, err)
			must.EqOp(t, "go 1.27.5\n\ntoolchain go1.27.1\n", have)
		})
		t.Run("no go directive", func(t *testing.T) {
			t.Parallel()
			_, err := syncGoVersion.UpdateGoDirective("module example.com/foo\n", "1.27.5")
			must.Error(t, err)
		})
	})

	t.Run("UpdateMiseToml", func(t *testing.T) {
		t.Parallel()
		t.Run("go entry", func(t *testing.T) {
			t.Parallel()
			give := "[tools]\ngo = \"1.26\"\nnode = \"22\"\n"
			have, err := syncGoVersion.UpdateMiseToml(give, "1.27.5")
			must.NoError(t, err)
			must.EqOp(t, "[tools]\ngo = \"1.27.5\"\nnode = \"22\"\n", have)
		})
		t.Run("no go entry", func(t *testing.T) {
			t.Parallel()
			_, err := syncGoVersion.UpdateMiseToml("[tools]\nnode = \"22\"\n", "1.27.5")
			must.Error(t, err)
		})
	})
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	must.NoError(t, err)
	return string(content)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	must.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

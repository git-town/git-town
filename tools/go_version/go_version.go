// Synchronizes the Go version from go.mod to all other files that contain the Go version.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// GoVersion is a Go version, for example "1.27" or "1.27.5".
type GoVersion string

// MajorMinor provides the major and minor part of this Go version, for example "1.27" for "1.27.5".
func (self GoVersion) MajorMinor() string {
	parts := strings.Split(string(self), ".")
	if len(parts) <= 2 {
		return string(self)
	}
	return strings.Join(parts[:2], ".")
}

func (self GoVersion) String() string {
	return string(self)
}

const (
	developmentDocPath         = "docs/DEVELOPMENT.md"
	devcontainerDockerfilePath = ".devcontainer/Dockerfile"
	goModFileName              = "go.mod"
	goWorkPath                 = "go.work"
	miseTomlPath               = "mise.toml"
	runThatAppPath             = "run-that-app"
)

var (
	// matches the Go version in the setup instructions of the development documentation, for example "install [Go](https://golang.org) version 1.27"
	developmentDocGoRE = regexp.MustCompile(`(install \[Go\]\([^)]*\) version )(\d+(?:\.\d+)*)`)
	// matches the "go" directive in go.mod and go.work files, and the "go" entry in the run-that-app file.
	// Captures an optional trailing carriage return so that files with CRLF line endings (Windows) match and keep their line endings.
	goDirectiveRE = regexp.MustCompile(`(?m)^go[ \t]+(\S+)[ \t]*(\r?)$`)
	// matches the Go version in the base image of a Dockerfile, for example "FROM mcr.microsoft.com/devcontainers/go:1.27"
	dockerfileGoImageRE = regexp.MustCompile(`(?m)^(FROM[ \t]+\S*/go:)(\d+(?:\.\d+)*)`)
	// matches the Go tool entry in mise.toml
	miseGoRE = regexp.MustCompile(`(?m)^(go[ \t]*=[ \t]*")[^"]*(")`)
	// folders that don't contain go.mod files that need to be updated
	ignoredFolders = []string{".git", "node_modules", "vendor"}
)

// FindSubmoduleGoModFiles provides the paths of all go.mod files in subfolders of the given root folder.
func FindSubmoduleGoModFiles(rootDir string) ([]string, error) {
	result := []string{}
	err := filepath.WalkDir(rootDir, func(path string, dirEntry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if dirEntry.IsDir() {
			if path != rootDir && slices.Contains(ignoredFolders, dirEntry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if dirEntry.Name() != goModFileName || filepath.Dir(path) == filepath.Clean(rootDir) {
			return nil
		}
		result = append(result, path)
		return nil
	})
	return result, err
}

// ParseGoVersion provides the Go version defined in the given go.mod content.
func ParseGoVersion(goModContent string) (GoVersion, error) {
	matches := goDirectiveRE.FindStringSubmatch(goModContent)
	if len(matches) < 2 {
		return "", errors.New("no go directive found")
	}
	return GoVersion(matches[1]), nil
}

// SyncGoVersion updates all files in the given root folder to the Go version defined in its go.mod file.
func SyncGoVersion(rootDir string) error {
	rootGoModPath := filepath.Join(rootDir, goModFileName)
	rootGoModContent, err := os.ReadFile(rootGoModPath)
	if err != nil {
		return err
	}
	goVersion, err := ParseGoVersion(string(rootGoModContent))
	if err != nil {
		return fmt.Errorf("%s: %w", rootGoModPath, err)
	}
	fmt.Printf("Go version in %s: %s\n", rootGoModPath, goVersion)
	goModPaths, err := FindSubmoduleGoModFiles(rootDir)
	if err != nil {
		return err
	}
	for _, goModPath := range goModPaths {
		if err := updateFile(goModPath, goVersion, UpdateGoDirective); err != nil {
			return err
		}
	}
	if err := updateFile(filepath.Join(rootDir, goWorkPath), goVersion, UpdateGoDirective); err != nil {
		return err
	}
	if err := updateFile(filepath.Join(rootDir, miseTomlPath), goVersion, UpdateMiseToml); err != nil {
		return err
	}
	if err := updateFile(filepath.Join(rootDir, runThatAppPath), goVersion, UpdateGoDirective); err != nil {
		return err
	}
	if err := updateFile(filepath.Join(rootDir, filepath.FromSlash(devcontainerDockerfilePath)), goVersion, UpdateDockerfile); err != nil {
		return err
	}
	return updateFile(filepath.Join(rootDir, filepath.FromSlash(developmentDocPath)), goVersion, UpdateDevelopmentDoc)
}

// UpdateDevelopmentDoc updates the Go version in the setup instructions of the given DEVELOPMENT.md content to the given Go version.
// The setup instructions mention only the major and minor Go version.
func UpdateDevelopmentDoc(content string, goVersion GoVersion) (string, error) {
	if !developmentDocGoRE.MatchString(content) {
		return content, errors.New("no Go installation instructions found")
	}
	return developmentDocGoRE.ReplaceAllString(content, "${1}"+goVersion.MajorMinor()), nil
}

// UpdateDockerfile updates the Go base image in the given Dockerfile content to the given Go version.
// The devcontainer images are tagged with the major and minor Go version only.
func UpdateDockerfile(content string, goVersion GoVersion) (string, error) {
	if !dockerfileGoImageRE.MatchString(content) {
		return content, errors.New("no Go base image found")
	}
	return dockerfileGoImageRE.ReplaceAllString(content, "${1}"+goVersion.MajorMinor()), nil
}

// UpdateGoDirective updates the "go" directive in the given go.mod, go.work, or run-that-app content to the given Go version.
func UpdateGoDirective(content string, goVersion GoVersion) (string, error) {
	if !goDirectiveRE.MatchString(content) {
		return content, errors.New("no go directive found")
	}
	return goDirectiveRE.ReplaceAllString(content, "go "+goVersion.String()+"${2}"), nil
}

// UpdateMiseToml updates the Go version in the given mise.toml content to the given Go version.
func UpdateMiseToml(content string, goVersion GoVersion) (string, error) {
	if !miseGoRE.MatchString(content) {
		return content, errors.New("no go entry found")
	}
	return miseGoRE.ReplaceAllString(content, "${1}"+goVersion.String()+"${2}"), nil
}

func main() {
	err := SyncGoVersion(".")
	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
		os.Exit(1)
	}
}

// updateFile applies the given updater to the file at the given path and writes the file if its content changed.
func updateFile(path string, goVersion GoVersion, updater func(string, GoVersion) (string, error)) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}
	oldContent, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	newContent, err := updater(string(oldContent), goVersion)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if newContent == string(oldContent) {
		return nil
	}
	fmt.Printf("updated %s\n", path)
	return os.WriteFile(path, []byte(newContent), fileInfo.Mode().Perm())
}

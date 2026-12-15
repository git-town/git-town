package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// file paths to ignore
var ignorePaths = []string{
	"vendor/",
}

// IsIgnoredPath indicates whether the file with the given path, relative to the current working directory, should be ignored (not linted).
// The path can use the native path separator of the current OS.
func IsIgnoredPath(path string) bool {
	path = filepath.ToSlash(path)
	for _, ignore := range ignorePaths {
		if strings.HasPrefix(path, ignore) {
			return true
		}
	}
	return false
}

// LintFile lints file specified by a path.
// If contents is not nil the path is only used for positional information.
// If contents is nil the file is loaded from path.
func LintFile(path string, contents any) (Issues, error) {
	result := Issues{}
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, path, contents, 0)
	if err != nil {
		return result, err
	}
	ast.Inspect(file, func(node ast.Node) bool {
		var nodeIssues Issues
		var nodeErr error
		// To lint anonymous functions add `case *ast.FuncLit`.
		// This would enforce subtest sorting recursively.
		switch typedNode := node.(type) { //nolint:gocritic
		// Selects top-level function declarations.
		case *ast.FuncDecl:
			nodeIssues, nodeErr = lintFuncDecl(typedNode, fileSet)
		}
		if nodeErr != nil {
			// Propagate nodeErr to the parent scope.
			err = nodeErr
			return false
		}
		result = append(result, nodeIssues...)
		return true
	})
	return result, err
}

func main() {
	issues := Issues{}
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(info.Name(), ".go") || IsIgnoredPath(path) {
			return err
		}
		fileIssues, err := LintFile(path, nil)
		if err != nil {
			return err
		}
		issues = append(issues, fileIssues...)
		return nil
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if len(issues) > 0 {
		fmt.Println(issues)
	}
	os.Exit(len(issues))
}

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"github.com/git-town/git-town/v24/pkg/asserts"
	"golang.org/x/tools/go/packages"
)

func main() {
	cfg := &packages.Config{
		Mode: packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
	}
	pkgs := asserts.NoError1(packages.Load(cfg, "./..."))
	workDir := asserts.NoError1(os.Getwd())
	foundError := false
	for _, pkg := range pkgs {
		for i, file := range pkg.Syntax {
			// pkg.GoFiles contains absolute paths
			relPath := asserts.NoError1(filepath.Rel(workDir, pkg.GoFiles[i]))
			if ShouldIgnorePath(relPath) {
				continue
			}
			visitor := &addfVisitor{
				fileSet:    pkg.Fset,
				foundError: &foundError,
				relPath:    relPath,
				typeInfo:   pkg.TypesInfo,
			}
			ast.Walk(visitor, file)
		}
	}
	if foundError {
		os.Exit(1)
	}
}

type addfVisitor struct {
	fileSet    *token.FileSet
	foundError *bool
	relPath    string // path of the visited file, relative to the current working directory
	typeInfo   *types.Info
}

func (self *addfVisitor) Visit(node ast.Node) ast.Visitor {
	callExpr, isCallExpr := node.(*ast.CallExpr)
	if !isCallExpr {
		return self
	}

	// ensure this is a method call
	selectorExpr, isSelectorExpr := callExpr.Fun.(*ast.SelectorExpr)
	if !isSelectorExpr {
		return self
	}

	// ensure the receiver is of type stringslice.Collector
	if !self.isCollectorType(selectorExpr.X) {
		return self
	}

	switch selectorExpr.Sel.Name {
	case "Add":
		self.verifyAddCall(callExpr)
	case "Addf":
		self.verifyAddfCall(callExpr)
	}

	return self
}

func (self *addfVisitor) isCollectorType(expr ast.Expr) bool {
	if self.typeInfo == nil {
		return false
	}
	typ := self.typeInfo.TypeOf(expr)
	if typ == nil {
		return false
	}

	// Get the underlying type name
	typeName := typ.String()

	// Check for both value and pointer receivers
	return strings.Contains(typeName, "stringslice.Collector")
}

func (self *addfVisitor) verifyAddCall(callExpr *ast.CallExpr) {
	// if .Add is called with more than one argument, this isn't the call site we are looking for
	if len(callExpr.Args) != 1 {
		fmt.Println(`please update the "collector_addf" linter, I found a call to collector.Add with more than one argument`)
		return
	}

	// ensure the argument is a call to fmt.Sprintf
	if !isFmtSprintf(callExpr.Args[0]) {
		return
	}

	// Found a match - report the error
	*self.foundError = true
	position := self.fileSet.Position(callExpr.Pos())
	fmt.Printf("%s:%d  Please use the .Addf method to add formatted strings.\n", self.relPath, position.Line)
}

func (self *addfVisitor) verifyAddfCall(callExpr *ast.CallExpr) {
	// Check if there's at least one argument
	if len(callExpr.Args) > 1 {
		return
	}

	// Found a match - report the error
	*self.foundError = true
	position := self.fileSet.Position(callExpr.Pos())
	fmt.Printf("%s:%d: Please use the .Add method since no formatting is happening.\n", self.relPath, position.Line)
}

func isFmtSprintf(expr ast.Expr) bool {
	callExpr, isCallExpr := expr.(*ast.CallExpr)
	if !isCallExpr {
		return false
	}

	// Check if this is a selector expression (package.Function)
	selectorExpr, isSelectorExpr := callExpr.Fun.(*ast.SelectorExpr)
	if !isSelectorExpr {
		return false
	}

	// Check if the selector is "Sprintf"
	if selectorExpr.Sel.Name != "Sprintf" {
		return false
	}

	// Check if the package identifier is "fmt"
	pkgIdent, isPkgIdent := selectorExpr.X.(*ast.Ident)
	if !isPkgIdent {
		return false
	}

	return pkgIdent.Name == "fmt"
}

// ShouldIgnorePath indicates whether the file with the given path, relative to the current working directory, should be ignored (not checked).
// The path can use the native path separator of the current OS.
func ShouldIgnorePath(relPath string) bool {
	relPath = filepath.ToSlash(relPath)
	return strings.HasPrefix(relPath, "vendor/") ||
		strings.HasPrefix(relPath, ".git/") ||
		relPath == "internal/gohacks/stringslice/collector.go"
}

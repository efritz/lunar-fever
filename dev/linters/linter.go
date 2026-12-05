// Package linters holds the analyzers that enforce conventions specific to Lunar Fever. They
// are built into golangci-lint as a module plugin (see .custom-gcl.yml and scripts/lint.sh),
// so each one is enabled, scoped, and suppressed like any built-in linter.
//
// Every analyzer lives in its own file and registers itself in an init function. README.md
// lists them and explains how to add one.
package linters

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// module prefixes every package path of the game.
const module = "github.com/efritz/lunar-fever/"

const (
	telemetryPkg = module + "internal/engine/core/telemetry"
	componentPkg = module + "internal/engine/core/ecs/component"
)

type passLinter struct {
	name        string
	description string
	visit       func(pass *analysis.Pass) error
}

// newPassLinter makes a linter that is handed each package once.
func newPassLinter(name, description string, visit func(pass *analysis.Pass)) register.LinterPlugin {
	return &passLinter{name: name, description: description, visit: func(pass *analysis.Pass) error {
		visit(pass)
		return nil
	}}
}

// newGatedFileLinter makes a linter that is handed each file that is not a test, in the
// packages for which gate returns true. An error from gate is reported as a finding in the
// package: use it when the linter cannot tell whether it applies, so that it cannot be
// mistaken for one that found nothing.
func newGatedFileLinter(name, description string, gate func(pass *analysis.Pass) (bool, error), visit func(pass *analysis.Pass, file *ast.File)) register.LinterPlugin {
	return &passLinter{name: name, description: description, visit: func(pass *analysis.Pass) error {
		ok, err := gate(pass)
		if err != nil {
			// golangci-lint drops an error returned by an analyzer and reports a clean run, so
			// it is a finding, on the package clause of every package it affects.
			pass.Reportf(pass.Files[0].Package, "%v", err)
			return nil
		}
		if !ok {
			return nil
		}

		for _, file := range pass.Files {
			if !isTestFile(pass, file) {
				visit(pass, file)
			}
		}

		return nil
	}}
}

// newFileLinter makes a linter that is handed each file that is not a test.
func newFileLinter(name, description string, visit func(pass *analysis.Pass, file *ast.File)) register.LinterPlugin {
	return newPassLinter(name, description, func(pass *analysis.Pass) {
		for _, file := range pass.Files {
			if !isTestFile(pass, file) {
				visit(pass, file)
			}
		}
	})
}

func newFactory(linter register.LinterPlugin) register.NewPlugin {
	return func(any) (register.LinterPlugin, error) {
		return linter, nil
	}
}

func (l *passLinter) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func (l *passLinter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{{
		Name: l.name,
		Doc:  l.description,
		Run: func(pass *analysis.Pass) (any, error) {
			return nil, l.visit(pass)
		},
	}}, nil
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go")
}

// inPackages reports whether the package being analyzed is one of the given packages or lies
// beneath one of them. A test variant of a package has the path of the package it tests.
func inPackages(pass *analysis.Pass, roots ...string) bool {
	path := strings.TrimSuffix(pass.Pkg.Path(), "_test")
	for _, root := range roots {
		if path == root || strings.HasPrefix(path, root+"/") {
			return true
		}
	}

	return false
}

// calleeIn returns the name of the function or method a call resolves to when it is declared
// in the given package.
func calleeIn(pass *analysis.Pass, call *ast.CallExpr, pkgPath string) (string, bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != pkgPath {
		return "", false
	}

	return fn.Name(), true
}

// functionBodies calls visit with the body of every function declaration and function
// literal in the file.
func functionBodies(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				visit(fn.Body)
			}
		case *ast.FuncLit:
			visit(fn.Body)
		}

		return true
	})
}

// inspectShallow walks a function body without entering the function literals inside it,
// which are bodies of their own.
func inspectShallow(body *ast.BlockStmt, visit func(n ast.Node, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}

		visit(n, stack)
		stack = append(stack, n)
		return true
	})
}

// isBlank reports whether an expression is absent or the blank identifier.
func isBlank(expr ast.Expr) bool {
	if expr == nil {
		return true
	}

	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "_"
}

// isBuiltin reports whether a call with at least one argument is to one of the named
// builtin functions, and not to something that shadows it.
func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, names ...string) bool {
	ident, ok := call.Fun.(*ast.Ident)
	if !ok || len(call.Args) == 0 || !slices.Contains(names, ident.Name) {
		return false
	}

	_, ok = pass.TypesInfo.Uses[ident].(*types.Builtin)
	return ok
}

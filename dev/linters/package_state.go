package linters

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("package_state", newFactory(packageStateLinter))
}

const packageStateHelp = `
  State that belongs to one game lives on the World or the GameContext, and state that
  belongs to one system lives on that system. A package variable is shared by every world in
  the process: the tests and the simulator build many, so one run changes what the next one
  does, and nothing resets it when a game ends.
  Move the variable to the struct that owns it. A table that is filled in once and only read
  afterward is fine; build it in its declaration so that nothing assigns to it.
  See dev/linters/package_state.go.`

var gameplayPackages = []string{module + "internal/gameplay"}

// packageStateLinter reports package-level variables in the gameplay packages that code in
// the package writes to: by assigning to them or to one of their elements or fields, by
// incrementing them, by deleting from them, or by taking their address.
var packageStateLinter = newPassLinter(
	"package_state",
	"Reports package-level variables in the gameplay packages that are written to after they are declared.",
	func(pass *analysis.Pass) {
		if !inPackages(pass, gameplayPackages...) {
			return
		}

		reported := map[types.Object]bool{}
		report := func(expr ast.Expr, pos token.Pos) {
			obj := packageVariable(pass, expr)
			if obj == nil || reported[obj] {
				return
			}

			reported[obj] = true
			pass.Reportf(pos, "package-level variable %s is written to here, which makes it state shared by every game."+packageStateHelp, obj.Name())
		}

		for _, file := range pass.Files {
			if isTestFile(pass, file) {
				continue
			}

			functionBodies(file, func(body *ast.BlockStmt) {
				inspectShallow(body, func(n ast.Node, _ []ast.Node) {
					switch n := n.(type) {
					case *ast.AssignStmt:
						if n.Tok == token.DEFINE {
							return
						}
						for _, lhs := range n.Lhs {
							report(lhs, n.Pos())
						}

					case *ast.IncDecStmt:
						report(n.X, n.Pos())

					case *ast.UnaryExpr:
						if n.Op == token.AND {
							report(n.X, n.Pos())
						}

					case *ast.CallExpr:
						if ident, ok := n.Fun.(*ast.Ident); ok && len(n.Args) > 0 {
							if _, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin); builtin && (ident.Name == "delete" || ident.Name == "clear") {
								report(n.Args[0], n.Pos())
							}
						}
					}
				})
			})
		}
	},
)

// packageVariable returns the package-level variable of the package being analyzed that an
// expression writes to when it is the target of an assignment: the variable itself, or the
// variable an element, field, or dereference chain starts from.
func packageVariable(pass *analysis.Pass, expr ast.Expr) types.Object {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.StarExpr:
			expr = e.X
		case *ast.SelectorExpr:
			if _, isField := pass.TypesInfo.Selections[e]; !isField {
				return nil
			}
			expr = e.X
		case *ast.Ident:
			obj, ok := pass.TypesInfo.ObjectOf(e).(*types.Var)
			if !ok || obj.Pkg() != pass.Pkg || obj.Parent() != pass.Pkg.Scope() {
				return nil
			}

			return obj
		default:
			return nil
		}
	}
}

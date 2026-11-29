package linters

import (
	"go/ast"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("component_lookup", newFactory(componentLookupLinter))
}

const componentLookupHelp = `
  GetComponent returns a nil component when the entity does not have one, and entities lose
  components and are removed while systems hold on to them. Using the result without looking
  at the second value turns that into a nil dereference in the middle of a frame.
  Check it: 'component, ok := manager.GetComponent(e); if !ok { continue }'. Use HasComponent
  when only the answer is needed. See dev/linters/component_lookup.go.`

// componentLookupLinter reports a GetComponent call on a component manager whose second
// result, whether the entity has the component, is assigned to the blank identifier.
var componentLookupLinter = newFileLinter(
	"component_lookup",
	"Reports component lookups that discard whether the entity has the component.",
	func(pass *analysis.Pass, file *ast.File) {
		ast.Inspect(file, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
				return true
			}
			call, ok := assign.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			if name, ok := calleeIn(pass, call, componentPkg); !ok || name != "GetComponent" {
				return true
			}

			if isBlank(assign.Lhs[1]) && !isBlank(assign.Lhs[0]) {
				pass.Reportf(assign.Pos(), "component lookup discards whether the entity has the component."+componentLookupHelp)
			}

			return true
		})
	},
)

package linters

import (
	"go/ast"
	"go/constant"
	"regexp"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("telemetry_span_name", newFactory(telemetrySpanNameLinter))
}

const telemetrySpanNameHelp = `
  Telemetry keeps one node per span name for the life of the process and allocates the first
  time it sees a name, so a name built at run time grows the tree without bound and allocates
  in the frame. Reports join names with '/' and name systems and views by type with '.', so
  a name holding either reads as a path that does not exist.
  Use a lower_snake_case string constant. To label work by the type doing it, use
  telemetry.StartFor. See dev/linters/telemetry_span_name.go.`

var spanNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// telemetrySpanNameLinter checks that the name given to telemetry.Start is a constant in
// lower_snake_case.
var telemetrySpanNameLinter = newFileLinter(
	"telemetry_span_name",
	"Checks that telemetry span names are lower_snake_case string constants.",
	func(pass *analysis.Pass, file *ast.File) {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			if name, ok := calleeIn(pass, call, telemetryPkg); !ok || name != "Start" {
				return true
			}

			value := pass.TypesInfo.Types[call.Args[0]].Value
			if value == nil || value.Kind() != constant.String {
				pass.Reportf(call.Args[0].Pos(), "telemetry span name is not a constant."+telemetrySpanNameHelp)
				return true
			}

			if name := constant.StringVal(value); !spanNamePattern.MatchString(name) {
				pass.Reportf(call.Args[0].Pos(), "telemetry span name %q is not lower_snake_case."+telemetrySpanNameHelp, name)
			}

			return true
		})
	},
)

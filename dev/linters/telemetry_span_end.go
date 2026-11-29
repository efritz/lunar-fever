package linters

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("telemetry_span_end", newFactory(telemetrySpanEndLinter))
}

const telemetrySpanEndHelp = `
  Spans form a stack: End makes the parent of its span the innermost one again. A span that
  is never ended leaves every later span of the frame nested beneath it, so the report shows
  a tree that keeps getting deeper and timings that mean nothing.
  Keep the span in a variable and call End on it on every path out of the function, or write
  'defer telemetry.Start("name").End()' when the span covers the rest of the function.
  See dev/linters/telemetry_span_end.go.`

// telemetrySpanEndLinter checks that a span started in a function is ended in it.
//
// Three shapes are reported: a span whose value is dropped, a span held in a variable that
// End is never called on, and a return statement that sits between the start of a span and
// the first End on it. The last is judged by position in the source and not by control flow,
// which is right for the straight-line code spans are used in. A span that leaves the
// function (returned, stored in a field, passed to a call) is not followed.
var telemetrySpanEndLinter = newFileLinter(
	"telemetry_span_end",
	"Checks that every telemetry span started in a function is ended on every path out of it.",
	func(pass *analysis.Pass, file *ast.File) {
		functionBodies(file, func(body *ast.BlockStmt) {
			checkSpansEnd(pass, body)
		})
	},
)

type openSpan struct {
	start    *ast.CallExpr
	ends     []token.Pos
	deferred bool
}

func checkSpansEnd(pass *analysis.Pass, body *ast.BlockStmt) {
	spans := map[types.Object]*openSpan{}
	var order []types.Object

	inspectShallow(body, func(n ast.Node, stack []ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isSpanStart(pass, call) {
			return
		}

		parent := stack[len(stack)-1]
		switch parent := parent.(type) {
		case *ast.ExprStmt:
			pass.Reportf(call.Pos(), "telemetry span is started and dropped, so it is never ended."+telemetrySpanEndHelp)

		case *ast.SelectorExpr:
			// telemetry.Start("name").End() only measures something when it is deferred.
			if parent.Sel.Name == "End" && !isDeferredCall(stack) {
				pass.Reportf(call.Pos(), "telemetry span is ended as soon as it is started, so it measures nothing."+telemetrySpanEndHelp)
			}

		case *ast.AssignStmt:
			if len(parent.Lhs) != 1 || len(parent.Rhs) != 1 {
				return
			}
			ident, ok := parent.Lhs[0].(*ast.Ident)
			if !ok {
				return
			}
			if ident.Name == "_" {
				pass.Reportf(call.Pos(), "telemetry span is started and dropped, so it is never ended."+telemetrySpanEndHelp)
				return
			}
			if obj := pass.TypesInfo.ObjectOf(ident); obj != nil {
				spans[obj] = &openSpan{start: call}
				order = append(order, obj)
			}
		}
	})

	if len(spans) == 0 {
		return
	}

	// Find the End calls on the variables that hold spans, here and in nested literals: a
	// deferred closure that ends the span covers every path.
	ast.Inspect(body, func(n ast.Node) bool {
		if deferStmt, ok := n.(*ast.DeferStmt); ok {
			if lit, ok := deferStmt.Call.Fun.(*ast.FuncLit); ok {
				for _, obj := range endedSpans(pass, lit) {
					if span, ok := spans[obj]; ok {
						span.deferred = true
					}
				}
			} else if obj := endedSpan(pass, deferStmt.Call); obj != nil {
				if span, ok := spans[obj]; ok {
					span.deferred = true
				}
			}
		}

		if call, ok := n.(*ast.CallExpr); ok {
			if obj := endedSpan(pass, call); obj != nil {
				if span, ok := spans[obj]; ok {
					span.ends = append(span.ends, call.Pos())
				}
			}
		}

		return true
	})

	for _, obj := range order {
		span := spans[obj]
		if span.deferred {
			continue
		}
		if len(span.ends) == 0 {
			pass.Reportf(span.start.Pos(), "telemetry span %s is never ended."+telemetrySpanEndHelp, obj.Name())
			continue
		}

		firstEnd := span.ends[0]
		inspectShallow(body, func(n ast.Node, _ []ast.Node) {
			if ret, ok := n.(*ast.ReturnStmt); ok && ret.Pos() > span.start.End() && ret.Pos() < firstEnd {
				pass.Reportf(ret.Pos(), "return leaves telemetry span %s open."+telemetrySpanEndHelp, obj.Name())
			}
		})
	}
}

func isSpanStart(pass *analysis.Pass, call *ast.CallExpr) bool {
	name, ok := calleeIn(pass, call, telemetryPkg)
	return ok && (name == "Start" || name == "StartFor")
}

func isDeferredCall(stack []ast.Node) bool {
	// The stack ends with the selector, its call, and the statement holding that call.
	if len(stack) < 3 {
		return false
	}

	_, ok := stack[len(stack)-3].(*ast.DeferStmt)
	return ok
}

// endedSpan returns the variable a call of the form span.End() ends.
func endedSpan(pass *analysis.Pass, call *ast.CallExpr) types.Object {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "End" {
		return nil
	}
	if name, ok := calleeIn(pass, call, telemetryPkg); !ok || name != "End" {
		return nil
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}

	return pass.TypesInfo.ObjectOf(ident)
}

func endedSpans(pass *analysis.Pass, lit *ast.FuncLit) []types.Object {
	var objs []types.Object
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if obj := endedSpan(pass, call); obj != nil {
				objs = append(objs, obj)
			}
		}

		return true
	})

	return objs
}

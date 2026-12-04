package linters

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("simulation_determinism", newFactory(simulationDeterminismLinter))
}

const simulationDeterminismHelp = `
  The world must do the same thing on every run with the same seed: the fixed scenarios, the
  before-and-after comparison of cmd/simulate output, and profiles that can be compared all
  depend on it (docs/layering.md, "Determinism").`

// deterministicPackages are the packages the headless simulation is built from, and the
// helpers they may import. Each is named exactly: a package beneath one of these is not
// covered until it is listed. docs/layering.md marks the same packages on its
// **Deterministic:** lines, and the harness-lint `determinism` check fails when the two
// disagree.
var deterministicPackages = []string{
	module + "internal/common/datastructures",
	module + "internal/common/math",
	module + "internal/common/math/mathtest",
	module + "internal/constants",
	module + "internal/engine/core/ecs/component",
	module + "internal/engine/core/ecs/entity",
	module + "internal/engine/core/ecs/entity/group",
	module + "internal/engine/core/ecs/entity/tag",
	module + "internal/engine/core/ecs/system",
	module + "internal/engine/core/event",
	module + "internal/engine/core/physics",
	module + "internal/game/maps",
	module + "internal/game/maps/edits",
	module + "internal/game/maps/navmesh",
	module + "internal/game/maps/navmesh/navmeshtest",
	module + "internal/game/maps/rooms",
	module + "internal/game/world",
	module + "internal/game/world/air",
	module + "internal/game/world/level",
	module + "internal/game/world/npc",
	module + "internal/game/world/simulation",
	module + "internal/game/world/simulation/report",
	module + "internal/game/world/simulation/scale",
	module + "internal/game/world/systems",
	module + "internal/game/world/walking",
	module + "internal/game/world/worldtest",
}

var randomConstructors = map[string]bool{
	"New":        true,
	"NewSource":  true,
	"NewPCG":     true,
	"NewChaCha8": true,
	"NewZipf":    true,
}

// simulationDeterminismLinter reports the three ways the simulation packages can come to
// depend on something other than their input: the wall clock, the shared random source, and
// the order a map is iterated in.
//
// A range over a map is left alone when its body cannot tell what order the entries came in
// (see orderInsensitive). Every other one needs sorted keys, or a
// //nolint:simulation_determinism comment saying why the order cannot reach the result.
var simulationDeterminismLinter = newFileLinter(
	"simulation_determinism",
	"Reports wall clock reads, the shared random source, and map iteration in the packages the headless simulation is built from.",
	func(pass *analysis.Pass, file *ast.File) {
		if !isDeterministicPackage(pass) {
			return
		}

		functionBodies(file, func(body *ast.BlockStmt) {
			inspectShallow(body, func(n ast.Node, _ []ast.Node) {
				switch n := n.(type) {
				case *ast.CallExpr:
					checkDeterministicCall(pass, n)

				case *ast.RangeStmt:
					if isMap(pass, n.X) && !orderInsensitive(pass, n, body) {
						pass.Reportf(n.Pos(), "range over a map visits its entries in a different order on every run."+simulationDeterminismHelp+`
  Range over sorted keys (slices.Sorted(maps.Keys(m))), keep the entries in a slice, or
  collect them and sort the result before the function returns. If the order cannot reach
  the result, such as picking the smallest with ties broken by id, say so in a
  //nolint:simulation_determinism comment.`)
					}
				}
			})
		})
	},
)

func isDeterministicPackage(pass *analysis.Pass) bool {
	// A test variant of a package has the path of the package it tests.
	return slices.Contains(deterministicPackages, strings.TrimSuffix(pass.Pkg.Path(), "_test"))
}

func checkDeterministicCall(pass *analysis.Pass, call *ast.CallExpr) {
	if name, ok := calleeIn(pass, call, "time"); ok {
		switch name {
		case "Now", "Since", "Until":
			pass.Reportf(call.Pos(), "time.%s reads the wall clock."+simulationDeterminismHelp+`
  Simulation time is the elapsedMs handed to Process; add it up if a duration is needed.`, name)
		}

		return
	}

	for _, pkg := range []string{"math/rand", "math/rand/v2"} {
		name, ok := calleeIn(pass, call, pkg)
		if !ok || randomConstructors[name] {
			continue
		}

		// Methods of a *rand.Rand the caller seeded are what the simulation should use.
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if selection := pass.TypesInfo.Selections[sel]; selection != nil {
				continue
			}
		}

		pass.Reportf(call.Pos(), "rand.%s draws from the shared random source, which is seeded differently on every run."+simulationDeterminismHelp+`
  Take a *rand.Rand made from a seed (rand.New(rand.NewSource(seed))) as a parameter.`, name)
	}
}

func isMap(pass *analysis.Pass, expr ast.Expr) bool {
	typ := pass.TypesInfo.TypeOf(expr)
	if typ == nil {
		return false
	}

	_, ok := typ.Underlying().(*types.Map)
	return ok
}

// orderInsensitive reports whether the body of a range over a map does the same thing in
// whatever order the entries come. It recognizes a body that binds neither the key nor the
// value, and a body made only of:
//
//   - adding to or counting in an integer, or setting a flag with |= or &=
//   - deleting from a map being ranged over
//   - appending to a slice that the enclosing function sorts afterward
//   - if statements, continue, and nested range statements holding only the above
//
// Conditions are taken to have no effects. Sums of floats are not recognized: they round
// differently in a different order.
func orderInsensitive(pass *analysis.Pass, stmt *ast.RangeStmt, function *ast.BlockStmt) bool {
	if isBlank(stmt.Key) && isBlank(stmt.Value) {
		return true
	}

	c := commutativeChecker{pass: pass, function: function, after: stmt.End()}
	return c.block(stmt.Body, []string{types.ExprString(stmt.X)})
}

type commutativeChecker struct {
	pass     *analysis.Pass
	function *ast.BlockStmt
	after    token.Pos
}

func (c commutativeChecker) block(block *ast.BlockStmt, ranged []string) bool {
	for _, stmt := range block.List {
		if !c.stmt(stmt, ranged) {
			return false
		}
	}

	return true
}

func (c commutativeChecker) stmt(stmt ast.Stmt, ranged []string) bool {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		return c.block(s, ranged)

	case *ast.BranchStmt:
		return s.Tok == token.CONTINUE && s.Label == nil

	case *ast.IfStmt:
		return s.Init == nil && c.block(s.Body, ranged) && (s.Else == nil || c.stmt(s.Else, ranged))

	case *ast.RangeStmt:
		if isMap(c.pass, s.X) {
			ranged = append(ranged[:len(ranged):len(ranged)], types.ExprString(s.X))
		}

		return c.block(s.Body, ranged)

	case *ast.IncDecStmt:
		return c.isInteger(s.X)

	case *ast.ExprStmt:
		// delete(m, key) where m is a map being ranged over.
		call, ok := s.X.(*ast.CallExpr)
		return ok && isBuiltin(c.pass, call, "delete") && slices.Contains(ranged, types.ExprString(call.Args[0]))

	case *ast.AssignStmt:
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return false
		}

		switch s.Tok {
		case token.ADD_ASSIGN, token.SUB_ASSIGN:
			return c.isInteger(s.Lhs[0])
		case token.OR_ASSIGN, token.AND_ASSIGN:
			return true
		case token.ASSIGN:
			// s = append(s, ...) where s is sorted once the loop is over.
			call, ok := s.Rhs[0].(*ast.CallExpr)
			target := types.ExprString(s.Lhs[0])
			return ok && isBuiltin(c.pass, call, "append") && types.ExprString(call.Args[0]) == target && c.sortedLater(target)
		}
	}

	return false
}

func (c commutativeChecker) isInteger(expr ast.Expr) bool {
	typ := c.pass.TypesInfo.TypeOf(expr)
	if typ == nil {
		return false
	}

	basic, ok := typ.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsInteger != 0
}

// sortedLater reports whether the enclosing function, after the loop, hands the target to a
// function of the sort package or to a sorting function of the slices package.
func (c commutativeChecker) sortedLater(target string) bool {
	sorted := false
	ast.Inspect(c.function, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || call.Pos() < c.after || len(call.Args) == 0 || types.ExprString(call.Args[0]) != target {
			return true
		}

		if _, ok := calleeIn(c.pass, call, "sort"); ok {
			sorted = true
		}
		if name, ok := calleeIn(c.pass, call, "slices"); ok && strings.HasPrefix(name, "Sort") {
			sorted = true
		}

		return true
	})

	return sorted
}

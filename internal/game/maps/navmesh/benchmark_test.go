package navmesh

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// These are the cost of each stage of building the mesh of the test map, and of asking it
// for a path. The same stages over the default map, which this package may not import, are
// measured in the world package.

func BenchmarkConstructTestMap(b *testing.B) {
	tileMap := maps.NewTestMap()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		Construct(tileMap)
	}
}

func BenchmarkNewMeshTestMap(b *testing.B) {
	base := Construct(maps.NewTestMap())
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		NewMesh(base)
	}
}

func BenchmarkNewLaneMapTestMap(b *testing.B) {
	mesh := testMesh()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		NewLaneMap(mesh)
	}
}

// From the far corner of room A to the far corner of room C, through a door and a corridor
// whichever way it goes.
func BenchmarkPlanTestMapLongRoute(b *testing.B) {
	benchmarkPlan(b, testMesh(), maps.TileCenter(1, 1), maps.TileCenter(12, 10), true)
}

// Across room B, where the search has no doorway to go through.
func BenchmarkPlanTestMapShortRoute(b *testing.B) {
	benchmarkPlan(b, testMesh(), maps.TileCenter(1, 6), maps.TileCenter(1, 10), true)
}

// To the sealed closet. A search that fails has looked at everything it can reach, so this
// is the most a plan over this mesh costs.
func BenchmarkPlanTestMapUnreachable(b *testing.B) {
	benchmarkPlan(b, testMesh(), maps.TileCenter(9, 4), maps.TileCenter(11, 1), false)
}

// benchmarkPlan fails when the plan does not come out as the benchmark's name says, so that
// a change to the map cannot turn it into a measurement of something else.
func benchmarkPlan(b *testing.B, mesh *Mesh, from, to math.Vector, reachable bool) {
	b.Helper()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if _, _, ok := mesh.Plan(from, to, nil); ok != reachable {
			b.Fatalf("planned = %v, want %v", ok, reachable)
		}
	}
}

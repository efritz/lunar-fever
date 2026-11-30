package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

// These are the cost of each stage of building the mesh of the default map, and of asking
// it for a path. They are here and not beside the mesh because the default map belongs to
// the world, which the navmesh package may not import.

func BenchmarkConstructDefaultMap(b *testing.B) {
	tileMap := NewDefaultTileMap()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		navmesh.Construct(tileMap)
	}
}

func BenchmarkNewMeshDefaultMap(b *testing.B) {
	base := navmesh.Construct(NewDefaultTileMap())
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		navmesh.NewMesh(base)
	}
}

func BenchmarkNewLaneMapDefaultMap(b *testing.B) {
	mesh := navmesh.NewMesh(navmesh.Construct(NewDefaultTileMap()))
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		navmesh.NewLaneMap(mesh)
	}
}

// From the bottom left corner of the store to the far end of the gallery, which are as far
// apart on foot as two rooms of the default map get.
func BenchmarkPlanDefaultMapLongRoute(b *testing.B) {
	benchmarkPlan(b, maps.TileCenter(20, 8), maps.TileCenter(1, 24))
}

// Across the top of the hub, where the search has no doorway to go through.
func BenchmarkPlanDefaultMapShortRoute(b *testing.B) {
	benchmarkPlan(b, maps.TileCenter(5, 11), maps.TileCenter(5, 16))
}

// The default map has nowhere that cannot be reached, so a plan that fails is measured on
// the test map only, in the navmesh package.
func benchmarkPlan(b *testing.B, from, to math.Vector) {
	b.Helper()
	mesh := navmesh.NewMesh(navmesh.Construct(NewDefaultTileMap()))
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if _, _, ok := mesh.Plan(from, to, nil); !ok {
			b.Fatal("no path")
		}
	}
}

// A world made over a base that is already built, and the bodies of its walls and doors:
// what a rebuild costs on top of constructing the base. It includes a mesh and a lane map,
// which New builds.
func BenchmarkNewWorldWithMapBodiesDefaultMap(b *testing.B) {
	tileMap := NewDefaultTileMap()
	base := navmesh.Construct(tileMap)
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		CreateMapBodies(New(tileMap, base))
	}
}

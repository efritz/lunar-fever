package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/air"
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
		world.CreateMapBodies(world.New(tileMap, base))
	}
}

// The check of a level that the editor asks of the map it is drawing, with every item the default
// level places: the rooms, the bodies of the map, and the air, and no mesh.
func BenchmarkProblemsDefaultLevel(b *testing.B) {
	level := Default()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		Problems(level)
	}
}

// What the check would cost if it built the mesh as a game does, to say what leaving it out saves.
func BenchmarkPopulateWithMeshDefaultLevel(b *testing.B) {
	level := Default()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		PlaceBase(world.New(level.TileMap, navmesh.Construct(level.TileMap)), level)
	}
}

// The wall between the gallery and the hub, which joins the two largest rooms of the default
// map. A breach has to fit in one update, and this is all of it: the rooms, the mesh, and the
// lanes. Each breach needs a world that has not been breached, which is not timed.
func BenchmarkBreachDefaultMap(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		b.StopTimer()
		tileMap := NewDefaultTileMap()
		ctx := world.New(tileMap, navmesh.Construct(tileMap))
		world.CreateMapBodies(ctx)
		b.StartTimer()

		if !world.Breach(ctx, 3, 12, maps.SouthEdge) {
			b.Fatal("nothing to breach")
		}
	}
}

// The hull wall at the west of the hub, one of the two largest rooms of the default map, which
// is a hole in the hull that empties the whole room: the burst, and the way to the hole worked
// out from every tile of it. The breach above has none of this, as no air is under way until
// the decompression system hears of it, so this runs the air directly. The mesh is the larger
// part of a breach. The hole in the hull of the garage and the open south edge of the apron are
// walled up, so that the rooms of the surface, which a world made by Populate starts with no
// air, do not add a burst over their five hundred tiles to this one.
func BenchmarkVentHullOfDefaultMap(b *testing.B) {
	tileMap := NewDefaultTileMap()
	tileMap.SetEdge(43, 5, maps.EastEdge, maps.EdgeWall)
	for col := 6; col <= 57; col++ {
		tileMap.SetEdge(47, col, maps.SouthEdge, maps.EdgeWall)
	}
	tileMap.SetEdge(5, 9, maps.EastEdge, maps.EdgeOpen)
	partition := rooms.Build(tileMap)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tuning := air.DefaultTuning()
		a := air.New(partition, &tuning)
		a.VentOpenings(partition, tileMap)

		if len(a.Bursts) == 0 {
			b.Fatal("no burst")
		}
	}
}

func BenchmarkBuildRoomsDefaultMap(b *testing.B) {
	tileMap := NewDefaultTileMap()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		rooms.Build(tileMap)
	}
}

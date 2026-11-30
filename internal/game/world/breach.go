package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// tileEdge names an edge of the map the way maps.TileMap.SetEdge is told of one.
type tileEdge struct {
	row, col int
	edge     maps.TileEdge
}

// WallBreachedEvent says that the wall or door on an edge of the map is gone.
type WallBreachedEvent struct {
	Row, Col int
	Edge     maps.TileEdge

	// Merges are the rooms that are gone because the edge was all that stood between them
	// and another room. It is empty where the edge was inside one room, or on the hull.
	Merges []rooms.Merge
}

const spanBreach = "breach"

// Breach takes away the wall or door on an edge of the map, along with its bodies, and
// works out the rooms and the navigation mesh again. It returns false, and does nothing, if
// nothing stands on the edge.
//
// Building the mesh is the whole cost, a few milliseconds, which is most of one update. A
// breach is rare enough that this is spent where it happens.
func Breach(ctx *World, row, col int, edge maps.TileEdge) bool {
	if !ctx.TileMap.HasBarrier(row, col, edge.Side()) {
		return false
	}

	span := telemetry.Start(spanBreach)
	defer span.End()

	ctx.TileMap.SetEdge(row, col, edge, maps.EdgeOpen)

	key := tileEdge{row: row, col: col, edge: edge}
	for _, entity := range ctx.edgeBodies[key] {
		ctx.EntityManager.Remove(entity)
	}
	delete(ctx.edgeBodies, key)

	merges := ctx.Rooms.Update(ctx.TileMap)

	ctx.Base = navmesh.Construct(ctx.TileMap)
	ctx.mesh = navmesh.NewMesh(ctx.Base)
	ctx.laneMap = navmesh.NewLaneMap(ctx.mesh)
	ctx.navigation++

	ctx.WallBreached.Publish(WallBreachedEvent{Row: row, Col: col, Edge: edge, Merges: merges})

	return true
}

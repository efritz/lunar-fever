package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/air"
)

// WallBreachedEvent says that the wall or door on an edge of the map is gone.
type WallBreachedEvent struct {
	// EdgeRef is the edge that the wall or door stood on.
	maps.EdgeRef

	// Sides are the rooms on the two sides of the edge as they were before it went: first
	// that of the tile at (Row, Col), then that of the tile across the edge.
	Sides [2]air.Side

	// Merges are the rooms that are gone because the edge was all that stood between them
	// and another room. It is empty where the edge was inside one room, or on the hull.
	Merges []rooms.Merge
}

const spanBreach = "breach"

// Breach takes away the wall or door on an edge of the map, along with its bodies, and
// works out the rooms and the navigation mesh again. It returns false, and does nothing, if
// nothing stands on the edge.
//
// Building the mesh is most of the cost, and only the rooms beside the edge are built
// again (rebuildNavigation). A breach is rare enough that this is spent where it happens.
func Breach(ctx *World, row, col int, edge maps.TileEdge) bool {
	if !ctx.TileMap.HasBarrier(row, col, edge.Side()) {
		return false
	}

	span := telemetry.Start(spanBreach)
	defer span.End()

	nRow, nCol := edge.Neighbor(row, col)
	sides := [2]air.Side{ctx.Air.SideAt(ctx.Rooms, row, col), ctx.Air.SideAt(ctx.Rooms, nRow, nCol)}
	before := ctx.Rooms.Rooms()

	key := maps.EdgeRef{Row: row, Col: col, Edge: edge}
	stood := maps.EdgeWall
	if _, ok := ctx.doorOn(key); ok {
		stood = maps.EdgeDoor
	}

	destroyed := stood == maps.EdgeDoor && ctx.destroyRoverDoor(key)

	ctx.TileMap.SetEdge(row, col, edge, maps.EdgeOpen)
	for _, entity := range ctx.edgeBodies[key] {
		ctx.EntityManager.Remove(entity)
	}
	delete(ctx.edgeBodies, key)

	if destroyed {
		// What is left of the doorway is no rover door's, so its doors are not operated and
		// not held any longer.
		ctx.refreshOperated()
	}

	merges := ctx.Rooms.Update(ctx.TileMap)
	ctx.Air.MergeRooms(before, merges)
	ctx.refreshAirLocks()

	ctx.rebuildNavigation(key)
	ctx.breaches = append(ctx.breaches, BreachedEdge{EdgeRef: key, Stood: stood})

	ctx.WallBreached.Publish(WallBreachedEvent{EdgeRef: key, Sides: sides, Merges: merges})

	return true
}

// rebuildNavigation builds the navigation mesh, and everything worked out from it, again
// from the tile map as it is now that what stands on one edge of it has changed, and
// counts the build. The rooms that the edge is not beside keep their triangles
// (Base.Rebuild). Everything worked out from the triangles is worked out whole: every
// triangle is numbered again, and so is every node of the graph.
func (w *World) rebuildNavigation(edge maps.EdgeRef) {
	w.Base = w.Base.Rebuild(w.TileMap, edge)
	w.mesh = navmesh.NewMesh(w.Base)
	w.laneMap = navmesh.NewLaneMap(w.mesh)
	w.nodeRooms = roomsOfNodes(w.Base, w.Rooms)
	w.lockedNodes = w.findLockedNodes()
	w.navigation++
}

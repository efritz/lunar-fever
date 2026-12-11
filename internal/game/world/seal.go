package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// BreachedEdge is a hole that a breach has left in the base and nothing has sealed.
type BreachedEdge struct {
	// EdgeRef is the edge of the map that the hole is on.
	maps.EdgeRef

	// Stood is what the breach took away, a wall or a door, and what a seal puts back.
	Stood maps.EdgeKind
}

// Center returns the middle of the hole.
func (b BreachedEdge) Center() math.Vector {
	from, to := b.Ends()
	return from.Add(to).Divs(2)
}

// Breaches returns the holes that breaches have left and nothing has sealed, in the order
// they were made. The slice is the world's own and is not to be changed.
func (w *World) Breaches() []BreachedEdge {
	return w.breaches
}

// breachOn returns the hole on an edge of the map and where it is among the holes.
func (w *World) breachOn(edge maps.EdgeRef) (BreachedEdge, int, bool) {
	index := slices.IndexFunc(w.breaches, func(b BreachedEdge) bool { return b.EdgeRef == edge })
	if index < 0 {
		return BreachedEdge{}, index, false
	}

	return w.breaches[index], index, true
}

const spanSeal = "seal"

// CanSeal returns true if a breach has left a hole on an edge of the map and nothing stands
// in it. A wall is not put back through a body: a scientist in the hole, standing or
// fallen, or a rover across it, has to be out of it first.
func CanSeal(ctx *World, edge maps.EdgeRef) bool {
	if _, _, ok := ctx.breachOn(edge); !ok {
		return false
	}

	// Where the bodies of the wall will stand, on both sides of the edge
	from, to := edge.Ends()
	reach := math.Vector{X: constants.WallInset + constants.WallHalfThickness, Y: constants.WallInset + constants.WallHalfThickness}
	wall := math.Rect{Min: from.Sub(reach), Max: to.Add(reach)}

	for _, entity := range ctx.ScientistCollection.Entities() {
		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok && physicsComponent.Body.CoverBound().Intersects(wall) {
			return false
		}
	}
	for _, entity := range append(slices.Clone(ctx.RoverCollection.Entities()), ctx.RobotCollection.Entities()...) {
		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok && physicsComponent.Body.CoverBound().Intersects(wall) {
			return false
		}
	}

	return true
}

// Seal puts back the wall or door that a breach took from an edge of the map, with its
// bodies, and works out the rooms and the navigation mesh again. It returns false, and does
// nothing, if no breach left a hole there or something stands in it (CanSeal).
//
// The air that is left stays where it is: a room that the seal cuts in two is two rooms at
// the pressure the one was at, and the burst through the hole is over. The seal puts no
// air back itself: a room with no hole in its hull fills again over time (Air.Refill).
//
// Like a breach, it builds the rooms of the mesh beside the edge again.
func Seal(ctx *World, edge maps.EdgeRef) bool {
	if !CanSeal(ctx, edge) {
		return false
	}

	breach, index, _ := ctx.breachOn(edge)

	span := telemetry.Start(spanSeal)
	defer span.End()

	nRow, nCol := edge.Edge.Neighbor(edge.Row, edge.Col)
	tiles := [2]maps.Tile{{Row: edge.Row, Col: edge.Col}, {Row: nRow, Col: nCol}}
	before := [2]rooms.ID{ctx.Rooms.At(edge.Row, edge.Col), ctx.Rooms.At(nRow, nCol)}

	ctx.TileMap.SetEdge(edge.Row, edge.Col, edge.Edge, breach.Stood)
	createEdgeBodies(ctx, edge)
	ctx.lockWithDoorway(edge)

	// A room that the seal has cut in two keeps its id on one side, and the other side is
	// a room that was not there before. It has the air that the one had.
	ctx.Rooms.Update(ctx.TileMap)
	for i, tile := range tiles {
		if after := ctx.Rooms.At(tile.Row, tile.Col); after != before[i] && after != rooms.Outside {
			ctx.Air.SplitRoom(before[i], after)
		}
	}
	ctx.Air.EdgeClosed(ctx.Rooms, ctx.TileMap, edge)

	ctx.rebuildNavigation(edge)
	ctx.breaches = slices.Delete(ctx.breaches, index, index+1)

	return true
}

// lockWithDoorway locks a door that has just been put on an edge of the map if the doors
// it stands side by side with are locked: they are one doorway, and lock together.
func (w *World) lockWithDoorway(edge maps.EdgeRef) {
	if _, ok := w.doorOn(edge); !ok {
		return
	}

	if !w.DoorLocked(alongEdge(edge, -1)) && !w.DoorLocked(alongEdge(edge, 1)) {
		return
	}

	for _, entity := range w.edgeBodies[edge] {
		if component, ok := w.DoorComponentManager.GetComponent(entity); ok {
			component.Locked = true
		}
	}
}

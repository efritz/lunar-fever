package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// ChargeFuseMs is how long a charge takes to go off once it is armed: long enough for
	// whoever armed it to walk out of the room it is about to empty.
	ChargeFuseMs = int64(3000)

	// ChargeFuseTickMs is the time between the ticks of a fuse: one as it is armed, and one
	// each time another of these has run out of it.
	ChargeFuseTickMs = int64(500)

	// chargeReach is how far the middle of a charge can be from a wall or door and still
	// breach it: half a tile, so a charge breaches a wall of the tile it lies in only from
	// the half of the tile beside that wall.
	chargeReach = float32(constants.TileSize) / 2
)

// ChargeFuseTickedEvent says that the fuse of an armed charge has run down by another
// ChargeFuseTickMs, or that it has just been armed, and where the charge lies. The tick of a
// fuse that has run out is not announced: the charge goes off (ChargeDetonatedEvent).
type ChargeFuseTickedEvent struct {
	Position math.Vector
}

// fuseTicksLeft is how many ticks a fuse has still to give: one at the start of every
// ChargeFuseTickMs that is left of it.
func fuseTicksLeft(fuseMs int64) int64 {
	return (fuseMs + ChargeFuseTickMs - 1) / ChargeFuseTickMs
}

// ChargeDetonatedEvent says that a charge has gone off, where it lay. It is published
// before the wall it breaches, if there is one, is taken away.
type ChargeDetonatedEvent struct {
	Position math.Vector
}

// CanArm returns true if an object can be armed: it is a charge, lies on the floor, and is
// not armed already.
func CanArm(ctx *World, object entity.Entity) bool {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	return ok && objectComponent.Kind == ObjectCharge && !objectComponent.Carried && !objectComponent.Armed
}

// Arm starts the fuse of a charge, which goes off when it has run out (Detonate), and
// announces its first tick. An armed charge cannot be picked up again. It returns false, and does nothing, if the object
// cannot be armed (CanArm).
func Arm(ctx *World, object entity.Entity) bool {
	if !CanArm(ctx, object) {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok {
		return false
	}

	objectComponent.Armed, objectComponent.FuseMs = true, ChargeFuseMs

	if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object); ok {
		ctx.ChargeFuseTicked.Publish(ChargeFuseTickedEvent{Position: physicsComponent.Body.Position})
	}

	return true
}

// Detonate sets off a charge that lies on the floor, armed or not. The charge is gone, and
// the wall or door nearest it is breached, if one is in its reach (ChargeTarget). It hurts
// nobody and throws nothing: the air that leaves by the hole does that. It returns false,
// and does nothing, if the object is not a charge or is being carried.
func Detonate(ctx *World, object entity.Entity) bool {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok || objectComponent.Kind != ObjectCharge || objectComponent.Carried {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object)
	if !ok {
		return false
	}
	position := physicsComponent.Body.Position

	ctx.EntityManager.Remove(object)
	ctx.ChargeDetonated.Publish(ChargeDetonatedEvent{Position: position})
	EmitDust(ctx, position, dustPerCharge)

	if edge, ok := ChargeTarget(ctx, position); ok {
		Breach(ctx, edge.Row, edge.Col, edge.Edge)
	}

	return true
}

// ChargeTarget returns the edge of the map that a charge at a position would breach: the
// one with a wall or door on it that is nearest, measured to the nearest part of the edge.
// The flag is false if none is within reach. The charge may have been pushed or carried
// since it was armed, and may lie outside the hull, so every edge about the tile it is in
// is asked, in a fixed order. Of two as near as each other it is the first.
func ChargeTarget(ctx *World, position math.Vector) (maps.EdgeRef, bool) {
	var nearest maps.EdgeRef
	nearestDistance, found := chargeReach, false

	at := maps.TileAt(position)
	for row := at.Row - 1; row <= at.Row+1; row++ {
		for col := at.Col - 1; col <= at.Col+1; col++ {
			for _, side := range maps.TileSides {
				if !ctx.TileMap.HasBarrier(row, col, side) {
					continue
				}

				edge := maps.EdgeOnSide(maps.Tile{Row: row, Col: col}, side)
				from, to := edge.Ends()
				if distance := math.PointToSegmentDistance(position, from, to); distance < nearestDistance {
					nearest, nearestDistance, found = edge, distance, true
				}
			}
		}
	}

	return nearest, found
}

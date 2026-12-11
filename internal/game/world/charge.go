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
// before the wall it breaches, if there is one, is taken away, and before anything is hurt
// by the blast.
type ChargeDetonatedEvent struct {
	Position math.Vector
}

// ChargeTuning is the numbers of the blast of a charge that goes off (Detonate).
type ChargeTuning struct {
	// BlastRadius is how far from a charge its blast reaches, in units, measured to the middle
	// of a body.
	BlastRadius float32

	// BlastDamage is the health a body at the middle of the blast loses, and BlastEdgeDamage
	// what one at the edge of it loses. It falls in a straight line between them.
	BlastDamage     float32
	BlastEdgeDamage float32

	// BlastPush is the speed a body at the middle of the blast is thrown away from it at, in
	// units per millisecond. It falls in a straight line to none at the edge.
	BlastPush float32

	// ChainFuseMs is what is left of the fuse of another charge that the blast reaches, if it
	// had more or was not armed: long enough that the blasts of a row of charges are told
	// apart.
	ChainFuseMs int64
}

// DefaultChargeTuning returns the numbers of the blast as they were tuned by hand: it reaches
// two tiles and a half, kills a scientist (100 health) within about a tile of it, and still
// hurts one at its edge.
func DefaultChargeTuning() ChargeTuning {
	return ChargeTuning{
		BlastRadius:     2.5 * constants.TileSize,
		BlastDamage:     150,
		BlastEdgeDamage: 20,
		BlastPush:       0.4,
		ChainFuseMs:     150,
	}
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

// Detonate sets off a charge that lies on the floor, armed or not. The charge is gone, the
// wall or door nearest it is breached, if one is in its reach (ChargeTarget), and then
// everything about it is caught in its blast (blast). It returns false, and does nothing, if
// the object is not a charge or is being carried.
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

	blast(ctx, object, position)

	return true
}

// blast hurts, throws, and sets off what lies within the blast radius of a charge that went
// off at a point, with nothing between it and the point that stops a look (ClearBetween): a
// wall, a door that is shut, or a fixture. The wall or door the charge breached is gone
// already, and stops nothing.
//
// A body with health loses it by how near it is (Damage), and every body that moves is
// thrown straight away from the point, by how near it is. An object on the floor is thrown
// and not broken, and another charge is set off a moment later (ChainFuseMs). A rover is too
// heavy to be thrown, and a body that rides in one (its collisions are off) is not reached.
//
// The bodies are found first and then acted on, in the order of their ids, since a death
// that the damage leads to is heard by systems that may change the bodies there are.
func blast(ctx *World, source entity.Entity, center math.Vector) {
	numbers := ctx.Tuning.Charge
	if numbers.BlastRadius <= 0 {
		return
	}

	type caught struct {
		entity   entity.Entity
		away     math.Vector
		distance float32
		nearness float32
	}

	// The walls are looked for where they are now, without the one just breached.
	ctx.BodyIndex.Refresh()

	var bodies []caught
	for _, e := range ctx.PhysicsCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(e)
		if !ok || physicsComponent.Body.Static() || physicsComponent.CollisionsDisabled || ctx.GroupManager.HasGroup(e, constants.GroupRover) {
			continue
		}

		position := physicsComponent.Body.Position
		away := position.Sub(center)
		distance := away.Len()
		if distance > numbers.BlastRadius || !ctx.ClearBetween(source, e, center, position) {
			continue
		}

		bodies = append(bodies, caught{entity: e, away: away, distance: distance, nearness: 1 - distance/numbers.BlastRadius})
	}

	for _, body := range bodies {
		Damage(ctx, body.entity, numbers.BlastEdgeDamage+(numbers.BlastDamage-numbers.BlastEdgeDamage)*body.nearness)

		// Read again, as a scientist that died of it was given the body of one lying down.
		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(body.entity); ok && body.distance > 0 {
			push := body.away.Divs(body.distance).Muls(numbers.BlastPush * body.nearness)
			physicsComponent.Body.LinearVelocity = physicsComponent.Body.LinearVelocity.Add(push)
		}

		ignite(ctx, body.entity, numbers.ChainFuseMs)
	}
}

// ignite sets off a charge on the floor that a blast reached, after a fuse of fuseMs, or
// sooner if its own fuse has less left. It is not announced as a tick: the fuse is too short
// to be heard. Anything else is left alone.
func ignite(ctx *World, object entity.Entity, fuseMs int64) {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok || objectComponent.Kind != ObjectCharge || objectComponent.Carried {
		return
	}

	if !objectComponent.Armed || objectComponent.FuseMs > fuseMs {
		objectComponent.Armed, objectComponent.FuseMs = true, fuseMs
	}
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

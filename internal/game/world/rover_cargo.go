package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// Cargo returns the crates a rover carries, in the order of its slots.
func Cargo(ctx *World, rover entity.Entity) []entity.Entity {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return nil
	}

	return roverComponent.Cargo.Held()
}

// CargoSlots returns the slots of the cargo area of a rover, from the first, as many as
// Tuning.Rover.CargoSlots, or more while a slot past that still holds a crate.
func CargoSlots(ctx *World, rover entity.Entity) []Slot {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return nil
	}

	return roverComponent.Cargo.Slots(ctx.Tuning.Rover.CargoSlots)
}

// CanLoad returns true if a scientist can load a crate into the cargo area of a rover: they
// are up, the rover is stopped and has a slot free, and the crate is a large object that lies
// on the floor within Tuning.Rover.LoadReach of its hull. How near the scientist is to the
// crate is not asked here (InteractableFor finds what is in their reach).
func CanLoad(ctx *World, scientist, crate, rover entity.Entity) bool {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok || ctx.Fallen(scientist) {
		return false
	}

	if _, free := roverComponent.Cargo.FirstFree(ctx.Tuning.Rover.CargoSlots); !free {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(crate)
	if !ok || objectComponent.Carried || roverComponent.Cargo.Accepts(objectComponent.Kind) != nil {
		return false
	}

	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok || roverPhysics.Body.LinearVelocity.Len() >= StandingSpeed {
		return false
	}

	cratePhysics, ok := ctx.PhysicsComponentManager.GetComponent(crate)
	if !ok {
		return false
	}

	return distanceToHull(roverPhysics.Body, cratePhysics.Body.Position) <= ctx.Tuning.Rover.LoadReach
}

// distanceToHull returns how far a point is from the box that the collider of a rover fills,
// tires included (roverHalfTrack across, roverHalfLength along), which is zero inside it.
func distanceToHull(rover *physics.Body, point math.Vector) float32 {
	// The point in the frame of the rover: x across it, and y along it
	offset := point.Sub(rover.Position)
	local := math.Vector{
		X: offset.Dot(rover.Rotation.Mul(math.Vector{X: 1})),
		Y: offset.Dot(rover.Rotation.Mul(math.Vector{Y: 1})),
	}

	beyond := math.Vector{
		X: max(abs(local.X)-roverHalfTrack, 0),
		Y: max(abs(local.Y)-roverHalfLength, 0),
	}

	return beyond.Len()
}

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}

	return x
}

// Load puts a crate in the cargo area of a rover. The crate has no body from then on, and is
// where the rover is: it is in exactly one of the floor, an inventory, a locker, and a cargo
// area. It returns false, and does nothing, if the scientist cannot load it (CanLoad).
func Load(ctx *World, scientist, crate, rover entity.Entity) bool {
	if !CanLoad(ctx, scientist, crate, rover) {
		return false
	}

	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return false
	}
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(crate)
	if !ok {
		return false
	}

	slot, _ := roverComponent.Cargo.FirstFree(ctx.Tuning.Rover.CargoSlots)
	roverComponent.Cargo.Put(slot, crate)
	objectComponent.Carried = true
	ctx.PhysicsComponentManager.RemoveComponent(crate)

	return true
}

// CanUnload returns true if a scientist can unload a rover: they are up, the rover is stopped
// and carries a crate, and some side of it is clear to set the crate loaded last down on.
func CanUnload(ctx *World, scientist, rover entity.Entity) bool {
	slot, ok := lastLoaded(ctx, rover)
	return ok && CanUnloadAt(ctx, scientist, rover, slot)
}

// CanUnloadAt is CanUnload for the crate in a slot.
func CanUnloadAt(ctx *World, scientist, rover entity.Entity, slot int) bool {
	_, ok := unloadSpot(ctx, scientist, rover, slot)
	return ok
}

// lastLoaded returns the last filled slot of the cargo area of a rover.
func lastLoaded(ctx *World, rover entity.Entity) (int, bool) {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return 0, false
	}

	return roverComponent.Cargo.LastFilled()
}

// Unload sets the crate that was loaded last down beside a rover, on the first side that is
// clear (unloadSpot). It returns false, and does nothing, if the scientist cannot unload it
// (CanUnload).
func Unload(ctx *World, scientist, rover entity.Entity) bool {
	slot, ok := lastLoaded(ctx, rover)
	return ok && UnloadAt(ctx, scientist, rover, slot)
}

// UnloadAt sets the crate in a slot of the cargo area of a rover down beside it. It returns
// false, and does nothing, if the scientist cannot (CanUnloadAt).
func UnloadAt(ctx *World, scientist, rover entity.Entity, slot int) bool {
	spot, ok := unloadSpot(ctx, scientist, rover, slot)
	if !ok {
		return false
	}

	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return false
	}

	loaded, _ := roverComponent.Cargo.At(slot)
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(loaded)
	if !ok {
		return false
	}

	roverComponent.Cargo.Take(slot)
	objectComponent.Carried = false
	ctx.PhysicsComponentManager.AddComponent(loaded, &physics.PhysicsComponent{Body: newObjectBody(objectComponent.Kind, spot)})

	// What is asked next, in this update, finds the crate where it was put.
	ctx.BodyIndex.Refresh()

	return true
}

// unloadSpot returns where the crate in a slot would be set down: beside the first of the
// left, the right, the back, and the front of the rover that nothing is in the way of, in the
// order that exitSpot tries them, so that the result is the same every time. The flag is false
// if the rover carries nothing, is rolling, or every side is taken, or the scientist has
// fallen.
func unloadSpot(ctx *World, scientist, rover entity.Entity, slot int) (math.Vector, bool) {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok || ctx.Fallen(scientist) {
		return math.Vector{}, false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return math.Vector{}, false
	}
	body := physicsComponent.Body

	if body.LinearVelocity.Len() >= StandingSpeed {
		return math.Vector{}, false
	}

	loaded, filled := roverComponent.Cargo.At(slot)
	if !filled {
		return math.Vector{}, false
	}

	crate, ok := ctx.ObjectComponentManager.GetComponent(loaded)
	if !ok {
		return math.Vector{}, false
	}
	half := crate.Kind.HalfSize()

	for _, side := range roverSides {
		// A crate is set down beyond the tires, which stand out from the hull at each side
		reach := side.reach
		if side.out.X != 0 {
			reach = roverHalfTrack
		}

		out := body.Rotation.Mul(side.out)
		along := out.Orthogonalize().Muls(half)
		spot := body.Position.Add(out.Muls(reach + roverExitGap + half))

		near := body.Position.Add(out.Muls(reach))
		far := spot.Add(out.Muls(half))
		area := math.BoundsOf(near.Add(along), near.Sub(along), far.Add(along), far.Sub(along))

		// The driver of the rover does not stand in the way: they are at the wheel
		if clear(ctx, area, rover, roverComponent.Driver) {
			return spot, true
		}
	}

	return math.Vector{}, false
}

// RoverWorkingSpot returns where a scientist stands to work at a rover that they come to from a
// point: beside it, beyond the tires, on the side of it (left or right) that is nearer the
// point, so that they do not push against its hull on the way to its middle. It is the middle
// of the rover when there is none.
func RoverWorkingSpot(ctx *World, rover entity.Entity, from math.Vector) math.Vector {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return math.Vector{}
	}
	body := physicsComponent.Body

	left, right := body.Rotation.Mul(math.Vector{X: -1}), body.Rotation.Mul(math.Vector{X: 1})
	out := left
	if from.Sub(body.Position).Dot(right) > 0 {
		out = right
	}

	return body.Position.Add(out.Muls(roverHalfTrack + constants.AgentRadius + roverExitGap))
}

package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

const (
	// BreathablePressure is the least pressure a scientist can breathe at without harm.
	// Two rooms of a size that share the air of one are left at a half, which can still
	// be breathed.
	BreathablePressure = float32(0.5)

	// suffocationDamagePerSecond is the health a scientist loses each second where there is
	// no air at all, so one who starts whole lasts ten seconds outside. In air that is only
	// thin it loses less, by how far the pressure is under BreathablePressure.
	suffocationDamagePerSecond = float32(10)
)

// suffocationSystem takes health from every scientist who is outside, or in a room whose
// air is too thin to breathe, for as long as they are there. It stops when they are back in
// air, and nothing gives back what was lost.
type suffocationSystem struct {
	*World
}

func NewSuffocationSystem(ctx *World) system.System {
	return &suffocationSystem{World: ctx}
}

func (s *suffocationSystem) Process(elapsedMs int64) {
	for _, entity := range s.ScientistCollection.Entities() {
		breathSuit(s.World, entity, elapsedMs)

		if rate := SuffocationRate(s.World, entity); rate > 0 {
			Damage(s.World, entity, rate*float32(elapsedMs)/1000)
		}
	}
}

// SuffocationRate returns the health that a scientist is losing each second to the lack of
// air where they are. It is zero for one who can breathe, for one who has died, and for the
// driver of a rover, which carries its own air, and for one in a suit with the helmet shut, until its air is used up (SuitOxygen).
func SuffocationRate(ctx *World, scientist entity.Entity) float32 {
	if ctx.Fallen(scientist) {
		return 0
	}
	if _, driving := Driving(ctx, scientist); driving {
		return 0
	}
	if Sealed(ctx, scientist) {
		// The air in the suit is all there is while the helmet is shut, and when it is used up
		// the wearer has none, wherever they are
		if left, _ := SuitOxygen(ctx, scientist); left > 0 {
			return 0
		}

		return suffocationDamagePerSecond
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return 0
	}

	pressure := ctx.RoomState(ctx.Rooms.AtPoint(physicsComponent.Body.Position)).Pressure
	if pressure >= BreathablePressure {
		return 0
	}

	return suffocationDamagePerSecond * (1 - pressure/BreathablePressure)
}

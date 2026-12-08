package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

type actorState struct {
	spec        Actor
	entity      entity.Entity
	component   *physics.PhysicsComponent
	path        *npc.PathfindingComponent // nil for scripted bodies
	inputs      []Input                   // inputs not yet acted on
	destination *math.Vector              // where a scripted body is currently walking to
}

func (a *actorState) reset(ctx *world.World) {
	// A body that ran out of health in the last scenario (it was put where there is no air) is
	// whole again, and standing, or it would lie where it is put for every scenario after
	world.Revive(ctx, a.entity)

	body := a.component.Body
	body.Position = a.spec.Start
	body.LinearVelocity = math.Vector{}
	body.AngularVelocity = 0
	body.SetOrient(0)
	a.component.CollisionsDisabled = false

	a.dress(ctx)

	a.inputs = a.spec.Inputs
	a.destination = nil
	if a.path != nil {
		a.path.Behavior = a.spec.Behavior
		a.path.Reset()
	}
}

func (a *actorState) target() *math.Vector {
	if a.path != nil {
		return a.path.Target
	}

	return a.destination
}

func (a *actorState) idle() bool {
	return len(a.inputs) == 0 && a.target() == nil
}

// scriptedArrivalRadius is how close a scripted body gets to a position before moving on.
const scriptedArrivalRadius = float32(8)

// advance acts on the inputs that have come due, and steers a scripted body.
func (a *actorState) advance(timeMs int64) {
	if a.path != nil {
		for len(a.inputs) > 0 && a.inputs[0].AtMs <= timeMs {
			target := a.inputs[0].Target
			a.path.Target = &target
			a.inputs = a.inputs[1:]
		}

		return
	}

	body := a.component.Body
	if a.destination != nil && a.destination.Sub(body.Position).Len() < scriptedArrivalRadius {
		a.destination = nil
	}
	if a.destination == nil && len(a.inputs) > 0 && a.inputs[0].AtMs <= timeMs {
		destination := a.inputs[0].Target
		a.destination = &destination
		a.inputs = a.inputs[1:]
	}

	// A scripted body is steered the way the player movement system steers the player
	if a.destination == nil {
		walking.BrakeBody(body, constants.StepMs)
		return
	}

	direction := a.destination.Sub(body.Position).Normalize()
	walking.SteerBody(body, direction, constants.StepMs)
	body.SetOrient(walking.Facing(direction))
}

// dress puts the suit of the spec on the body, in the air of the room it starts in.
func (a *actorState) dress(ctx *world.World) {
	if a.spec.Wears == WearsNothing {
		return
	}

	suit, ok := world.CreateCarriedObject(ctx, world.ObjectSuit, a.entity)
	if !ok || !world.PutOn(ctx, a.entity, suit) {
		return
	}

	if a.spec.Wears == WearsSealed {
		world.SealHelmet(ctx, a.entity)
	}
}

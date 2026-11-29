package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoorOpenerSkipsEntitiesWithoutBodies(t *testing.T) {
	ctx, player := testWorld(t)

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	playerPhysics.Body.Position = math.Vector{X: 100, Y: 100}

	// A scientist without a body, created before the player is looked at, must not stop the
	// player opening doors.
	bodiless := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(bodiless, constants.KindScientist)

	addDoor := func(position math.Vector, withBody bool) entity.Entity {
		door := ctx.EntityManager.Create()
		ctx.GroupManager.AddGroup(door, constants.KindDoor)
		if withBody {
			body := physics.NewBody(constants.KindDoor, []physics.Fixture{physics.NewBasicFixture(0, 0, 32, 2, 0, 0, 0, 0)})
			body.Position = position
			ctx.PhysicsComponentManager.AddComponent(door, &physics.PhysicsComponent{Body: body})
		}
		return door
	}

	// A door without a body comes first, and must not stop the doors after it being processed.
	addDoor(math.Vector{}, false)
	near := addDoor(math.Vector{X: 120, Y: 100}, true)
	far := addDoor(math.Vector{X: 500, Y: 500}, true)

	NewDoorOpenerSystem(ctx).Process(16)

	nearPhysics, _ := ctx.PhysicsComponentManager.GetComponent(near)
	farPhysics, _ := ctx.PhysicsComponentManager.GetComponent(far)
	assert.True(t, nearPhysics.CollisionsDisabled, "a door near a scientist opens")
	assert.False(t, farPhysics.CollisionsDisabled, "a door far from every scientist stays shut")
}

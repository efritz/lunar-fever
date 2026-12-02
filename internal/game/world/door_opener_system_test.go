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

// The doors are listed once and found through a grid from then on, so a door that comes or
// goes after the first update has to be seen by the next.
func TestDoorOpenerSeesDoorsThatComeAndGo(t *testing.T) {
	ctx, player := testWorld(t)

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	playerPhysics.Body.Position = math.Vector{X: 100, Y: 100}

	addDoor := func(position math.Vector) (entity.Entity, *physics.PhysicsComponent) {
		door := ctx.EntityManager.Create()
		ctx.GroupManager.AddGroup(door, constants.KindDoor)

		body := physics.NewBody(constants.KindDoor, []physics.Fixture{physics.NewBasicFixture(0, 0, 32, 2, 0, 0, 0, 0)})
		body.Position = position
		component := &physics.PhysicsComponent{Body: body}
		ctx.PhysicsComponentManager.AddComponent(door, component)

		return door, component
	}

	system := NewDoorOpenerSystem(ctx)
	system.Process(16)

	first, firstPhysics := addDoor(math.Vector{X: 120, Y: 100})
	_, farPhysics := addDoor(math.Vector{X: 5000, Y: -3000})
	system.Process(16)
	assert.True(t, firstPhysics.CollisionsDisabled, "a door made after the first update opens")
	assert.False(t, farPhysics.CollisionsDisabled, "a door outside where the doors were is found, and stays shut")

	// The scientist walks to the far door, which opens, and the first shuts behind them.
	playerPhysics.Body.Position = math.Vector{X: 5010, Y: -3000}
	system.Process(16)
	assert.False(t, firstPhysics.CollisionsDisabled)
	assert.True(t, farPhysics.CollisionsDisabled)

	// A door that is gone is no longer written to.
	ctx.EntityManager.Remove(first)
	firstPhysics.CollisionsDisabled = true
	playerPhysics.Body.Position = math.Vector{X: 100, Y: 100}
	system.Process(16)
	assert.True(t, firstPhysics.CollisionsDisabled, "the body of a door that was removed is left as it is")
	assert.False(t, farPhysics.CollisionsDisabled)
}

// An open door stays open over a scientist who is in it, though it is locked or they have
// fallen, and a locked door does not open for one beside it.
func TestDoorOpenerHoldsAnOpenDoorOverABodyInIt(t *testing.T) {
	ctx, player := testWorld(t)

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	door := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(door, constants.KindDoor)
	body := physics.NewBody(constants.KindDoor, []physics.Fixture{physics.NewBasicFixture(0, 0, 32, 2, 0, 0, 0, 0)})
	body.Position = math.Vector{X: 400, Y: 400}
	doorPhysics := &physics.PhysicsComponent{Body: body}
	ctx.PhysicsComponentManager.AddComponent(door, doorPhysics)
	doorComponent := &DoorComponent{Locked: true}
	ctx.DoorComponentManager.AddComponent(door, doorComponent)

	system := NewDoorOpenerSystem(ctx)

	// Beside the locked door, and not in it.
	playerPhysics.Body.Position = math.Vector{X: 400, Y: 370}
	system.Process(16)
	assert.False(t, doorPhysics.CollisionsDisabled, "a locked door opens for nobody")

	// In the door, which was open when it was locked.
	playerPhysics.Body.Position = math.Vector{X: 400, Y: 400}
	doorPhysics.CollisionsDisabled = true
	system.Process(16)
	assert.True(t, doorPhysics.CollisionsDisabled, "a door does not shut on a body in it")

	// Out of the door again, and it shuts and stays shut.
	playerPhysics.Body.Position = math.Vector{X: 400, Y: 370}
	system.Process(16)
	assert.False(t, doorPhysics.CollisionsDisabled)

	doorComponent.Locked = false
	system.Process(16)
	assert.True(t, doorPhysics.CollisionsDisabled, "an unlocked door opens for a scientist beside it")
}

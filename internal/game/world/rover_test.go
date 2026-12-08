package world

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// drivenRover returns a rover with the player at its wheel, and their bodies.
func drivenRover(t *testing.T) (*World, *RoverComponent, *physics.Body, *physics.PhysicsComponent) {
	t.Helper()

	ctx, player := testWorld(t)
	rover := CreateRover(ctx, v(400, 400))
	require.True(t, EnterRover(ctx, player, rover))

	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	return ctx, roverComponent, roverPhysics.Body, playerPhysics
}

// createScientist creates a scientist who is not the player: there is one of those.
func createScientist(ctx *World, position math.Vector) entity.Entity {
	scientist := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(scientist, constants.KindScientist)

	body := NewScientistBody()
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(scientist, &physics.PhysicsComponent{Body: body})
	ctx.HealthComponentManager.AddComponent(scientist, &HealthComponent{Health: 100, MaxHealth: 100})

	return scientist
}

// drive runs the rover system alone for a length of time. Nothing moves the rover or damps
// it, so its velocity is what it was steered to.
func drive(ctx *World, ms int64) {
	s := NewRoverSystem(ctx)
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.Process(constants.StepMs)
	}
}

func TestEnterAndExitRover(t *testing.T) {
	ctx, player := testWorld(t)
	rover := CreateRover(ctx, v(400, 400))
	other := createScientist(ctx, v(100, 200))

	_, ok := Driving(ctx, player)
	assert.False(t, ok)
	assert.False(t, ExitRover(ctx, rover), "nobody is in it")

	require.True(t, EnterRover(ctx, player, rover))
	driving, ok := Driving(ctx, player)
	require.True(t, ok)
	assert.Equal(t, rover, driving)

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	assert.True(t, playerPhysics.CollisionsDisabled, "the driver collides with nothing")
	assert.Equal(t, v(400, 400), playerPhysics.Body.Position)

	assert.False(t, EnterRover(ctx, other, rover), "the wheel is taken")

	// The driver gets out on the left of a rover that faces up the screen
	require.True(t, ExitRover(ctx, rover))
	_, ok = Driving(ctx, player)
	assert.False(t, ok)
	assert.False(t, playerPhysics.CollisionsDisabled)
	assert.Equal(t, v(400-roverHalfWidth-roverExitGap-constants.AgentRadius, 400), playerPhysics.Body.Position)

	Damage(ctx, other, 1000)
	assert.False(t, EnterRover(ctx, other, rover), "the dead drive nothing")
}

func TestNobodyGetsOutOfARollingRover(t *testing.T) {
	ctx, roverComponent, body, _ := drivenRover(t)
	rover := ctx.RoverCollection.Entities()[0]

	roverComponent.Throttle = 1
	drive(ctx, 1000)
	require.Greater(t, body.LinearVelocity.Len(), float32(StandingSpeed))
	assert.False(t, ExitRover(ctx, rover))
	assert.Equal(t, []Choice{{ActionEnterRover, false}, {ActionExitRover, false}, {ActionOpenDoor, false}, {ActionCloseDoor, false}, {ActionLoad, false}, {ActionUnload, false}}, Choices(ctx, entity.Entity{}, Interactable{Kind: InteractableRover, Entity: rover}))

	roverComponent.Throttle, roverComponent.Brake = 0, true
	drive(ctx, 2000)
	assert.Less(t, body.LinearVelocity.Len(), float32(StandingSpeed), "the brake stops it")
	assert.True(t, ExitRover(ctx, rover))
}

func TestDriverGetsOutWhereThereIsRoom(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	// Against the wall between rooms A and B, in room B
	wall := float32(6 * constants.TileSize)
	player := CreatePlayer(ctx, v(wall+280, 200))
	rover := CreateRover(ctx, v(wall+roverHalfTrack+constants.WallHalfThickness+4, 200))
	ctx.BodyIndex.Refresh()

	require.True(t, EnterRover(ctx, player, rover))
	require.True(t, ExitRover(ctx, rover))

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	assert.Greater(t, playerPhysics.Body.Position.X, wall+roverHalfTrack, "on the right, as the wall is on the left")
}

func TestRoverPicksUpSpeedAndCoasts(t *testing.T) {
	ctx, roverComponent, body, _ := drivenRover(t)

	roverComponent.Throttle = 1
	drive(ctx, 200)
	early := -body.LinearVelocity.Y
	assert.Greater(t, early, float32(0), "ahead is up the screen for a rover facing up")
	assert.Less(t, early, ctx.Tuning.Rover.Speed/2, "it takes time to get going")
	assert.Zero(t, body.LinearVelocity.X)

	drive(ctx, 20000)
	assert.InDelta(t, ctx.Tuning.Rover.Speed, -body.LinearVelocity.Y, 1e-3)

	// With no throttle the rover is not slowed by anything of its own
	roverComponent.Throttle = 0
	drive(ctx, 1000)
	assert.InDelta(t, ctx.Tuning.Rover.Speed, -body.LinearVelocity.Y, 1e-3)

	// Reverse is first a brake, and then slower than ahead
	roverComponent.Throttle = -1
	drive(ctx, 100)
	assert.Less(t, -body.LinearVelocity.Y, ctx.Tuning.Rover.Speed*0.6)
	drive(ctx, 20000)
	assert.InDelta(t, -ctx.Tuning.Rover.ReverseSpeed, -body.LinearVelocity.Y, 1e-3)
}

func TestRoverTurnsOnlyAsItRolls(t *testing.T) {
	ctx, roverComponent, body, _ := drivenRover(t)

	roverComponent.Steer = 1
	drive(ctx, 1000)
	assert.InDelta(t, ctx.Tuning.Rover.MaxSteering, roverComponent.Steering, 1e-5, "the tires turn no further than this")
	assert.Zero(t, body.Orient, "a rover that stands does not turn")

	roverComponent.Throttle = 1
	drive(ctx, 500)
	assert.Greater(t, body.Orient, float32(0), "clockwise, which is to the right going ahead")

	// In reverse the same tires turn it the other way
	ctx, roverComponent, body, _ = drivenRover(t)
	roverComponent.Steer, roverComponent.Throttle = 1, -1
	drive(ctx, 1000)
	assert.Less(t, body.Orient, float32(0))
}

func TestRoverSlidesOutOfAHardTurn(t *testing.T) {
	ctx, roverComponent, body, _ := drivenRover(t)

	roverComponent.Throttle = 1
	drive(ctx, 5000)

	across := func() float32 {
		return body.LinearVelocity.Dot(body.Rotation.Mul(v(1, 0)))
	}
	require.InDelta(t, 0, across(), 1e-6)

	// Turned right, it goes on to its left of where it now faces
	roverComponent.Steer = 1
	drive(ctx, 600)
	slide := across()
	assert.Less(t, slide, float32(-0.05))

	// The tires take the slide away once it is going straight again
	roverComponent.Steer = 0
	drive(ctx, 3000)
	assert.InDelta(t, 0, across(), 1e-3)
	assert.Less(t, -slide, ctx.Tuning.Rover.Speed)
}

// The rover is driven by the time it is told, so that it handles the same however long an
// update is: the game is updated as fast as the machine allows.
func TestRoverHandlesTheSameAtAnyUpdateRate(t *testing.T) {
	driven := func(elapsedMs int64) (orient, speed, tires float32) {
		ctx, roverComponent, body, _ := drivenRover(t)
		s := NewRoverSystem(ctx)

		roverComponent.Throttle = 1
		for elapsed := int64(0); elapsed < 800; elapsed += elapsedMs {
			s.Process(elapsedMs)
		}
		roverComponent.Steer = 1
		for elapsed := int64(0); elapsed < 80; elapsed += elapsedMs {
			s.Process(elapsedMs)
		}

		return body.Orient, body.LinearVelocity.Len(), roverComponent.Steering
	}

	orient, speed, tires := driven(8)
	require.NotZero(t, orient)

	for _, elapsedMs := range []int64{1, 2, 4, 16} {
		gotOrient, gotSpeed, gotTires := driven(elapsedMs)
		assert.InDelta(t, orient, gotOrient, float64(orient)/4, "updates of %dms", elapsedMs)
		assert.InDelta(t, speed, gotSpeed, 1e-3, "updates of %dms", elapsedMs)
		assert.InDelta(t, tires, gotTires, 1e-4, "updates of %dms", elapsedMs)
	}

	ctx, roverComponent, body, _ := drivenRover(t)
	roverComponent.Throttle, roverComponent.Steer = 1, 1
	NewRoverSystem(ctx).Process(0)
	assert.Zero(t, roverComponent.Steering, "an update of no time turns nothing")
	assert.Zero(t, body.LinearVelocity.Len())
}

func TestRoverTiresComeToRestStraight(t *testing.T) {
	ctx, roverComponent, _, _ := drivenRover(t)
	s := NewRoverSystem(ctx)

	roverComponent.Steering = ctx.Tuning.Rover.MaxSteering
	for range 200 {
		s.Process(3)
	}
	assert.Zero(t, roverComponent.Steering)

	s.Process(3)
	assert.Zero(t, roverComponent.Steering, "they do not turn back and forth about straight")

	roverComponent.Steering = -ctx.Tuning.Rover.MaxSteering
	for range 200 {
		s.Process(3)
	}
	assert.Zero(t, roverComponent.Steering)
}

func TestRoverCarriesItsDriverAndBrakesWithoutOne(t *testing.T) {
	ctx, roverComponent, body, playerPhysics := drivenRover(t)
	rover := ctx.RoverCollection.Entities()[0]

	body.Position = v(500, 300)
	body.SetOrient(stdmath.Pi / 2)
	playerPhysics.Body.LinearVelocity = v(1, 1)
	drive(ctx, constants.StepMs)
	assert.Equal(t, v(500, 300), playerPhysics.Body.Position)
	assert.InDelta(t, stdmath.Pi/2, playerPhysics.Body.Orient, 1e-6)
	assert.Zero(t, playerPhysics.Body.LinearVelocity.Len(), "the driver is at rest in the rover")

	// A driver who dies is no longer one, and what they asked of the rover goes with them
	roverComponent.Throttle = 1
	drive(ctx, 1000)
	require.Greater(t, body.LinearVelocity.Len(), float32(StandingSpeed))

	Damage(ctx, roverComponent.Driver, 1000)
	drive(ctx, 2000)
	_, ok := Driving(ctx, roverComponent.Driver)
	assert.False(t, ok)
	assert.False(t, playerPhysics.CollisionsDisabled, "the body falls out of it")
	assert.Less(t, body.LinearVelocity.Len(), float32(StandingSpeed), "a rover with nobody in it is braked")
	assert.Zero(t, roverComponent.Throttle)

	assert.True(t, EnterRover(ctx, createScientist(ctx, v(100, 300)), rover), "and can be driven by someone else")
}

func TestRoverIsWorkedAtFromBesideItAndFromInside(t *testing.T) {
	ctx, player := testWorld(t)
	rover := CreateRover(ctx, v(400, 400))

	_, ok := InteractableFor(ctx, player)
	assert.False(t, ok, "out of reach")

	// The reach is to the outside of the rover and not to its middle
	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	playerPhysics.Body.Position = v(400-roverHalfTrack-ctx.Tuning.Body.InteractionReach+2, 400)

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, Interactable{Kind: InteractableRover, Position: v(400, 400), Entity: rover}, target)
	assert.Equal(t, []Choice{{ActionEnterRover, true}, {ActionExitRover, false}, {ActionOpenDoor, false}, {ActionCloseDoor, false}, {ActionLoad, false}, {ActionUnload, false}}, Choices(ctx, entity.Entity{}, target))

	assert.False(t, Interact(ctx, player, target, ActionExitRover), "they are not in it")
	require.True(t, Interact(ctx, player, target, ActionEnterRover))
	assert.Equal(t, []Choice{{ActionEnterRover, false}, {ActionExitRover, true}, {ActionOpenDoor, false}, {ActionCloseDoor, false}, {ActionLoad, false}, {ActionUnload, false}}, Choices(ctx, entity.Entity{}, target), "the same actions in the same places")

	// The rover is in the reach of its driver wherever it has been driven
	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics.Body.Position = v(900, 900)
	rest(ctx, player)
	moved, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, v(900, 900), moved.Position)
	assert.True(t, moved.Same(target))
	assert.False(t, moved.Same(Interactable{}), "a doorway is not the rover")

	other := createScientist(ctx, v(100, 200))
	assert.False(t, Interact(ctx, other, moved, ActionExitRover), "nobody is put out of it by another")
	rest(ctx, player)
	assert.True(t, Interact(ctx, player, moved, ActionExitRover))

	assert.Equal(t, "Enter", ActionEnterRover.Label())
	assert.Equal(t, "Exit", ActionExitRover.Label())
}

// The collider is the hull, with its corners cut off, and the tires out on the axles.
func TestRoverColliderFollowsItsHullAndTires(t *testing.T) {
	ctx, _ := testWorld(t)
	rover := CreateRover(ctx, v(400, 400))
	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	ctx.BodyIndex.Refresh()

	touches := func(x, y float32) bool {
		scientist := NewScientistBody()
		scientist.Position = v(x, y)

		for _, fixture := range roverPhysics.Body.Fixtures {
			if _, ok := physics.NewContact(scientist.Fixtures[0], fixture); ok {
				return true
			}
		}

		return false
	}

	assert.Equal(t, v(400, 400), roverPhysics.Body.Position, "its middle is the middle of the hull")
	assert.True(t, touches(400, 400))
	assert.True(t, touches(400-roverHalfWidth-20, 400), "the side of the hull")
	assert.False(t, touches(400-roverHalfWidth-30, 400), "between the tires, clear of the hull")
	assert.True(t, touches(400-roverHalfTrack-20, 400-roverAxleOffset), "a front tire")
	assert.True(t, touches(400+roverHalfTrack+20, 400+roverAxleOffset), "a back tire")
	assert.False(t, touches(400-roverHalfTrack-30, 400-roverAxleOffset))

	// A scientist fits in the corner that a box around the hull would fill
	assert.False(t, touches(400-roverHalfWidth-5, 400-roverHalfLength-18))
	assert.True(t, touches(400, 400-roverHalfLength-18), "the nose")
}

// The room that the editor and the level ask of a map for a rover is the size of its collider.
func TestTheRoomAskedForARoverIsTheSizeOfItsBody(t *testing.T) {
	bound := newRoverBody().CoverBound()

	assert.InDelta(t, constants.RoverHalfWidth, bound.Max.X, 0.01)
	assert.InDelta(t, -constants.RoverHalfWidth, bound.Min.X, 0.01)
	assert.InDelta(t, constants.RoverHalfLength, bound.Max.Y, 0.01)
	assert.InDelta(t, -constants.RoverHalfLength, bound.Min.Y, 0.01)
}

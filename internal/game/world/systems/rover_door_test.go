package systems_test

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roverHalfLength is how far the hull of a rover reaches ahead and behind its middle.
const roverHalfLength = 121

const (
	// roverDoorCol is the column whose east edge is the wall between the garage, to its west,
	// and the surface. Rows roverDoorFirst to roverDoorLast of it are doors, five side by side.
	roverDoorCol   = 15
	roverDoorFirst = 10
	roverDoorLast  = 14
)

// roverDoorScene is a garage with a doorway of five doors in its east wall onto a surface, a
// switch paired with it, and the player at the wheel of a rover that faces east in front of it.
type roverDoorScene struct {
	*worldtest.Scene
	player entity.Entity
	rover  *world.RoverComponent
	body   *physics.Body
}

func newRoverDoorScene(t *testing.T) *roverDoorScene {
	t.Helper()

	tileMap := maps.NewTileMap(40, 40)
	for row := 8; row <= 16; row++ {
		for col := 5; col <= 25; col++ {
			tileMap.AddFloor(row, col)
		}

		kind := maps.EdgeWall
		if row >= roverDoorFirst && row <= roverDoorLast {
			kind = maps.EdgeDoor
		}
		tileMap.SetEdge(row, roverDoorCol, maps.EastEdge, kind)
	}

	scene := worldtest.NewScene(tileMap)

	// A rover is 3.8 tiles long and a driver reaches a switch from 72 units of its body, so one
	// switch cannot be reached from both sides of a doorway while the rover is clear of it
	require.NoError(t, scene.World.AddSwitch(maps.Tile{Row: roverDoorFirst, Col: roverDoorCol - 1}))
	require.NoError(t, scene.World.AddSwitch(maps.Tile{Row: roverDoorFirst, Col: roverDoorCol + 1}))

	player := world.CreatePlayer(scene.World, worldtest.V(0, 0))
	rover := world.CreateRover(scene.World, maps.TileCenter(12, 12))
	require.True(t, world.EnterRover(scene.World, player, rover))

	roverComponent, ok := scene.World.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics, ok := scene.World.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics.Body.SetOrient(stdmath.Pi / 2)

	return &roverDoorScene{Scene: scene, player: player, rover: roverComponent, body: roverPhysics.Body}
}

// doorX is where the doorway is across the map.
func doorX() float32 { return float32((roverDoorCol + 1) * constants.TileSize) }

// operate asks of the rover, from its seat.
func (s *roverDoorScene) operate(action world.Action) bool {
	target, ok := world.InteractableInReachOf(s.World, s.player)
	if !ok || target.Kind != world.InteractableRover {
		return false
	}

	// A scientist who has just worked at something rests before they work again
	if interaction, ok := s.World.InteractionComponentManager.GetComponent(s.player); ok {
		interaction.CooldownTimer = 0
	}

	return world.Interact(s.World, s.player, target, action)
}

// doorsOpen returns true if every door of the doorway is open.
func (s *roverDoorScene) doorsOpen() bool {
	open := true
	for _, door := range s.World.DoorCollection.Entities() {
		component, ok := s.World.PhysicsComponentManager.GetComponent(door)
		open = open && ok && component.CollisionsDisabled
	}

	return open
}

func (s *roverDoorScene) doorsShut() bool {
	for _, door := range s.World.DoorCollection.Entities() {
		if component, ok := s.World.PhysicsComponentManager.GetComponent(door); !ok || component.CollisionsDisabled {
			return false
		}
	}

	return true
}

func TestARoverDrivesThroughADoorwayOfFiveDoorsOpenedFromItsSeat(t *testing.T) {
	scene := newRoverDoorScene(t)
	require.Len(t, scene.World.DoorCollection.Entities(), 2*(roverDoorLast-roverDoorFirst+1))
	require.True(t, scene.doorsShut())

	// Its driver asks from the seat
	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(200)
	assert.True(t, scene.doorsOpen())

	// Through, until the whole of it is past the doors
	scene.rover.Throttle = 1
	for i := 0; i < 1000 && scene.body.Position.X < doorX()+roverHalfLength+8; i++ {
		scene.Run(constants.StepMs)
	}
	assert.Greater(t, scene.body.Position.X, doorX()+roverHalfLength, "it drove through")
	assert.InDelta(t, maps.TileCenter(12, 12).Y, scene.body.Position.Y, 10, "straight, without touching either jamb")
	assert.True(t, scene.doorsOpen(), "the doors stay open until they are shut")

	// Asked to shut from the switch beyond them, it shuts
	scene.rover.Throttle = 0
	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(200)
	assert.True(t, scene.doorsShut())
}

func TestAShutDoorwayStopsARoverAndIsNotOpenedByDrivingUpToIt(t *testing.T) {
	scene := newRoverDoorScene(t)

	scene.rover.Throttle = 1
	scene.Run(4000)
	assert.Less(t, scene.body.Position.X, doorX(), "it stopped at the shut doors")
	assert.True(t, scene.doorsShut(), "a rover does not open a door by driving up to it")
}

func TestADoorwayAskedToShutWaitsForTheRoverInIt(t *testing.T) {
	scene := newRoverDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.rover.Throttle = 1
	for scene.body.Position.X < doorX() {
		scene.Run(constants.StepMs)
	}

	// The middle of the rover is in the doorway
	scene.rover.Throttle = 0
	require.True(t, scene.operate(world.ActionCloseDoor))
	assert.False(t, scene.World.DoorHeld(maps.EdgeRef{Row: roverDoorFirst, Col: roverDoorCol, Edge: maps.EastEdge}))
	assert.True(t, scene.doorsOpen(), "it does not shut on the rover")

	scene.rover.Throttle = 1
	scene.Run(1500)
	assert.True(t, scene.doorsShut(), "it shut once the rover was clear")
	assert.Greater(t, scene.body.Position.X, doorX()+roverHalfLength)
}

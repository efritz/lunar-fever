package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bayDoorScene is the garage of the rover door tests, with its doorway made a rover door.
func bayDoorScene(t *testing.T) (*roverDoorScene, *world.RoverDoor) {
	t.Helper()

	scene := newRoverDoorScene(t)
	require.NoError(t, scene.World.AddRoverDoor(maps.Tile{Row: 12, Col: roverDoorCol}))

	door, ok := scene.World.RoverDoorOf(maps.EdgeRef{Row: roverDoorFirst, Col: roverDoorCol, Edge: maps.EastEdge})
	require.True(t, ok)

	return scene, door
}

func TestARoverDoorGoesThroughItsStatesFromItsSwitch(t *testing.T) {
	scene, door := bayDoorScene(t)
	opening, closing := scene.World.Tuning.RoverDoor.OpeningMs, scene.World.Tuning.RoverDoor.ClosingMs

	assert.Equal(t, world.RoverDoorShut, door.State)
	assert.True(t, scene.doorsShut())

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(constants.StepMs)
	assert.Equal(t, world.RoverDoorOpening, door.State)
	assert.True(t, scene.doorsShut(), "a door that is opening is solid")

	scene.Run(opening - 2*constants.StepMs)
	assert.Equal(t, world.RoverDoorOpening, door.State)

	scene.Run(3 * constants.StepMs)
	assert.Equal(t, world.RoverDoorOpen, door.State)
	assert.True(t, scene.doorsOpen())

	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(constants.StepMs)
	assert.Equal(t, world.RoverDoorClosing, door.State)
	assert.True(t, scene.doorsOpen(), "a door that is shutting can still be passed")

	scene.Run(closing + 2*constants.StepMs)
	assert.Equal(t, world.RoverDoorShut, door.State)
	assert.True(t, scene.doorsShut())
}

func TestARoverDoorAskedToOpenWhileItShutsOpensAtOnce(t *testing.T) {
	scene, door := bayDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(scene.World.Tuning.RoverDoor.OpeningMs + 2*constants.StepMs)
	require.Equal(t, world.RoverDoorOpen, door.State)

	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(2 * constants.StepMs)
	require.Equal(t, world.RoverDoorClosing, door.State)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(constants.StepMs)
	assert.Equal(t, world.RoverDoorOpen, door.State)
	assert.True(t, scene.doorsOpen())
}

func TestARoverDoesNotPassARoverDoorThatIsOnlyPartwayOpen(t *testing.T) {
	scene, door := bayDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.rover.Throttle = 1
	scene.Run(scene.World.Tuning.RoverDoor.OpeningMs / 2)
	assert.Equal(t, world.RoverDoorOpening, door.State)
	assert.Less(t, scene.body.Position.X, doorX(), "it waits at the doors while they open")

	for i := 0; i < 1000 && scene.body.Position.X < doorX()+roverHalfLength+8; i++ {
		scene.Run(constants.StepMs)
	}
	assert.Greater(t, scene.body.Position.X, doorX()+roverHalfLength, "it drove through once they were open")
}

func TestARoverDoorDoesNotShutOnTheRoverInIt(t *testing.T) {
	scene, door := bayDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.rover.Throttle = 1
	for scene.body.Position.X < doorX() {
		scene.Run(constants.StepMs)
	}

	scene.rover.Throttle = 0
	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(constants.StepMs)
	assert.Equal(t, world.RoverDoorOpen, door.State, "it waits while the rover is in it")

	scene.rover.Throttle = 1
	scene.Run(scene.World.Tuning.RoverDoor.ClosingMs*2 + 1500)
	assert.Equal(t, world.RoverDoorShut, door.State, "it shut once the rover was clear")
}

func TestARoverDoorIsOneDoorwayToTheRoomsAndTheMesh(t *testing.T) {
	plain := newRoverDoorScene(t)
	scene, door := bayDoorScene(t)

	doorNodes := func(w *world.World) (count int) {
		for _, node := range w.Base.NavigationGraph.Nodes {
			if node.Door {
				count++
			}
		}

		return count
	}

	assert.Equal(t, doorNodes(plain.World), doorNodes(scene.World))
	assert.Len(t, scene.World.Rooms.Portals(), len(plain.World.Rooms.Portals()))
	assert.Len(t, door.Doors, roverDoorLast-roverDoorFirst+1, "all five doors are the one rover door")

	first := maps.EdgeRef{Row: roverDoorFirst, Col: roverDoorCol, Edge: maps.EastEdge}
	middle, ok := scene.World.DoorwayCenter(first)
	require.True(t, ok)
	want, _ := plain.World.DoorwayCenter(first)
	assert.Equal(t, want, middle)

	for _, edge := range door.Doors {
		found, ok := scene.World.RoverDoorOf(edge)
		assert.True(t, ok)
		assert.Same(t, door, found)
	}
}

func TestNpcsPlanThroughARoverDoorOnlyOnceItIsOpen(t *testing.T) {
	scene, door := bayDoorScene(t)
	assert.True(t, scene.World.AnyDoorLocked(), "shut")

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(constants.StepMs)
	require.Equal(t, world.RoverDoorOpening, door.State)
	assert.True(t, scene.World.AnyDoorLocked(), "not while it opens, though it has been asked to")

	scene.Run(scene.World.Tuning.RoverDoor.OpeningMs + 2*constants.StepMs)
	require.Equal(t, world.RoverDoorOpen, door.State)
	assert.False(t, scene.World.AnyDoorLocked())

	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(constants.StepMs)
	assert.True(t, scene.World.AnyDoorLocked(), "not once it is shutting")
}

func TestABreachOfARoverDoorLeavesItsSwitchWorkingNothing(t *testing.T) {
	scene, door := bayDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(scene.World.Tuning.RoverDoor.OpeningMs + 2*constants.StepMs)
	require.Equal(t, world.RoverDoorOpen, door.State)

	require.True(t, world.Breach(scene.World, 12, roverDoorCol, maps.EastEdge))
	assert.Equal(t, world.RoverDoorDestroyed, door.State)

	left := maps.EdgeRef{Row: roverDoorFirst, Col: roverDoorCol, Edge: maps.EastEdge}
	assert.False(t, world.SetDoorHeld(scene.World, left, true), "what is left of it is no door of a switch")
	assert.False(t, world.SetDoorHeld(scene.World, left, false))
	assert.False(t, scene.operate(world.ActionOpenDoor), "the switch offers nothing")
	assert.False(t, scene.operate(world.ActionCloseDoor))

	scene.Run(2000)
	assert.Equal(t, world.RoverDoorDestroyed, door.State)
	assert.False(t, scene.World.DoorHeld(left))
}

func TestARoverDoorLockedWhileOpenShutsOnceClear(t *testing.T) {
	scene, door := bayDoorScene(t)

	require.True(t, scene.operate(world.ActionOpenDoor))
	scene.Run(scene.World.Tuning.RoverDoor.OpeningMs + 2*constants.StepMs)
	require.Equal(t, world.RoverDoorOpen, door.State)

	first := maps.EdgeRef{Row: roverDoorFirst, Col: roverDoorCol, Edge: maps.EastEdge}
	require.True(t, world.SetDoorLocked(scene.World, first, true))
	require.True(t, scene.operate(world.ActionCloseDoor))
	scene.Run(scene.World.Tuning.RoverDoor.ClosingMs + 2*constants.StepMs + constants.StepMs)
	assert.Equal(t, world.RoverDoorShut, door.State)

	assert.False(t, world.SetDoorHeld(scene.World, first, true), "a lock keeps it from opening")
}

func TestARoverDoorIsPlacedOnlyBesideADoorOfADoorwayThatIsNoOthers(t *testing.T) {
	scene := worldtest.NewTestMapScene()

	assert.Error(t, scene.World.AddRoverDoor(maps.Tile{Row: 0, Col: 0}), "not floor")
	assert.Error(t, scene.World.AddRoverDoor(maps.Tile{Row: 3, Col: 2}), "no door on its edges")

	require.NoError(t, scene.World.AddRoverDoor(maps.Tile{Row: 3, Col: 5}))
	assert.Error(t, scene.World.AddRoverDoor(maps.Tile{Row: 3, Col: 6}), "its doorway is one already")
	assert.Len(t, scene.World.RoverDoors(), 1)
}

package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// routeDoor is the doorway between rooms A and B of the test map, which has a switch
	// beside it, and routeSwitch the switch.
	routeDoor   = maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}
	routeSwitch = maps.Tile{Row: 3, Col: 4}

	// routeAround are the doorways of the other way from room A to room B, through room C.
	routeAround = []maps.EdgeRef{{Row: 5, Col: 2, Edge: maps.SouthEdge}, {Row: 5, Col: 8, Edge: maps.SouthEdge}}
)

// routeScene is the test map with a switch beside the doorway between rooms A and B, and an npc
// in room A.
func routeScene(t *testing.T) (*worldtest.Scene, *worldtest.Actor) {
	t.Helper()

	scene := worldtest.NewTestMapScene()
	require.NoError(t, scene.World.AddSwitch(routeSwitch))
	require.False(t, scene.World.DoorHeld(routeDoor))

	return scene, scene.AddNpc(maps.TileCenter(3, 2))
}

// trace runs the scene for a time and returns the nearest the npc came to the middle of the
// doorway between A and B, and the lowest it went (the largest y), which is in room C if it
// took the way round.
func trace(scene *worldtest.Scene, actor *worldtest.Actor, ms int64) (nearest, lowest float32) {
	center, _ := scene.World.DoorwayCenter(routeDoor)
	nearest = 1e9

	scene.Run(ms, func() {
		position := actor.Body().Position
		nearest = min(nearest, position.Sub(center).Len())
		lowest = max(lowest, position.Y)
	})

	return nearest, lowest
}

func TestAnNpcGoesRoundADoorwayWithASwitchThatIsShut(t *testing.T) {
	scene, actor := routeScene(t)
	npc.SendTo(scene.World, maps.TileCenter(3, 9))

	// A shut doorway that is nobody's lock is still in the locks of the plan
	assert.True(t, scene.World.AnyDoorLocked())

	nearest, lowest := trace(scene, actor, 40000)

	assert.False(t, scene.World.DoorHeld(routeDoor))
	assert.Greater(t, lowest, float32(8*64), "it went down into room C")
	assert.Less(t, actor.Body().Position.Sub(maps.TileCenter(3, 9)).Len(), float32(3*64), "and came up in room B")
	assert.Greater(t, nearest, float32(64), "and never walked up to the doorway to wait at it")
}

func TestAnNpcStaysWhereItIsWhenTheOnlyWayIsADoorwayWithASwitchThatIsShut(t *testing.T) {
	scene, actor := routeScene(t)
	for _, edge := range routeAround {
		require.True(t, world.SetDoorLocked(scene.World, edge, true))
	}

	start := actor.Body().Position
	npc.SendTo(scene.World, maps.TileCenter(3, 9))

	nearest, _ := trace(scene, actor, 8000)

	assert.Nil(t, actor.Path.Target, "it gave up")
	assert.Less(t, actor.Body().Position.Sub(start).Len(), float32(64), "and did not walk off")
	assert.Greater(t, nearest, float32(2*64), "or up to the doorway")
}

func TestAnNpcGoesThroughADoorwayWithASwitchOnceItIsOpened(t *testing.T) {
	scene, actor := routeScene(t)
	for _, edge := range routeAround {
		require.True(t, world.SetDoorLocked(scene.World, edge, true))
	}

	npc.SendTo(scene.World, maps.TileCenter(3, 9))
	scene.Run(1000)
	require.Nil(t, actor.Path.Target)

	require.True(t, world.SetDoorHeld(scene.World, routeDoor, true))
	assert.True(t, scene.World.AnyDoorLocked(), "the other doorways are still locked")

	npc.SendTo(scene.World, maps.TileCenter(3, 9))
	scene.Run(20000)

	assert.Less(t, actor.Body().Position.Sub(maps.TileCenter(3, 9)).Len(), float32(3*64), "it went through")
}

func TestAnNpcPlansThroughADoorwayWithASwitchAsSoonAsItIsOpenedAndRoundItOnceShut(t *testing.T) {
	scene, actor := routeScene(t)
	npc.SendTo(scene.World, maps.TileCenter(3, 9))

	require.True(t, world.SetDoorHeld(scene.World, routeDoor, true))
	assert.False(t, scene.World.AnyDoorLocked())

	nearest, lowest := trace(scene, actor, 20000)
	assert.Less(t, nearest, float32(64), "it walked through the doorway that is open")
	assert.Less(t, lowest, float32(6*64), "and not round")

	require.True(t, world.SetDoorHeld(scene.World, routeDoor, false))
	assert.True(t, scene.World.AnyDoorLocked())
}

package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// walker adds an npc to a scene at a tile, sent to another, that may enter the rooms it is
// let into.
func walker(s *worldtest.Scene, fromRow, fromCol, toRow, toCol int, canEnter func(rooms.ID) bool) (*physics.Body, *npc.PathfindingComponent) {
	actor := s.AddNpc(maps.TileCenter(fromRow, fromCol))

	target := maps.TileCenter(toRow, toCol)
	actor.Path.Target = &target
	actor.Path.CanEnter = canEnter

	return actor.Body(), actor.Path
}

// roomsVisited runs a scene and returns the rooms that a body was in along the way.
func roomsVisited(s *worldtest.Scene, body *physics.Body, ms int64) map[rooms.ID]bool {
	visited := map[rooms.ID]bool{}
	s.Run(ms, func() {
		visited[s.World.Rooms.AtPoint(body.Position)] = true
	})

	return visited
}

func TestAnNpcGoesRoundARoomItMayNotEnter(t *testing.T) {
	const roomA, roomC, roomB = rooms.ID(1), rooms.ID(3), rooms.ID(4)

	// From the corridor under room B to room A: the short way is up through B.
	free := worldtest.NewTestMapScene()
	body, _ := walker(free, 7, 8, 4, 4, nil)
	visited := roomsVisited(free, body, 30000)
	require.True(t, visited[roomB], "the short way")
	require.Equal(t, roomA, free.World.Rooms.AtPoint(body.Position))

	barred := worldtest.NewTestMapScene()
	body, path := walker(barred, 7, 8, 4, 4, func(id rooms.ID) bool { return id != roomB })
	visited = roomsVisited(barred, body, 60000)

	assert.False(t, visited[roomB])
	assert.True(t, visited[roomC])
	assert.Equal(t, roomA, barred.World.Rooms.AtPoint(body.Position), "by the other corridor")
	assert.Nil(t, path.Target, "it has arrived")
}

func TestAnNpcGivesUpATargetInARoomItMayNotEnter(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	body, path := walker(scene, 1, 1, 1, 10, func(id rooms.ID) bool { return id == 1 })
	start := body.Position

	scene.Run(2000)

	assert.Equal(t, rooms.ID(1), scene.World.Rooms.AtPoint(body.Position))
	assert.Less(t, body.Position.Sub(start).Len(), float32(6*64))
	assert.Nil(t, path.Target, "it has given up")
}

func TestAnNpcMayLeaveARoomItMayNotEnter(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	body, _ := walker(scene, 1, 10, 4, 2, func(id rooms.ID) bool { return id != 4 })

	scene.Run(30000)

	assert.Equal(t, rooms.ID(1), scene.World.Rooms.AtPoint(body.Position))
}

func TestAnNpcGoesRoundALockedDoor(t *testing.T) {
	const roomA, roomC, roomB = rooms.ID(1), rooms.ID(3), rooms.ID(4)
	doorAB := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}

	// From room A to room B: the short way is the door between them.
	free := worldtest.NewTestMapScene()
	body, _ := walker(free, 3, 3, 3, 8, nil)
	visited := roomsVisited(free, body, 30000)
	require.False(t, visited[roomC], "the short way")
	require.Equal(t, roomB, free.World.Rooms.AtPoint(body.Position))

	locked := worldtest.NewTestMapScene()
	require.True(t, world.SetDoorLocked(locked.World, doorAB, true))
	body, path := walker(locked, 3, 3, 3, 8, nil)
	visited = roomsVisited(locked, body, 90000)
	assert.True(t, visited[roomC], "by the corridors and the room below")
	assert.Equal(t, roomB, locked.World.Rooms.AtPoint(body.Position))
	assert.Nil(t, path.Target, "it has arrived")

	// Unlocked again, it is the short way once more
	require.True(t, world.SetDoorLocked(locked.World, doorAB, false))
	target := maps.TileCenter(3, 3)
	path.Target = &target
	visited = roomsVisited(locked, body, 30000)
	assert.False(t, visited[roomC])
	assert.Equal(t, roomA, locked.World.Rooms.AtPoint(body.Position))
}

func TestAnNpcGivesUpATargetBehindLockedDoors(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	require.True(t, world.SetDoorLocked(scene.World, maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, true))
	require.True(t, world.SetDoorLocked(scene.World, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, true))

	body, path := walker(scene, 3, 3, 3, 8, nil)
	start := body.Position
	scene.Run(2000)

	assert.Nil(t, path.Target, "it has given up")
	assert.Less(t, body.Position.Sub(start).Len(), float32(64))
}

// A room shut to an npc that is already on its way through it is not walked into: the way
// it holds is asked about on every update, and not only when it is searched for.
func TestAnNpcTurnsFromARoomThatIsShutToItOnTheWay(t *testing.T) {
	const roomA, roomB = rooms.ID(1), rooms.ID(4)

	// From the corridor under room B to room A, which is up through B until B is shut.
	scene := worldtest.NewTestMapScene()
	shut := false
	body, path := walker(scene, 7, 8, 4, 4, func(id rooms.ID) bool { return !shut || id != roomB })

	// It sets off toward room B, and the room is shut before it is there
	scene.Run(400, func() {})
	require.NotEqual(t, roomB, scene.World.Rooms.AtPoint(body.Position), "not there yet")
	require.NotEmpty(t, path.Waypoints)
	shut = true

	visited := roomsVisited(scene, body, 60000)
	assert.False(t, visited[roomB])
	assert.Equal(t, roomA, scene.World.Rooms.AtPoint(body.Position), "by the other corridor")
}

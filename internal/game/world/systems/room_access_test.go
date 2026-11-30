package systems

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// walker adds an npc to a scene at a tile, sent to another, that may enter the rooms it is
// let into.
func (s *testMapScene) walker(fromRow, fromCol, toRow, toCol int, canEnter func(rooms.ID) bool) (*physics.Body, *npc.PathfindingComponent) {
	entity := npc.Create(s.ctx, npc.Spawn{Position: maps.TileCenter(fromRow, fromCol)})
	component, _ := s.ctx.PhysicsComponentManager.GetComponent(entity)
	path, _ := npc.NewComponents(s.ctx).GetComponent(entity)

	target := maps.TileCenter(toRow, toCol)
	path.Target = &target
	path.CanEnter = canEnter

	return component.Body, path
}

// visited runs a scene and returns the rooms that a body was in along the way.
func (s *testMapScene) visited(body *physics.Body, ms int64) map[rooms.ID]bool {
	visited := map[rooms.ID]bool{}
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.systems.Process(constants.StepMs)
		visited[s.ctx.Rooms.AtPoint(body.Position)] = true
	}

	return visited
}

func TestAnNpcGoesRoundARoomItMayNotEnter(t *testing.T) {
	const roomA, roomC, roomB = rooms.ID(1), rooms.ID(3), rooms.ID(4)

	// From the corridor under room B to room A: the short way is up through B.
	free := newTestMapScene()
	body, _ := free.walker(7, 8, 4, 4, nil)
	visited := free.visited(body, 30000)
	require.True(t, visited[roomB], "the short way")
	require.Equal(t, roomA, free.ctx.Rooms.AtPoint(body.Position))

	barred := newTestMapScene()
	body, path := barred.walker(7, 8, 4, 4, func(id rooms.ID) bool { return id != roomB })
	visited = barred.visited(body, 60000)

	assert.False(t, visited[roomB])
	assert.True(t, visited[roomC])
	assert.Equal(t, roomA, barred.ctx.Rooms.AtPoint(body.Position), "by the other corridor")
	assert.Nil(t, path.Target, "it has arrived")
}

func TestAnNpcGivesUpATargetInARoomItMayNotEnter(t *testing.T) {
	scene := newTestMapScene()
	body, path := scene.walker(1, 1, 1, 10, func(id rooms.ID) bool { return id == 1 })
	start := body.Position

	scene.run(2000)

	assert.Equal(t, rooms.ID(1), scene.ctx.Rooms.AtPoint(body.Position))
	assert.Less(t, body.Position.Sub(start).Len(), float32(6*64))
	assert.Nil(t, path.Target, "it has given up")
}

func TestAnNpcMayLeaveARoomItMayNotEnter(t *testing.T) {
	scene := newTestMapScene()
	body, _ := scene.walker(1, 10, 4, 2, func(id rooms.ID) bool { return id != 4 })

	scene.run(30000)

	assert.Equal(t, rooms.ID(1), scene.ctx.Rooms.AtPoint(body.Position))
}

func TestAnNpcGoesRoundALockedDoor(t *testing.T) {
	const roomA, roomC, roomB = rooms.ID(1), rooms.ID(3), rooms.ID(4)
	doorAB := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}

	// From room A to room B: the short way is the door between them.
	free := newTestMapScene()
	body, _ := free.walker(3, 3, 3, 8, nil)
	visited := free.visited(body, 30000)
	require.False(t, visited[roomC], "the short way")
	require.Equal(t, roomB, free.ctx.Rooms.AtPoint(body.Position))

	locked := newTestMapScene()
	require.True(t, world.SetDoorLocked(locked.ctx, doorAB, true))
	body, path := locked.walker(3, 3, 3, 8, nil)
	visited = locked.visited(body, 90000)
	assert.True(t, visited[roomC], "by the corridors and the room below")
	assert.Equal(t, roomB, locked.ctx.Rooms.AtPoint(body.Position))
	assert.Nil(t, path.Target, "it has arrived")

	// Unlocked again, it is the short way once more
	require.True(t, world.SetDoorLocked(locked.ctx, doorAB, false))
	target := maps.TileCenter(3, 3)
	path.Target = &target
	visited = locked.visited(body, 30000)
	assert.False(t, visited[roomC])
	assert.Equal(t, roomA, locked.ctx.Rooms.AtPoint(body.Position))
}

func TestAnNpcGivesUpATargetBehindLockedDoors(t *testing.T) {
	scene := newTestMapScene()
	require.True(t, world.SetDoorLocked(scene.ctx, maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, true))
	require.True(t, world.SetDoorLocked(scene.ctx, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, true))

	body, path := scene.walker(3, 3, 3, 8, nil)
	start := body.Position
	scene.run(2000)

	assert.Nil(t, path.Target, "it has given up")
	assert.Less(t, body.Position.Sub(start).Len(), float32(64))
}

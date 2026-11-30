package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// walker adds an npc to a scene at a tile, sent to another, that may enter the rooms it is
// let into.
func (s *decompressionScene) walker(fromRow, fromCol, toRow, toCol int, canEnter func(rooms.ID) bool) (*physics.Body, *PathfindingComponent) {
	entity := CreateScientist(s.ctx, NpcSpawn{Position: maps.TileCenter(fromRow, fromCol)})
	component, _ := s.ctx.PhysicsComponentManager.GetComponent(entity)
	path, _ := s.ctx.PathfindingComponentManager.GetComponent(entity)

	target := maps.TileCenter(toRow, toCol)
	path.Target = &target
	path.CanEnter = canEnter

	return component.Body, path
}

// visited runs a scene and returns the rooms that a body was in along the way.
func (s *decompressionScene) visited(body *physics.Body, ms int64) map[rooms.ID]bool {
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
	free := newDecompressionScene()
	body, _ := free.walker(7, 8, 4, 4, nil)
	visited := free.visited(body, 30000)
	require.True(t, visited[roomB], "the short way")
	require.Equal(t, roomA, free.ctx.Rooms.AtPoint(body.Position))

	barred := newDecompressionScene()
	body, path := barred.walker(7, 8, 4, 4, func(id rooms.ID) bool { return id != roomB })
	visited = barred.visited(body, 60000)

	assert.False(t, visited[roomB])
	assert.True(t, visited[roomC])
	assert.Equal(t, roomA, barred.ctx.Rooms.AtPoint(body.Position), "by the other corridor")
	assert.Nil(t, path.Target, "it has arrived")
}

func TestAnNpcGivesUpATargetInARoomItMayNotEnter(t *testing.T) {
	scene := newDecompressionScene()
	body, path := scene.walker(1, 1, 1, 10, func(id rooms.ID) bool { return id == 1 })
	start := body.Position

	scene.run(2000)

	assert.Equal(t, rooms.ID(1), scene.ctx.Rooms.AtPoint(body.Position))
	assert.Less(t, body.Position.Sub(start).Len(), float32(6*64))
	assert.Nil(t, path.Target, "it has given up")
}

func TestAnNpcMayLeaveARoomItMayNotEnter(t *testing.T) {
	scene := newDecompressionScene()
	body, _ := scene.walker(1, 10, 4, 2, func(id rooms.ID) bool { return id != 4 })

	scene.run(30000)

	assert.Equal(t, rooms.ID(1), scene.ctx.Rooms.AtPoint(body.Position))
}

func TestTheRoomsOfNodesFollowABreach(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	check := func() {
		require.Len(t, ctx.nodeRooms, len(ctx.Base.NavigationGraph.Nodes))
		for i, node := range ctx.Base.NavigationGraph.Nodes {
			if node.Door {
				assert.Equal(t, rooms.Outside, ctx.nodeRooms[i])
			} else {
				assert.NotEqual(t, rooms.Outside, ctx.nodeRooms[i], "triangle %d at %v", i, node.Center)
			}
		}
	}

	check()
	require.True(t, Breach(ctx, 1, 5, maps.EastEdge))
	check()
}

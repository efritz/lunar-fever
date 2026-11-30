package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// doorAB is the door between rooms A and B of the test map, whose doorway is centered on
// (384, 224).
var doorAB = maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}

// doorBodies returns the physics components of the bodies of the door on an edge.
func doorBodies(t *testing.T, ctx *World, edge maps.EdgeRef) []*physics.PhysicsComponent {
	t.Helper()

	var components []*physics.PhysicsComponent
	for _, entity := range ctx.edgeBodies[edge] {
		component, ok := ctx.PhysicsComponentManager.GetComponent(entity)
		require.True(t, ok)
		components = append(components, component)
	}
	require.NotEmpty(t, components)

	return components
}

func assertDoorOpen(t *testing.T, ctx *World, edge maps.EdgeRef, open bool, msgAndArgs ...any) {
	t.Helper()

	for _, component := range doorBodies(t, ctx, edge) {
		assert.Equal(t, open, component.CollisionsDisabled, msgAndArgs...)
	}
}

func TestALockedDoorOpensForNobody(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	opener := NewDoorOpenerSystem(ctx)

	player := CreatePlayer(ctx, maps.TileCenter(3, 5))
	body, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, true, "a door opens for a scientist beside it")

	require.True(t, SetDoorLocked(ctx, doorAB, true))
	assert.True(t, ctx.DoorLocked(doorAB))
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, false, "a locked door shuts on nobody in it")

	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, false, "and stays shut")

	require.True(t, SetDoorLocked(ctx, doorAB, false))
	assert.False(t, ctx.DoorLocked(doorAB))
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, true)

	// One locked on a scientist standing in it waits for them to leave
	body.Body.Position = v(384, 224)
	opener.Process(8)
	require.True(t, SetDoorLocked(ctx, doorAB, true))
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, true, "it does not shut on a scientist")

	body.Body.Position = maps.TileCenter(3, 5)
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, false)

	body.Body.Position = v(384, 224)
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, false, "and does not open again for one pushed up against it")
}

func TestLockingADoorLocksItsNodeOfTheMesh(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	assert.False(t, ctx.AnyDoorLocked())
	assert.False(t, SetDoorLocked(ctx, maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}, true), "a wall is not a door")
	assert.False(t, SetDoorLocked(ctx, maps.EdgeRef{Row: 3, Col: 3, Edge: maps.EastEdge}, true), "nor is nothing")
	assert.False(t, ctx.AnyDoorLocked())

	require.True(t, SetDoorLocked(ctx, doorAB, true))
	assert.True(t, ctx.AnyDoorLocked())

	var locked []int
	for id, node := range ctx.Base.NavigationGraph.Nodes {
		if ctx.NodeLocked(id) {
			locked = append(locked, id)
			assert.True(t, node.Door)
			mathtest.AssertVectorNear(t, v(384, 224), node.Center, 1)
		}
	}
	assert.Len(t, locked, 1, "one doorway")

	require.True(t, SetDoorLocked(ctx, doorAB, false))
	assert.False(t, ctx.AnyDoorLocked())
	assert.False(t, ctx.NodeLocked(locked[0]))
}

func TestABreachKeepsTheLocksOfTheDoorsThatAreLeft(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	corridorDoor := maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}

	require.True(t, SetDoorLocked(ctx, doorAB, true))
	require.True(t, SetDoorLocked(ctx, corridorDoor, true))

	// The mesh is built again, and its nodes numbered afresh
	require.True(t, Breach(ctx, doorAB.Row, doorAB.Col, doorAB.Edge))
	assert.False(t, ctx.DoorLocked(doorAB), "the door is gone")

	var centers int
	for id, node := range ctx.Base.NavigationGraph.Nodes {
		if ctx.NodeLocked(id) {
			centers++
			mathtest.AssertVectorNear(t, v(8*64+32, 6*64), node.Center, 1)
		}
	}
	assert.Equal(t, 1, centers)

	require.True(t, Breach(ctx, corridorDoor.Row, corridorDoor.Col, corridorDoor.Edge))
	assert.False(t, ctx.AnyDoorLocked())
}

// Doors side by side are one doorway: one node of the mesh, locked and unlocked as one.
func TestDoorsSideBySideLockTogether(t *testing.T) {
	tileMap := maps.NewTileMap(6, 6)
	for row := 1; row <= 4; row++ {
		for col := 1; col <= 4; col++ {
			tileMap.AddFloor(row, col)
		}
	}
	for col := 1; col <= 4; col++ {
		tileMap.SetEdge(2, col, maps.SouthEdge, maps.EdgeWall)
	}
	left := maps.EdgeRef{Row: 2, Col: 2, Edge: maps.SouthEdge}
	right := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.SouthEdge}
	tileMap.SetEdge(left.Row, left.Col, left.Edge, maps.EdgeDoor)
	tileMap.SetEdge(right.Row, right.Col, right.Edge, maps.EdgeDoor)

	ctx := New(tileMap, navmesh.Construct(tileMap))
	CreateMapBodies(ctx)

	center, ok := ctx.DoorwayCenter(right)
	require.True(t, ok)
	assert.Equal(t, v(3*64, 3*64), center, "the middle of both doors")

	_, ok = ctx.DoorwayCenter(maps.EdgeRef{Row: 2, Col: 1, Edge: maps.SouthEdge})
	assert.False(t, ok, "a wall has no doorway")

	require.True(t, SetDoorLocked(ctx, right, true))
	assert.True(t, ctx.DoorLocked(left))
	assert.True(t, ctx.DoorLocked(right))

	require.True(t, SetDoorLocked(ctx, left, false))
	assert.False(t, ctx.DoorLocked(right))
	assert.False(t, ctx.AnyDoorLocked())
}

func TestADoorShutsBesideAFallenScientist(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	system.Init(NewHealthSystem(ctx))
	opener := NewDoorOpenerSystem(ctx)

	// One who falls beside the door, near enough to have opened it
	beside := CreatePlayer(ctx, v(346, 224))
	body, ok := ctx.PhysicsComponentManager.GetComponent(beside)
	require.True(t, ok)

	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, true, "a door opens for a scientist beside it")

	Damage(ctx, beside, 100)
	require.True(t, ctx.Fallen(beside))
	for _, door := range doorBodies(t, ctx, doorAB) {
		require.False(t, door.Body.CoverBound().Intersects(body.Body.CoverBound()), "the body lies clear of the door")
		require.Less(t, door.Body.Position.Sub(body.Body.Position).Len(), float32(doorOpeningDistance), "and near enough to have opened it")
	}

	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, false, "a fallen scientist beside a door does not hold it open")

}

func TestADoorDoesNotShutOnAFallenScientist(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	system.Init(NewHealthSystem(ctx))
	opener := NewDoorOpenerSystem(ctx)

	within := CreatePlayer(ctx, v(384, 224))
	opener.Process(8)
	assertDoorOpen(t, ctx, doorAB, true)

	Damage(ctx, within, 100)
	require.True(t, ctx.Fallen(within))
	for range 3 {
		opener.Process(8)
		assertDoorOpen(t, ctx, doorAB, true, "a door does not shut on a body lying in it")
	}
}

package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAirLockWorld(tileMap *maps.TileMap) *World {
	ctx := New(tileMap, navmesh.Construct(tileMap))
	CreateMapBodies(ctx)

	return ctx
}

var (
	doorIn  = maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
	doorOut = maps.EdgeRef{Row: 2, Col: 5, Edge: maps.EastEdge}
)

func TestAnAirLockIsTheRoomBetweenTwoDoorways(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())

	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.Len(t, ctx.AirLocks(), 1)

	lock := ctx.AirLocks()[0]
	assert.Equal(t, ctx.Rooms.At(2, 4), lock.Room)
	assert.Equal(t, [2][]maps.EdgeRef{{doorIn}, {doorOut}}, lock.Doorways)

	found, doorway, ok := ctx.AirLockOf(doorOut)
	assert.True(t, ok)
	assert.Same(t, lock, found)
	assert.Equal(t, 1, doorway)

	_, _, ok = ctx.AirLockOf(maps.EdgeRef{Row: 1, Col: 3, Edge: maps.EastEdge})
	assert.False(t, ok, "a wall is no door of an air lock")
}

func TestADoorHeldOpenCountsAsOpenToTheRules(t *testing.T) {
	ctx := newOperatedAirLock(t)
	assert.True(t, ctx.MayOpen(doorOut, entity.Entity{}))

	require.True(t, SetDoorHeld(ctx, doorIn, true))
	assert.False(t, ctx.MayOpen(doorOut, entity.Entity{}), "held is open, before the opener has run")

	// A doorway that was locked after it was asked is not going to open
	require.True(t, SetDoorLocked(ctx, doorIn, true))
	assert.True(t, ctx.MayOpen(doorOut, entity.Entity{}))
}

func TestAnAirLockThatIsNotBetweenTwoDoorwaysIsAProblem(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())

	// A room with one doorway, and a tile that is not floor.
	assert.ErrorAs(t, ctx.AddAirLock(maps.Tile{Row: 2, Col: 1}), &AirLockProblem{})
	assert.ErrorAs(t, ctx.AddAirLock(maps.Tile{Row: 0, Col: 0}), &AirLockProblem{})
	assert.Empty(t, ctx.AirLocks())

	// A room that is one already.
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	assert.ErrorAs(t, ctx.AddAirLock(maps.Tile{Row: 2, Col: 5}), &AirLockProblem{})
	assert.Len(t, ctx.AirLocks(), 1)

	// Three doorways are not two.
	tileMap := maps.NewAirLockTestMap()
	tileMap.AddFloor(1, 4)
	tileMap.SetEdge(1, 4, maps.SouthEdge, maps.EdgeDoor)
	three := newAirLockWorld(tileMap)
	assert.EqualError(t, three.AddAirLock(maps.Tile{Row: 2, Col: 5}), "the air lock at row 2 and column 5 is not one: its room has 3 doorways and an air lock has two")
}

func TestDoorsSideBySideAreOneDoorway(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	tileMap.AddFloor(1, 4)
	tileMap.AddFloor(1, 5)
	tileMap.SetEdge(1, 3, maps.EastEdge, maps.EdgeDoor)
	tileMap.SetEdge(1, 5, maps.EastEdge, maps.EdgeDoor)
	ctx := newAirLockWorld(tileMap)

	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	lock := ctx.AirLocks()[0]
	assert.Len(t, lock.Doorways[0], 2)
	assert.Len(t, lock.Doorways[1], 2)
}

func TestAChamberThatLosesADoorIsNoAirLock(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	assert.Empty(t, ctx.AirLocks(), "the chamber is one room with room A now, and has one doorway")

	_, _, ok := ctx.AirLockOf(doorOut)
	assert.False(t, ok)
}

func TestTheDoorsOfAnAirLockAreOperated(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	assert.False(t, ctx.doorOnComponent(t, doorIn).Operated, "a door is not operated before it is a door of an air lock")

	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	assert.True(t, ctx.doorOnComponent(t, doorIn).Operated)
	assert.True(t, ctx.doorOnComponent(t, doorOut).Operated)
}

func TestADoorwayThatStopsBeingAnAirLocksIsOperatedOnlyByASwitch(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.NoError(t, ctx.AddSwitch(maps.Tile{Row: 1, Col: 6}))
	require.True(t, SetDoorHeld(ctx, doorOut, true))

	// A chamber that has lost its inner door is no air lock, and the doorway out is left with
	// its switch
	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	require.Empty(t, ctx.AirLocks())
	assert.True(t, ctx.doorOnComponent(t, doorOut).Operated)
	assert.True(t, ctx.DoorHeld(doorOut))
}

func TestADoorwayThatLosesItsAirLockAndHasNoSwitchIsNotHeld(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.True(t, SetDoorHeld(ctx, doorOut, true))

	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	assert.False(t, ctx.doorOnComponent(t, doorOut).Operated)
	assert.False(t, ctx.DoorHeld(doorOut), "nothing asked for it now that it is no air lock's, and it is shut by the opener")
}

func TestADoorwayNodeOfAnAirLockIsFoundByItsNode(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	_, found := ctx.AirLockDoorwayAt(0)
	assert.False(t, found, "no air lock yet")

	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	var doorways []maps.EdgeRef
	for node, graphNode := range ctx.Base.NavigationGraph.Nodes {
		if edge, ok := ctx.AirLockDoorwayAt(node); ok {
			assert.True(t, graphNode.Door)
			doorways = append(doorways, edge)
		}
	}
	assert.ElementsMatch(t, []maps.EdgeRef{doorIn, doorOut}, doorways)
}

func TestAChamberThatMergesWithARoomOfItsOwnIsNoAirLock(t *testing.T) {
	// A closet beside the chamber, with a door of its own, is a third doorway once the wall
	// between is gone.
	tileMap := maps.NewAirLockTestMap()
	tileMap.AddFloor(3, 4)
	tileMap.AddFloor(4, 4)
	tileMap.SetEdge(3, 3, maps.EastEdge, maps.EdgeWall)
	tileMap.SetEdge(2, 4, maps.SouthEdge, maps.EdgeWall)
	tileMap.SetEdge(3, 4, maps.SouthEdge, maps.EdgeDoor)
	ctx := newAirLockWorld(tileMap)
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	require.True(t, Breach(ctx, 2, 4, maps.SouthEdge))
	assert.Empty(t, ctx.AirLocks())
}

func TestAChamberThatMergesWithAClosetIsStillAnAirLock(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	tileMap.AddFloor(3, 4)
	tileMap.SetEdge(3, 3, maps.EastEdge, maps.EdgeWall)
	tileMap.SetEdge(2, 4, maps.SouthEdge, maps.EdgeWall)
	ctx := newAirLockWorld(tileMap)
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	require.True(t, Breach(ctx, 2, 4, maps.SouthEdge))
	require.Len(t, ctx.AirLocks(), 1)
	assert.Equal(t, ctx.Rooms.At(2, 4), ctx.AirLocks()[0].Room)
	assert.Equal(t, ctx.Rooms.At(3, 4), ctx.AirLocks()[0].Room)
}

// A chamber of one tile has its doors a tile apart, and a scientist in the middle of it is
// within reach of both, so it would hold the first open for good.
func TestAChamberWithItsDoorsTooCloseIsAProblem(t *testing.T) {
	tileMap := maps.NewTileMap(7, 5)
	for _, col := range []int{1, 2, 4, 5} {
		tileMap.AddFloor(2, col)
	}
	tileMap.AddFloor(2, 3)
	tileMap.SetEdge(2, 2, maps.EastEdge, maps.EdgeDoor)
	tileMap.SetEdge(2, 3, maps.EastEdge, maps.EdgeDoor)
	ctx := newAirLockWorld(tileMap)

	err := ctx.AddAirLock(maps.Tile{Row: 2, Col: 3})
	assert.ErrorAs(t, err, &AirLockProblem{})
	assert.ErrorContains(t, err, "so close")
	assert.Empty(t, ctx.AirLocks())
}

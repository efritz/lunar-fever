package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// planningUpdate returns the update of an npc in room A of the test map whose goal is in
// room B, through the door between them.
func planningUpdate(t *testing.T) *npcUpdate {
	t.Helper()

	u := testUpdate(t, maps.TileCenter(4, 2))
	goal := maps.TileCenter(4, 9)
	u.goal = &goal

	return u
}

// marked is a way that no plan would return, left in place of the one that is held so that
// a test can tell the held way given again from a way planned afresh.
var marked = []math.Vector{{X: -1, Y: -1}}

// holdMarked plans the way of an update, checks that it is the way a plan gives, and
// leaves the marked way held in its place.
func holdMarked(t *testing.T, u *npcUpdate) {
	t.Helper()

	waypoints, route, ok := u.plan()
	expected, expectedRoute, expectedOK := u.s.Mesh().PlanWhere(u.position, *u.goal, u.path.obstructions, u.s.entering(u.path, u.position))
	require.Equal(t, expectedOK, ok)
	require.Equal(t, expected, waypoints)
	require.Equal(t, expectedRoute, route)

	u.path.planned.waypoints = marked
}

func TestPlanGivesTheWayItHoldsWhenNothingItWasPlannedFromHasChanged(t *testing.T) {
	u := planningUpdate(t)
	holdMarked(t, u)

	waypoints, _, ok := u.plan()
	require.True(t, ok)
	assert.Equal(t, marked, waypoints, "the same npc in the same place with the same goal is not planned for again")

	// A goal at the same place, though it is another vector, is the same goal
	goal := *u.goal
	u.goal = &goal
	waypoints, _, _ = u.plan()
	assert.Equal(t, marked, waypoints)
}

func TestPlanPlansAgainWhenWhatItWasPlannedFromChanges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, u *npcUpdate)
	}{
		{"the npc has moved", func(t *testing.T, u *npcUpdate) {
			u.position = u.position.Add(v(0.25, 0))
		}},
		{"its goal has moved", func(t *testing.T, u *npcUpdate) {
			goal := u.goal.Add(v(0, 1))
			u.goal = &goal
		}},
		{"it has found a spot blocked", func(t *testing.T, u *npcUpdate) {
			u.path.blockedSpots = append(u.path.blockedSpots, blockedSpot{Obstruction: navmesh.Obstruction{Position: maps.TileCenter(1, 9), Reach: 10}})
			u.path.syncObstructions()
		}},
		{"a wall has gone", func(t *testing.T, u *npcUpdate) {
			require.True(t, world.Breach(u.s.World, 1, 5, maps.EastEdge))
		}},
		{"a door has been locked", func(t *testing.T, u *npcUpdate) {
			require.True(t, world.SetDoorLocked(u.s.World, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, true))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := planningUpdate(t)
			holdMarked(t, u)

			tc.change(t, u)

			waypoints, _, ok := u.plan()
			require.True(t, ok)
			assert.NotEqual(t, marked, waypoints)

			// And what is held is now the way from what it changed to
			u.path.planned.waypoints = marked
			waypoints, _, _ = u.plan()
			assert.Equal(t, marked, waypoints)
		})
	}
}

// Locking the only door on the way leaves no way, on the update after the one that had one.
func TestPlanFindsNoWayOnceTheDoorOnItIsLocked(t *testing.T) {
	u := planningUpdate(t)

	_, _, ok := u.plan()
	require.True(t, ok)

	doorAB := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}
	require.True(t, world.SetDoorLocked(u.s.World, doorAB, true))
	// The other way round, through the corridors and room C, is shut as well
	require.True(t, world.SetDoorLocked(u.s.World, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, true))

	_, _, ok = u.plan()
	assert.False(t, ok)

	// That there is no way is held too, and is found again when the door is unlocked
	u.path.planned.found = true
	_, _, ok = u.plan()
	assert.True(t, ok, "nothing was planned")

	require.True(t, world.SetDoorLocked(u.s.World, doorAB, false))
	waypoints, _, ok := u.plan()
	require.True(t, ok)
	assert.NotEmpty(t, waypoints)
}

// The way of an npc that may not go everywhere is held like any other, for as long as it
// may still pass through every node of it. What it may enter is asked of a function, and
// nothing says that the function answers as it did, so it is asked again every time.
func TestPlanHoldsTheWayOfAnNpcThatMayNotGoEverywhereWhileItMayStillTakeIt(t *testing.T) {
	const roomB = rooms.ID(4)

	u := planningUpdate(t)
	shut := false
	u.path.CanEnter = func(id rooms.ID) bool { return !shut || id != roomB }

	holdMarked(t, u)
	waypoints, _, ok := u.plan()
	require.True(t, ok)
	assert.Equal(t, marked, waypoints, "nothing has changed, and it is not planned for again")

	// It follows the nodes it holds as any npc does
	end := misled(t, u)
	u.position = u.position.Add(v(3, 0))
	waypoints, _, ok = u.plan()
	require.True(t, ok)
	assert.Equal(t, end, last(t, waypoints))

	// The room its way ends in is shut to it: the way is given up on the same update,
	// standing still or moving
	shut = true
	_, _, ok = u.plan()
	assert.False(t, ok, "standing where it stood")

	shut = false
	misled(t, u)
	shut = true
	u.position = u.position.Add(v(3, 0))
	_, _, ok = u.plan()
	assert.False(t, ok, "a step further on")

	// That there is no way is not held: the room is opened again, and a way is found
	shut = false
	waypoints, _, ok = u.plan()
	require.True(t, ok)
	assert.Equal(t, *u.goal, last(t, waypoints))
}

// An npc that stands in a room it may not enter may walk out of it, and has no way back.
func TestPlanLetsGoOfTheRoomAnNpcWasLetOutOf(t *testing.T) {
	const roomA = rooms.ID(1)

	u := planningUpdate(t)
	require.Equal(t, roomA, u.s.Rooms.AtPoint(u.position))
	u.path.CanEnter = func(id rooms.ID) bool { return id != roomA }

	end := misled(t, u)

	// Through the door and into room B, the nodes of room A are behind it and are let go:
	// what is left is followed, though room A is shut to it now that it is out
	u.position = maps.TileCenter(4, 8)
	require.NotEqual(t, roomA, u.s.Rooms.AtPoint(u.position))

	waypoints, route, ok := u.plan()
	require.True(t, ok)
	assert.Equal(t, end, last(t, waypoints), "the nodes that are held were followed")
	for _, node := range route {
		assert.NotEqual(t, roomA, u.s.NodeRoom(node))
	}
}

func TestLocksCountsEveryLockAndUnlock(t *testing.T) {
	scene := newTestScene()
	door := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}

	before := scene.ctx.Locks()
	require.True(t, world.SetDoorLocked(scene.ctx, door, true))
	require.True(t, world.SetDoorLocked(scene.ctx, door, false))
	assert.Equal(t, before+2, scene.ctx.Locks())

	assert.False(t, world.SetDoorLocked(scene.ctx, maps.EdgeRef{Row: 1, Col: 1, Edge: maps.EastEdge}, true), "no door there")
	assert.Equal(t, before+2, scene.ctx.Locks())
}

// misled leaves the way that is held ending somewhere else in the room it ends in, so that a
// test can tell a way that follows the nodes that are held, which ends there, from one
// that was searched for afresh, which ends at the goal.
func misled(t *testing.T, u *npcUpdate) math.Vector {
	t.Helper()

	_, _, ok := u.plan()
	require.True(t, ok)

	u.path.planned.end = maps.TileCenter(2, 9)
	return u.path.planned.end
}

// last returns where a way ends.
func last(t *testing.T, waypoints []math.Vector) math.Vector {
	t.Helper()

	require.NotEmpty(t, waypoints)
	return waypoints[len(waypoints)-1]
}

func TestPlanFollowsTheNodesItHoldsFromWhereTheNpcHasMovedTo(t *testing.T) {
	u := planningUpdate(t)
	end := misled(t, u)
	nodes := len(u.path.planned.route)

	// A step along the way: still in the nodes it planned through
	u.position = u.position.Add(v(3, 0))
	waypoints, route, ok := u.plan()
	require.True(t, ok)
	assert.Equal(t, end, last(t, waypoints), "the nodes that are held were followed, and not searched for again")
	assert.LessOrEqual(t, len(route), nodes)

	// What it is given is what a plan through those nodes from where it stands gives
	assert.Equal(t, u.s.Mesh().Follow(route, u.position, end), waypoints)

	// Further along, the nodes behind it are let go
	u.position = maps.TileCenter(3, 5)
	_, route, ok = u.plan()
	require.True(t, ok)
	assert.Less(t, len(route), nodes)
	assert.Equal(t, route, u.path.planned.route)
}

func TestPlanSearchesAgainForAnNpcThatIsOutOfTheNodesItHolds(t *testing.T) {
	u := planningUpdate(t)
	misled(t, u)

	// Pushed into a corner of the room that the way did not pass through
	u.position = maps.TileCenter(1, 1)
	waypoints, _, ok := u.plan()
	require.True(t, ok)
	assert.Equal(t, *u.goal, last(t, waypoints))
}

func TestPlanSearchesAgainOnceTheNodesItHoldsAreOld(t *testing.T) {
	u := planningUpdate(t)
	end := misled(t, u)

	// Each update is eight milliseconds, and the nodes are followed for half a second
	followed := 0
	for {
		u.position = u.position.Add(v(0.25, 0))
		waypoints, _, ok := u.plan()
		require.True(t, ok)

		if last(t, waypoints) != end {
			assert.Equal(t, *u.goal, last(t, waypoints))
			break
		}

		followed++
		require.Less(t, followed, 1000)
	}

	assert.Equal(t, int((u.s.Tuning.Steering.RouteRefreshMs-1)/u.elapsedMs), followed, "for every update short of half a second")
	assert.Zero(t, u.path.planned.ageMs, "and are new again")
}

// A way that is not clear of the blocked spots is one taken for want of a better, and a
// better is looked for sooner.
func TestPlanSearchesAgainSoonerForAWayThatIsNotClear(t *testing.T) {
	u := planningUpdate(t)

	// The doorway between the rooms is blocked, and so is the way round by room C
	for _, tile := range []maps.Tile{{Row: 3, Col: 6}, {Row: 7, Col: 8}} {
		u.path.blockedSpots = append(u.path.blockedSpots, blockedSpot{Obstruction: navmesh.Obstruction{Position: maps.TileCenter(tile.Row, tile.Col), Reach: 60}})
	}
	u.path.syncObstructions()

	end := misled(t, u)
	require.True(t, u.path.planned.fallback)

	followed := 0
	for {
		u.position = u.position.Add(v(0.25, 0))
		waypoints, _, ok := u.plan()
		require.True(t, ok)

		if last(t, waypoints) != end {
			break
		}

		followed++
		require.Less(t, followed, 1000)
	}

	assert.Equal(t, int((u.s.Tuning.Steering.FallbackRefreshMs-1)/u.elapsedMs), followed, "for every update short of a tenth of a second")
}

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

// The way of an npc that may not go everywhere is planned every time: what it may enter is
// asked of a function, and nothing says that the function answers as it did.
func TestPlanHoldsNoWayForAnNpcThatMayNotGoEverywhere(t *testing.T) {
	u := planningUpdate(t)
	u.path.CanEnter = func(rooms.ID) bool { return true }

	waypoints, _, ok := u.plan()
	require.True(t, ok)
	assert.False(t, u.path.planned.held)

	u.path.planned.waypoints = marked
	again, _, _ := u.plan()
	assert.Equal(t, waypoints, again)

	// One that may go anywhere again is not given a way from when it could not
	u.path.CanEnter = nil
	u.path.planned.waypoints = marked
	again, _, _ = u.plan()
	assert.Equal(t, waypoints, again)
	assert.True(t, u.path.planned.held)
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

	assert.Equal(t, int((routeRefreshMs-1)/u.elapsedMs), followed, "for every update short of half a second")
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

	assert.Equal(t, int((fallbackRefreshMs-1)/u.elapsedMs), followed, "for every update short of a tenth of a second")
}

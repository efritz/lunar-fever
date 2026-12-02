package npc

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testUpdate returns the update of a new npc standing at a position on the test map, with
// the given bodies around it.
func testUpdate(t *testing.T, position math.Vector, neighbors ...avoidanceNeighbor) *npcUpdate {
	t.Helper()

	sim, s := testMovementSystem(t)
	actor := sim.addNpc()
	actor.component.Body.Position = position
	s.crowd = crowdOf(neighbors...)

	return &npcUpdate{
		s:         s,
		entity:    actor.entity,
		body:      actor.component.Body,
		path:      actor.path,
		position:  position,
		elapsedMs: constants.StepMs,
	}
}

func neighborAt(id int64, position math.Vector) avoidanceNeighbor {
	return avoidanceNeighbor{Entity: entity.Entity{ID: id}, Position: position}
}

func TestApproachVelocity(t *testing.T) {
	u := testUpdate(t, v(100, 100))

	t.Run("far from the last waypoint", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(100+2*slowingRadius, 100)}
		mathtest.AssertVectorNear(t, v(desiredSpeed, 0), u.approachVelocity(u.path.Waypoints[0]), 1e-6)
	})

	t.Run("slows on the way in to the last waypoint", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(100, 100+slowingRadius/4)}
		mathtest.AssertVectorNear(t, v(0, desiredSpeed/4), u.approachVelocity(u.path.Waypoints[0]), 1e-6)
	})

	t.Run("does not slow for a waypoint the path goes straight through", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(110, 100), v(300, 100)}
		mathtest.AssertVectorNear(t, v(desiredSpeed, 0), u.approachVelocity(u.path.Waypoints[0]), 1e-6)
	})

	t.Run("slows for a corner", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(100+cornerRadius/2, 100), v(100+cornerRadius/2, 300)}
		velocity := u.approachVelocity(u.path.Waypoints[0])

		// Halfway into a right angle the npc is halfway down to its slowest
		expected := desiredSpeed * (minCornerSpeedFactor + (1-minCornerSpeedFactor)/2)
		mathtest.AssertVectorNear(t, v(expected, 0), velocity, 1e-6)
	})

	t.Run("is slowest at a corner that turns back", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(100.001, 100), v(0, 100)}
		assert.InDelta(t, desiredSpeed*minCornerSpeedFactor, u.approachVelocity(u.path.Waypoints[0]).Len(), 1e-4)
	})

	t.Run("far from a corner", func(t *testing.T) {
		u.path.Waypoints = []math.Vector{v(100+2*cornerRadius, 100), v(100+2*cornerRadius, 300)}
		mathtest.AssertVectorNear(t, v(desiredSpeed, 0), u.approachVelocity(u.path.Waypoints[0]), 1e-6)
	})
}

func TestSteer(t *testing.T) {
	t.Run("settles at the preferred velocity", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		for range 1000 {
			u.steer(v(0, desiredSpeed))
		}
		mathtest.AssertVectorNear(t, v(0, desiredSpeed), u.body.LinearVelocity, 1e-4)
	})

	t.Run("accelerates no harder than the maximum force", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.steer(v(1000, 0))
		assert.InDelta(t, maxForce*float32(constants.StepMs)/1000, u.body.LinearVelocity.X, 1e-6)
	})

	t.Run("never exceeds the maximum speed", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.body.LinearVelocity = v(maxSpeed, 0)
		u.steer(v(1000, 0))
		assert.InDelta(t, maxSpeed, u.body.LinearVelocity.Len(), 1e-6)
	})
}

func TestTurn(t *testing.T) {
	step := maxTurnRate * float32(constants.StepMs) / 1000

	t.Run("faces the way it is moving", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.body.SetOrient(stdmath.Pi/2 - step/2)
		u.body.LinearVelocity = v(desiredSpeed, 0) // moving right, which sprites face at a quarter turn

		u.turn()
		assert.InDelta(t, stdmath.Pi/2, u.body.Orient, 1e-5)
	})

	t.Run("turns no faster than the maximum rate", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.body.LinearVelocity = v(desiredSpeed, 0)

		u.turn()
		assert.InDelta(t, step, u.body.Orient, 1e-5)
	})

	t.Run("turns the short way around", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.body.LinearVelocity = v(-desiredSpeed, 0) // facing three quarters of a turn

		u.turn()
		assert.InDelta(t, 2*stdmath.Pi-step, u.body.Orient, 1e-5)
	})

	t.Run("keeps facing the same way at rest", func(t *testing.T) {
		u := testUpdate(t, v(100, 100))
		u.body.SetOrient(1)

		u.turn()
		assert.Equal(t, float32(1), u.body.Orient)
	})
}

func TestLaneBlocker(t *testing.T) {
	inTheWay, inTheLane := neighborAt(7, v(200, 100)), neighborAt(9, v(5000, 100))
	u := testUpdate(t, v(100, 100), inTheWay, inTheLane)

	_, blocked := u.laneBlocker(avoidanceNeighbor{}, false)
	assert.False(t, blocked, "not waiting for a lane")

	u.waitingForLane, u.laneHolderID = true, 9
	by, blocked := u.laneBlocker(avoidanceNeighbor{}, false)
	assert.True(t, blocked)
	assert.Equal(t, inTheLane, by, "stopped by the npc in the lane, however far off it is")

	by, blocked = u.laneBlocker(inTheWay, true)
	assert.True(t, blocked)
	assert.Equal(t, inTheWay, by, "a body in the way comes first")

	u.laneHolderID = 11
	_, blocked = u.laneBlocker(avoidanceNeighbor{}, false)
	assert.False(t, blocked, "the npc in the lane is not a body that can be run into")

	u.laneHolderID = u.entity.ID
	_, blocked = u.laneBlocker(avoidanceNeighbor{}, false)
	assert.False(t, blocked, "an npc does not wait for itself")
}

func TestLean(t *testing.T) {
	u := testUpdate(t, maps.TileCenter(3, 3), neighborAt(7, maps.TileCenter(3, 4)))
	preferred := v(desiredSpeed, 0)

	u.path.Behavior = BehaviorShove
	u.path.BlockedMs = shoveLeanDelayMs
	assert.Equal(t, preferred, u.lean(preferred, false), "nothing has stopped it")

	u.path.BlockedMs = shoveLeanDelayMs - 1
	assert.Equal(t, preferred, u.lean(preferred, true), "only just stopped")

	// Leaning turns the npc to its right, which is down the screen for one walking right
	u.path.BlockedMs = shoveLeanDelayMs
	leaning := u.lean(preferred, true)
	assert.InDelta(t, preferred.Len(), leaning.Len(), 1e-6)
	assert.Greater(t, leaning.Y, float32(0))
	assert.InDelta(t, shoveLeanAngle, stdmath.Atan2(float64(leaning.Y), float64(leaning.X)), 1e-5)

	u.path.Behavior = BehaviorHold
	assert.Equal(t, preferred, u.lean(preferred, true), "only an npc that walks into bodies leans")
}

func TestLeanStaysOnTheMesh(t *testing.T) {
	// In the straight one-tile corridor there is nowhere to lean to
	u := testUpdate(t, maps.TileCenter(7, 8), neighborAt(7, maps.TileCenter(8, 8)))
	u.path.Behavior = BehaviorShove
	u.path.BlockedMs = shoveLeanDelayMs

	preferred := v(0, desiredSpeed)
	assert.Equal(t, preferred, u.lean(preferred, true))
}

func TestUpdateBlocked(t *testing.T) {
	goal := maps.TileCenter(3, 9)
	blocker := neighborAt(7, maps.TileCenter(3, 4))
	other := neighborAt(9, maps.TileCenter(4, 3))

	newUpdate := func(t *testing.T) *npcUpdate {
		u := testUpdate(t, maps.TileCenter(3, 3), blocker, other)
		u.goal = &goal
		u.path.Target = &goal
		return u
	}

	t.Run("counts the time stopped by one body", func(t *testing.T) {
		u := newUpdate(t)

		u.updateBlocked(blocker, true)
		u.updateBlocked(blocker, true)
		assert.Equal(t, 2*constants.StepMs, u.path.BlockedMs)
		assert.Equal(t, blocker.Entity, u.path.BlockedBy)

		u.updateBlocked(other, true)
		assert.Equal(t, constants.StepMs, u.path.BlockedMs, "starts again for another body")
		assert.Equal(t, other.Entity, u.path.BlockedBy)

		u.updateBlocked(avoidanceNeighbor{}, false)
		assert.Zero(t, u.path.BlockedMs)
	})

	t.Run("a reroute npc marks the spot when its patience runs out", func(t *testing.T) {
		u := newUpdate(t)
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = u.path.patience() - constants.StepMs

		u.updateBlocked(blocker, true)
		require.Len(t, u.path.BlockedSpots(), 1)
		mathtest.AssertVectorNear(t, blocker.Position, u.path.BlockedSpots()[0], 1e-3)

		u.updateBlocked(blocker, true)
		assert.Len(t, u.path.BlockedSpots(), 1, "once each time its patience runs out")
	})

	t.Run("a wait npc keeps waiting", func(t *testing.T) {
		u := newUpdate(t)
		u.path.Behavior = BehaviorWait
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = u.path.patience() - constants.StepMs

		u.updateBlocked(blocker, true)
		assert.Empty(t, u.path.BlockedSpots())
	})

	t.Run("a moving body is left to avoidance", func(t *testing.T) {
		u := newUpdate(t)
		moving := blocker
		moving.Velocity = v(desiredSpeed, 0)
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = u.path.patience() - constants.StepMs

		u.updateBlocked(moving, true)
		assert.Empty(t, u.path.BlockedSpots())
	})

	t.Run("an npc stepping aside gives up", func(t *testing.T) {
		u := newUpdate(t)
		u.steppingAside = true
		u.path.stepAside.position = &goal
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = u.path.patience() - constants.StepMs

		u.updateBlocked(blocker, true)
		assert.Nil(t, u.path.stepAside.position)
		assert.Empty(t, u.path.BlockedSpots())
		assert.NotNil(t, u.path.Target)
	})

	t.Run("settles for where it is behind a body standing near its goal", func(t *testing.T) {
		u := newUpdate(t)
		near := maps.TileCenter(3, 4).Add(v(settleRadius/2, 0))
		u.goal = &near
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = settlePatience*u.path.patience() - constants.StepMs

		u.updateBlocked(blocker, true)
		assert.Nil(t, u.path.Target)
	})

	t.Run("does not settle far from its goal", func(t *testing.T) {
		u := newUpdate(t)
		u.path.BlockedBy = blocker.Entity
		u.path.BlockedMs = settlePatience*u.path.patience() - constants.StepMs

		u.updateBlocked(blocker, true)
		assert.NotNil(t, u.path.Target)
	})
}

func TestCheckArrival(t *testing.T) {
	target := v(200, 100)

	newUpdate := func(t *testing.T, position math.Vector, neighbors ...avoidanceNeighbor) *npcUpdate {
		u := testUpdate(t, position, neighbors...)
		u.body.Position = position
		u.path.Target = &target
		u.path.Waypoints = []math.Vector{target}
		return u
	}

	t.Run("within the arrival radius", func(t *testing.T) {
		u := newUpdate(t, v(200-arrivalRadius+1, 100))
		u.checkArrival(target)
		assert.Nil(t, u.path.Target)
	})

	t.Run("short of the arrival radius", func(t *testing.T) {
		u := newUpdate(t, v(200-arrivalRadius-1, 100))
		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
	})

	t.Run("at a corner on the way", func(t *testing.T) {
		u := newUpdate(t, v(199, 100))
		u.path.Waypoints = []math.Vector{target, v(400, 100)}
		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
	})

	t.Run("waiting for a lane", func(t *testing.T) {
		u := newUpdate(t, v(199, 100))
		u.waitingForLane = true
		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
	})

	t.Run("stopped for a body standing on the target", func(t *testing.T) {
		u := newUpdate(t, v(200-avoidanceRadius-occupiedTargetMargin+1, 100), neighborAt(7, target))
		u.checkArrival(target)
		assert.Nil(t, u.path.Target)
	})

	t.Run("still walking toward a body standing on the target", func(t *testing.T) {
		u := newUpdate(t, v(200-avoidanceRadius-occupiedTargetMargin+1, 100), neighborAt(7, target))
		u.body.LinearVelocity = v(desiredSpeed, 0)
		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
	})

	t.Run("a shove npc walks on into a body standing on the target", func(t *testing.T) {
		u := newUpdate(t, v(200-avoidanceRadius-occupiedTargetMargin+1, 100), neighborAt(7, target))
		u.path.Behavior = BehaviorShove
		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
	})

	t.Run("stepping aside keeps the target", func(t *testing.T) {
		u := newUpdate(t, v(200-stepAsideArrivalRadius+1, 100))
		u.steppingAside = true
		u.path.stepAside.position = &target

		u.checkArrival(target)
		assert.NotNil(t, u.path.Target)
		assert.Nil(t, u.path.stepAside.position)
	})

	t.Run("stepping aside gets closer than walking somewhere", func(t *testing.T) {
		u := newUpdate(t, v(200-arrivalRadius+1, 100))
		u.steppingAside = true
		u.path.stepAside.position = &target

		u.checkArrival(target)
		assert.NotNil(t, u.path.stepAside.position)
	})
}

func TestChooseGoal(t *testing.T) {
	destination := maps.TileCenter(3, 9)
	aside := maps.TileCenter(4, 3)

	t.Run("nowhere to go", func(t *testing.T) {
		u := testUpdate(t, maps.TileCenter(3, 3))
		u.chooseGoal(nil)
		assert.Nil(t, u.goal)
		assert.False(t, u.steppingAside)
	})

	t.Run("its destination", func(t *testing.T) {
		u := testUpdate(t, maps.TileCenter(3, 3))
		u.path.destination.position = &destination
		u.path.stepAside.position = &aside

		u.chooseGoal(nil)
		assert.Same(t, &destination, u.goal)
		assert.False(t, u.steppingAside)
		assert.Nil(t, u.path.stepAside.position, "one with somewhere to go does not step aside")
	})

	t.Run("out of a lane's way on the way to its destination", func(t *testing.T) {
		u := testUpdate(t, maps.TileCenter(3, 3))
		u.path.destination.position = &destination
		u.path.stepAside.position = &aside
		u.path.stepAside.forLane = true

		u.chooseGoal(nil)
		assert.Same(t, &aside, u.goal)
		assert.True(t, u.steppingAside)
	})

	t.Run("keeps stepping aside", func(t *testing.T) {
		u := testUpdate(t, maps.TileCenter(3, 3))
		u.path.stepAside.position = &aside
		u.path.stepAside.forLane = true

		u.chooseGoal(nil)
		assert.Same(t, &aside, u.goal)
		assert.True(t, u.steppingAside)
		assert.False(t, u.path.stepAside.forLane, "with nowhere to go it steps aside for anyone")
	})
}

func TestPlanRouteUnreachable(t *testing.T) {
	closet := maps.TileCenter(11, 1)

	u := testUpdate(t, maps.TileCenter(9, 4))
	u.path.Target = &closet
	u.goal = &closet
	u.path.Waypoints = []math.Vector{closet}

	u.planRoute()
	assert.Nil(t, u.path.Target, "gives up on a target it cannot reach")
	assert.Empty(t, u.path.Waypoints)
	assert.Equal(t, float32(-1), u.path.laneRetreat)
}

func TestPlanRouteWithoutGoal(t *testing.T) {
	u := testUpdate(t, maps.TileCenter(9, 4))
	u.path.Waypoints = []math.Vector{maps.TileCenter(9, 5)}

	u.planRoute()
	assert.Empty(t, u.path.Waypoints)
}

func TestGatherScientists(t *testing.T) {
	scene, system := testMovementSystem(t)
	second, third := scene.addNpc(), scene.addNpc()

	placeNpc(scene.npc, v(100, 100))
	placeNpc(second, v(200, 100))
	placeNpc(third, v(300, 100))
	third.component.CollisionsDisabled = true

	system.gatherScientists()

	// Every other scientist that can be run into, and not the npc itself.
	neighbors := system.crowd.around(scene.npc.entity, v(100, 100), 1000)
	if len(neighbors) != 1 || neighbors[0].Entity != second.entity || neighbors[0].Position != v(200, 100) {
		t.Fatalf("neighbors = %+v, want only the second npc at (200, 100)", neighbors)
	}

	// An npc moved earlier in an update is seen as it was steered, by the ones moved after.
	second.component.Body.LinearVelocity = v(0.1, 0)
	if neighbors = system.crowd.around(scene.npc.entity, v(100, 100), 1000); neighbors[0].Velocity != v(0.1, 0) {
		t.Errorf("velocity of the neighbor = %v, want what its body has now, (0.1, 0)", neighbors[0].Velocity)
	}

	if neighbors = system.crowd.around(second.entity, v(100, 100), 1000); len(neighbors) != 1 || neighbors[0].Entity != scene.npc.entity {
		t.Errorf("neighbors of the second npc = %+v, want only the first", neighbors)
	}

	// A scientist is gathered again for each update, so one that can now be run into is seen.
	third.component.CollisionsDisabled = false
	system.gatherScientists()
	if neighbors = system.crowd.around(scene.npc.entity, v(100, 100), 1000); len(neighbors) != 2 {
		t.Errorf("%d neighbors once the third can be run into, want 2", len(neighbors))
	}

	allocs := testing.AllocsPerRun(100, func() {
		system.gatherScientists()
		system.crowd.around(scene.npc.entity, v(100, 100), 1000)
		system.withinReach(scene.npc.entity, v(100, 100), desiredSpeed)
	})
	if allocs != 0 {
		t.Errorf("gathering the scientists and asking for the ones near an npc allocates %v times, want 0", allocs)
	}
}

package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMovementSystem returns a simulation of the test map and an npc movement system over the
// same context, for calling the system's helpers directly.
func testMovementSystem(t *testing.T) (*Simulation, *npcMovementSystem) {
	t.Helper()

	sim := NewSimulation(maps.NewTestMap())
	return sim, &npcMovementSystem{World: sim.ctx}
}

// placeNpc moves an npc to a position and returns its entity and pathfinding component.
func placeNpc(actor *simulationActor, position math.Vector) (entity.Entity, *PathfindingComponent) {
	actor.component.Body.Position = position
	actor.component.Body.LinearVelocity = math.Vector{}
	return actor.entity, actor.path
}

func TestPlan(t *testing.T) {
	sim, s := testMovementSystem(t)

	t.Run("across the base", func(t *testing.T) {
		target := maps.TileCenter(12, 10)
		waypoints, route, ok := s.mesh.Plan(maps.TileCenter(1, 1), target, nil)
		require.True(t, ok)
		require.NotEmpty(t, waypoints)
		assert.NotEmpty(t, route)
		assertVectorNear(t, target, waypoints[len(waypoints)-1], 1e-3)

		for _, waypoint := range waypoints {
			assert.LessOrEqual(t, sim.offMeshDistance(waypoint), float32(1), "waypoint %v is on the mesh", waypoint)
		}
	})

	t.Run("to the sealed closet", func(t *testing.T) {
		_, _, ok := s.mesh.Plan(maps.TileCenter(9, 4), maps.TileCenter(11, 1), nil)
		assert.False(t, ok)
	})

	t.Run("to a point outside the base", func(t *testing.T) {
		target := v(760, 420)
		waypoints, _, ok := s.mesh.Plan(maps.TileCenter(10, 5), target, nil)
		require.True(t, ok)

		closest, ok := s.mesh.ClosestPoint(target)
		require.True(t, ok)
		assertVectorNear(t, closest, waypoints[len(waypoints)-1], 1e-3)
		assert.LessOrEqual(t, sim.offMeshDistance(closest), float32(1))
	})

	t.Run("within one room", func(t *testing.T) {
		waypoints, _, ok := s.mesh.Plan(maps.TileCenter(1, 6), maps.TileCenter(1, 10), nil)
		require.True(t, ok)
		assert.Len(t, waypoints, 1, "a straight walk needs no corners")
	})
}

func TestPlanThroughCorridorClaimsLanes(t *testing.T) {
	_, s := testMovementSystem(t)

	_, route, ok := s.mesh.Plan(maps.TileCenter(4, 8), maps.TileCenter(10, 8), nil)
	require.True(t, ok)

	lanes := s.laneMap
	crossing, ok := lanes.Next(route)
	require.True(t, ok, "the path from room B to room C goes through the door and corridor")
	assert.False(t, crossing.Inside)
	require.NotEmpty(t, crossing.Legs)
	assert.True(t, crossing.Legs[0].Enters)
	assert.True(t, crossing.Legs[len(crossing.Legs)-1].Leaves)

	// A route within a room passes through no lanes
	_, route, ok = s.mesh.Plan(maps.TileCenter(1, 6), maps.TileCenter(1, 10), nil)
	require.True(t, ok)
	_, ok = lanes.Next(route)
	assert.False(t, ok)
}

func TestDestination(t *testing.T) {
	sim, s := testMovementSystem(t)
	target := maps.TileCenter(11, 8)

	npc, _ := placeNpc(sim.npc, maps.TileCenter(9, 5))
	assertVectorNear(t, target, s.destination(npc, maps.TileCenter(9, 5), target, nil), 1e-3, "a free target is its own destination")

	// Another npc already walking to the target pushes this one to a place of its own
	other := sim.addActor(SimulationActor{Name: "other"})
	_, otherPath := placeNpc(other, maps.TileCenter(12, 4))
	otherPath.Target = &target
	otherPath.destination.position = &target

	destination := s.destination(npc, maps.TileCenter(9, 5), target, nil)
	assert.GreaterOrEqual(t, destination.Sub(target).Len(), float32(destinationSpacing)-1e-3)
	assert.LessOrEqual(t, destination.Sub(target).Len(), float32(destinationRings)*destinationSpacing)
	assert.LessOrEqual(t, sim.offMeshDistance(destination), navmesh.WalkableTolerance)
}

func TestDestinationOccupied(t *testing.T) {
	sim, s := testMovementSystem(t)
	spot := maps.TileCenter(3, 8)

	other := sim.addActor(SimulationActor{Name: "other"})
	otherEntity, otherPath := placeNpc(other, spot)

	idle := []avoidanceNeighbor{{Entity: otherEntity, Position: spot}}
	assert.True(t, s.destinationOccupied(spot, idle), "an idle npc is standing there")
	assert.False(t, s.destinationOccupied(maps.TileCenter(1, 10), idle), "nobody is standing over there")

	moving := []avoidanceNeighbor{{Entity: otherEntity, Position: spot, Velocity: v(0.2, 0)}}
	assert.False(t, s.destinationOccupied(spot, moving), "a moving body is passing through")

	target := maps.TileCenter(1, 1)
	otherPath.Target = &target
	assert.False(t, s.destinationOccupied(spot, idle), "an npc on its way somewhere is not standing")

	// A body without pathfinding, such as the player, stands wherever it stops
	assert.True(t, s.standing(avoidanceNeighbor{Entity: entity.Entity{ID: 99999}, Position: spot}))
}

func TestAskers(t *testing.T) {
	sim, s := testMovementSystem(t)

	blocker := sim.addActor(SimulationActor{Name: "blocker"})
	second := sim.addActor(SimulationActor{Name: "second"})

	sim.npc.path.BlockedBy, sim.npc.path.BlockedMs = blocker.entity, stepAsideDelayMs-1
	assert.Empty(t, s.askers(), "not stopped for long enough")

	sim.npc.path.BlockedMs = stepAsideDelayMs
	second.path.BlockedBy, second.path.BlockedMs = blocker.entity, stepAsideDelayMs+100
	assert.Equal(t, map[entity.Entity]entity.Entity{blocker.entity: second.entity}, s.askers(), "the one stopped longest asks")
}

func TestYieldsAndWaitsFor(t *testing.T) {
	sim, s := testMovementSystem(t)
	other := sim.addActor(SimulationActor{Name: "other"})
	first, second := sim.npc, other
	require.Less(t, first.entity.ID, second.entity.ID)

	// Two reroute npcs in the open that have stopped each other
	stop := func(ms int64) {
		first.path.BlockedBy, first.path.BlockedMs, first.path.laneRetreat = second.entity, ms, -1
		second.path.BlockedBy, second.path.BlockedMs, second.path.laneRetreat = first.entity, ms, -1
	}

	stop(backOutDelayMs - 1)
	assert.False(t, s.yields(second.entity, second.path), "not stopped for long enough")

	stop(standoffDelayMs)
	assert.True(t, s.yields(second.entity, second.path), "the one created last gives up first")
	assert.False(t, s.yields(first.entity, first.path))
	assert.True(t, s.waitsFor(first.entity, second.entity), "the one created first waits")
	assert.False(t, s.waitsFor(second.entity, first.entity))

	// In a lane, the one nearer to where it came in backs out
	first.path.laneRetreat, second.path.laneRetreat = 20, 80
	assert.True(t, s.yields(first.entity, first.path))
	assert.False(t, s.yields(second.entity, second.path))

	// One in a lane does not back out for one that is not
	first.path.laneRetreat, second.path.laneRetreat = 20, -1
	assert.False(t, s.yields(first.entity, first.path))
	assert.True(t, s.yields(second.entity, second.path))

	// Hold and shove npcs never get out of the way, so others give way to them
	first.path.laneRetreat, second.path.laneRetreat = -1, -1
	first.path.Behavior = NpcBehaviorShove
	assert.False(t, s.yields(first.entity, first.path))
	assert.True(t, s.yields(second.entity, second.path))
	assert.False(t, s.canStepAside(first.entity, first.path))

	// A dead npc cannot step aside
	first.path.Behavior = NpcBehaviorReroute
	health, ok := s.HealthComponentManager.GetComponent(first.entity)
	require.True(t, ok)
	health.Health = 0
	assert.False(t, s.canStepAside(first.entity, first.path))
}

func TestStepAsidePoint(t *testing.T) {
	sim, s := testMovementSystem(t)

	// An npc walking east along row 3 of room B finds another standing in its way
	asker := sim.addActor(SimulationActor{Name: "asker"})
	askerEntity, askerPath := placeNpc(asker, maps.TileCenter(3, 6))
	askerPath.Waypoints = []math.Vector{maps.TileCenter(3, 10)}

	position := maps.TileCenter(3, 8)
	placeNpc(sim.npc, position)
	neighbors := []avoidanceNeighbor{{Entity: askerEntity, Position: maps.TileCenter(3, 6)}}

	point, ok := s.stepAsidePoint(position, askerEntity, neighbors)
	require.True(t, ok)
	assert.GreaterOrEqual(t, math.PointToSegmentDistance(point, maps.TileCenter(3, 6), maps.TileCenter(3, 10)), minStepAsideClearance)
	assert.LessOrEqual(t, point.Sub(position).Len(), maxStepAsideDistance)
	assert.LessOrEqual(t, sim.offMeshDistance(point), navmesh.WalkableTolerance)

	// Nothing to make way for without a path
	askerPath.Waypoints = nil
	_, ok = s.stepAsidePoint(position, askerEntity, neighbors)
	assert.False(t, ok)

	// Nor for a body that is not an npc
	_, ok = s.stepAsidePoint(position, entity.Entity{ID: 99999}, neighbors)
	assert.False(t, ok)
}

func TestRoomy(t *testing.T) {
	_, s := testMovementSystem(t)

	room := maps.TileCenter(3, 8)
	assert.True(t, navmesh.Roomy(s.mesh.Within(room, 100, nil), room))

	corridor := maps.TileCenter(7, 8)
	assert.True(t, navmesh.OnMesh(s.mesh.Within(corridor, 100, nil), corridor))
	assert.False(t, navmesh.Roomy(s.mesh.Within(corridor, 100, nil), corridor), "a one-tile corridor has no room to stand aside")

	assert.False(t, navmesh.OnMesh(s.mesh.Within(room, 100, nil), v(-500, -500)))
}

func TestSendNpcsTo(t *testing.T) {
	sim, _ := testMovementSystem(t)
	first := sim.addActor(SimulationActor{Start: maps.TileCenter(1, 1)})
	second := sim.addActor(SimulationActor{Start: maps.TileCenter(2, 1)})

	target := maps.TileCenter(5, 5)
	SendNpcsTo(sim.ctx, target)

	require.NotNil(t, first.path.Target)
	require.NotNil(t, second.path.Target)
	assert.Equal(t, target, *first.path.Target)
	assert.Equal(t, target, *second.path.Target)
	assert.NotSame(t, first.path.Target, second.path.Target, "each npc owns its target")
}

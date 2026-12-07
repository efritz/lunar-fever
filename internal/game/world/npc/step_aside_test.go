package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAskers(t *testing.T) {
	sim, s := testMovementSystem(t)

	blocker := sim.addNpc()
	second := sim.addNpc()

	sim.npc.path.BlockedBy, sim.npc.path.BlockedMs = blocker.entity, s.Tuning.StepAside.DelayMs-1
	assert.Empty(t, s.askers(), "not stopped for long enough")

	sim.npc.path.BlockedMs = s.Tuning.StepAside.DelayMs
	second.path.BlockedBy, second.path.BlockedMs = blocker.entity, s.Tuning.StepAside.DelayMs+100
	assert.Equal(t, map[entity.Entity]entity.Entity{blocker.entity: second.entity}, s.askers(), "the one stopped longest asks")
}

func TestStepAsidePoint(t *testing.T) {
	sim, s := testMovementSystem(t)

	// An npc walking east along row 3 of room B finds another standing in its way
	asker := sim.addNpc()
	askerEntity, askerPath := placeNpc(asker, maps.TileCenter(3, 6))
	askerPath.Waypoints = []math.Vector{maps.TileCenter(3, 10)}

	position := maps.TileCenter(3, 8)
	placeNpc(sim.npc, position)
	npc := sim.npc.entity
	s.crowd = crowdOf(avoidanceNeighbor{Entity: askerEntity, Position: maps.TileCenter(3, 6)})

	point, ok := s.stepAsidePoint(npc, position, askerEntity)
	require.True(t, ok)
	assert.GreaterOrEqual(t, math.PointToSegmentDistance(point, maps.TileCenter(3, 6), maps.TileCenter(3, 10)), s.Tuning.StepAside.MinClearance)
	assert.LessOrEqual(t, point.Sub(position).Len(), s.Tuning.StepAside.MaxDistance)
	assert.LessOrEqual(t, sim.offMeshDistance(point), constants.WalkableTolerance)

	// Nothing to make way for without a path
	askerPath.Waypoints = nil
	_, ok = s.stepAsidePoint(npc, position, askerEntity)
	assert.False(t, ok)

	// Nor for a body that is not an npc
	_, ok = s.stepAsidePoint(npc, position, entity.Entity{ID: 99999})
	assert.False(t, ok)
}

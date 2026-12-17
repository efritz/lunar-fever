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
	assert.Equal(t, map[entity.Entity][]entity.Entity{blocker.entity: {second.entity, sim.npc.entity}}, s.askers(), "every one stopped asks, the longest first")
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

	point, ok := s.stepAsidePoint(npc, position, []entity.Entity{askerEntity})
	require.True(t, ok)
	assert.GreaterOrEqual(t, math.PointToSegmentDistance(point, maps.TileCenter(3, 6), maps.TileCenter(3, 10)), s.Tuning.StepAside.MinClearance)
	assert.LessOrEqual(t, point.Sub(position).Len(), s.Tuning.StepAside.MaxDistance)
	assert.LessOrEqual(t, sim.offMeshDistance(point), constants.WalkableTolerance)

	// Nothing to make way for without a path
	askerPath.Waypoints = nil
	_, ok = s.stepAsidePoint(npc, position, []entity.Entity{askerEntity})
	assert.False(t, ok)

	// Nor for a body that is not an npc
	_, ok = s.stepAsidePoint(npc, position, []entity.Entity{{ID: 99999}})
	assert.False(t, ok)
}

// stepAsideScene places an idle npc between two askers, each walking toward the other's end, and
// returns an update of the npc and the askers.
func stepAsideScene(t *testing.T, sim *testScene, s *npcMovementSystem, between, first, second math.Vector, firstTo, secondTo math.Vector) (*npcUpdate, []entity.Entity) {
	t.Helper()

	a, b := sim.addNpc(), sim.addNpc()
	aEntity, aPath := placeNpc(a, first)
	aPath.Waypoints = []math.Vector{firstTo}
	bEntity, bPath := placeNpc(b, second)
	bPath.Waypoints = []math.Vector{secondTo}
	placeNpc(sim.npc, between)

	s.crowd = crowdOf(avoidanceNeighbor{Entity: aEntity, Position: first}, avoidanceNeighbor{Entity: bEntity, Position: second})

	u := &npcUpdate{s: s, entity: sim.npc.entity, body: sim.npc.component.Body, path: sim.npc.path, position: between}
	return u, []entity.Entity{aEntity, bEntity}
}

func TestStepAsideCommitsInCorridor(t *testing.T) {
	sim, s := testMovementSystem(t)

	// An npc in the middle of the corridor from room B to room C, with one npc coming from
	// each end: nowhere in reach is clear of both, since neither can be passed.
	between := maps.TileCenter(7, 8)
	u, askers := stepAsideScene(t, sim, s, between, maps.TileCenter(6, 8), maps.TileCenter(8, 8), maps.TileCenter(11, 8), maps.TileCenter(2, 8))
	north, south := askers[0], askers[1]

	// Asked longest by the one coming from the north, it walks out to the south
	u.beginStepAside([]entity.Entity{north, south}, false)
	require.NotNil(t, u.path.stepAside.position)
	out := *u.path.stepAside.position
	assert.Greater(t, out.Y, between.Y)
	assert.Equal(t, north, u.path.stepAside.committed)
	assert.Equal(t, s.Tuning.StepAside.CommitMs, u.path.stepAside.commitMs)

	// Now the other has waited longer, and the npc has not got there. It does not turn back.
	u.path.stepAside.position, u.path.stepAside.cooldownMs = nil, 0
	u.beginStepAside([]entity.Entity{south, north}, false)
	require.NotNil(t, u.path.stepAside.position)
	assert.Equal(t, out, *u.path.stepAside.position)

	// Once the commitment has run out it makes way for the one asking longest
	u.path.stepAside.position, u.path.stepAside.cooldownMs, u.path.stepAside.commitMs = nil, 0, 0
	u.beginStepAside([]entity.Entity{south, north}, false)
	require.NotNil(t, u.path.stepAside.position)
	assert.Less(t, u.path.stepAside.position.Y, between.Y)
	assert.Equal(t, south, u.path.stepAside.committed)
}

func TestStepAsideClearOfEveryAsker(t *testing.T) {
	sim, s := testMovementSystem(t)

	// In a room, with askers on both sides along the same row, there is room off both paths
	between := maps.TileCenter(3, 8)
	left, right := maps.TileCenter(3, 6), maps.TileCenter(3, 10)
	u, askers := stepAsideScene(t, sim, s, between, left, right, right, left)

	u.beginStepAside(askers, false)
	require.NotNil(t, u.path.stepAside.position)
	point := *u.path.stepAside.position
	assert.GreaterOrEqual(t, math.PointToSegmentDistance(point, left, right), s.Tuning.StepAside.MinClearance)
	assert.Zero(t, u.path.stepAside.commitMs, "it is not committed to one asker")
}

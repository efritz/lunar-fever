package npc

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestYieldsAndWaitsFor(t *testing.T) {
	sim, s := testMovementSystem(t)
	other := sim.addNpc()
	first, second := sim.npc, other
	require.Less(t, first.entity.ID, second.entity.ID)

	// Two reroute npcs in the open that have stopped each other
	stop := func(ms int64) {
		first.path.BlockedBy, first.path.BlockedMs, first.path.laneRetreat = second.entity, ms, -1
		second.path.BlockedBy, second.path.BlockedMs, second.path.laneRetreat = first.entity, ms, -1
	}

	stop(s.Tuning.Patience.BackOutDelayMs - 1)
	assert.False(t, s.yields(second.entity, second.path), "not stopped for long enough")

	stop(s.Tuning.Patience.StandoffDelayMs)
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
	first.path.Behavior = BehaviorShove
	assert.False(t, s.yields(first.entity, first.path))
	assert.True(t, s.yields(second.entity, second.path))
	assert.False(t, s.canStepAside(first.entity, first.path))

	// A dead npc cannot step aside
	first.path.Behavior = BehaviorReroute
	health, ok := s.HealthComponentManager.GetComponent(first.entity)
	require.True(t, ok)
	health.Health = 0
	assert.False(t, s.canStepAside(first.entity, first.path))
}

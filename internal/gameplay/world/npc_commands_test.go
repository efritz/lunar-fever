package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendNpcsTo(t *testing.T) {
	sim, _ := testMovementSystem(t)
	first := sim.addNpc()
	second := sim.addNpc()

	target := maps.TileCenter(5, 5)
	SendNpcsTo(sim.ctx, target)

	require.NotNil(t, first.path.Target)
	require.NotNil(t, second.path.Target)
	assert.Equal(t, target, *first.path.Target)
	assert.Equal(t, target, *second.path.Target)
	assert.NotSame(t, first.path.Target, second.path.Target, "each npc owns its target")
}

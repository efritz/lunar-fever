package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSporeKeyLaunchesASporeFromTheInfectedPlayerOnce(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	s := NewSporeKeySystem(ctx)

	s.Process(8)
	assert.Empty(t, ctx.Motes.Spores(), "nothing without the key")

	clienttest.Press(ctx, sporeKey)
	s.Process(8)
	if !ctx.Infected(player) {
		require.Empty(t, ctx.Motes.Spores(), "a player who is not infected launches nothing")
		require.True(t, world.Infect(ctx.World, player))
		clienttest.Release(ctx, sporeKey)
		clienttest.Press(ctx, sporeKey)
		s.Process(8)
	}
	require.Len(t, ctx.Motes.Spores(), 1)

	ctx.Keyboard.Update()
	s.Process(8)
	assert.Len(t, ctx.Motes.Spores(), 1, "holding the key launches no more")

	clienttest.Release(ctx, sporeKey)
	clienttest.Press(ctx, sporeKey)
	s.Process(8)
	assert.Len(t, ctx.Motes.Spores(), 1, "and neither does a press in the cooldown")
}

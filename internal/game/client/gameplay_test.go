package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A game is built over a level without a window: nothing is drawn until it is initialized.
// Its updates then run every system of the world and of the game over what the level placed.
func TestNewGameplayPlaysItsLevel(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	level := level.Default()
	g := newGameplay(engineCtx, nil, level)

	require.Len(t, g.PlayerCollection.Entities(), 1)
	assert.Len(t, g.NpcCollection.Entities(), len(level.Npcs))
	assert.Len(t, g.RoverCollection.Entities(), 1)
	assert.Same(t, level.TileMap, g.TileMap)

	player, ok := g.PhysicsComponentManager.GetComponent(g.PlayerCollection.Entities()[0])
	require.True(t, ok)
	assert.Equal(t, level.Player, player.Body.Position)

	for range 10 {
		g.Update(8, true)
	}
	assert.InDelta(t, level.Player.X, player.Body.Position.X, 1, "nobody is at the keys, so the player stays put")
	assert.InDelta(t, level.Player.Y, player.Body.Position.Y, 1)
}

// A gameplay view with no context panics as soon as it reads a key or runs a system, so an
// update that returns normally did neither.
func TestGameplayUpdateWithoutFocusDoesNothing(t *testing.T) {
	g := &Gameplay{}
	assert.NotPanics(t, func() { g.Update(8, false) })
	assert.Panics(t, func() { g.Update(8, true) })
}

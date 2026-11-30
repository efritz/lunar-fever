package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDamageKeySystem(t *testing.T) {
	ctx, player := clienttest.GameContext(t)

	s := NewDamageKeySystem(ctx)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.Equal(t, float32(100), health.Health, "no damage without the key")

	clienttest.Press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(85), health.Health)

	ctx.Keyboard.Update()
	s.Process(16)
	assert.Equal(t, float32(85), health.Health, "holding the key does not repeat the damage")

	clienttest.Release(ctx, glfw.KeyB)
	clienttest.Press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(70), health.Health)
}

func TestInteractionSystem(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	s := NewInteractionSystem(ctx)

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.False(t, interaction.Interacting)

	clienttest.Press(ctx, glfw.KeyE)
	s.Process(16)
	assert.True(t, interaction.Interacting)
	assert.Equal(t, int64(interactionCooldown*1000), interaction.CooldownTimer)

	// The interaction lasts a single update
	s.Process(16)
	assert.False(t, interaction.Interacting)

	// Pressing again during the cooldown does nothing
	clienttest.Release(ctx, glfw.KeyE)
	clienttest.Press(ctx, glfw.KeyE)
	s.Process(16)
	assert.False(t, interaction.Interacting)

	// Once it runs out the player can interact again
	clienttest.Release(ctx, glfw.KeyE)
	s.Process(int64(interactionCooldown * 1000))
	clienttest.Press(ctx, glfw.KeyE)
	s.Process(16)
	assert.True(t, interaction.Interacting)
}

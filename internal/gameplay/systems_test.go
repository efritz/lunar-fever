package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/input"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/go-gl/glfw/v3.2/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testGameContext returns a game context over an empty map with a player in it. No window is
// opened: input is driven through the keyboard state directly.
func testGameContext(t *testing.T) (*GameContext, entity.Entity) {
	t.Helper()

	engineCtx := &engine.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
		Camera:       camera.NewCamera(),
	}
	tileMap := maps.NewTileMap(4, 4, 64)
	ctx := NewGameContext(engineCtx, tileMap, navmesh.Construct(tileMap))

	return ctx, world.CreatePlayer(ctx.World, math.Vector{X: 100, Y: 100})
}

// press makes a key newly down on the next update.
func press(ctx *GameContext, key glfw.Key) {
	ctx.Keyboard.OnKeyChange(key, glfw.Press)
	ctx.Keyboard.Update()
}

func release(ctx *GameContext, key glfw.Key) {
	ctx.Keyboard.OnKeyChange(key, glfw.Release)
	ctx.Keyboard.Update()
}

func TestDamageKeySystem(t *testing.T) {
	ctx, player := testGameContext(t)

	s := NewDamageKeySystem(ctx)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.Equal(t, float32(100), health.Health, "no damage without the key")

	press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(85), health.Health)

	ctx.Keyboard.Update()
	s.Process(16)
	assert.Equal(t, float32(85), health.Health, "holding the key does not repeat the damage")

	release(ctx, glfw.KeyB)
	press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(70), health.Health)
}

func TestCanInteract(t *testing.T) {
	for _, tc := range []struct {
		name     string
		health   float32
		speed    float32
		cooldown int64
		expected bool
	}{
		{"idle and healthy", 100, 0, 0, true},
		{"dead", 0, 0, 0, false},
		{"moving", 100, minStartAnimationSpeed, 0, false},
		{"barely moving", 100, minStartAnimationSpeed / 2, 0, true},
		{"cooling down", 100, 0, 1, false},
		{"cooled down", 100, 0, -5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := physics.NewBody("test", nil)
			body.LinearVelocity = math.Vector{X: tc.speed}

			assert.Equal(t, tc.expected, canInteract(
				&physics.PhysicsComponent{Body: body},
				&world.InteractionComponent{CooldownTimer: tc.cooldown},
				&world.HealthComponent{Health: tc.health},
			))
		})
	}
}

func TestInteractionSystem(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewInteractionSystem(ctx)

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.False(t, interaction.Interacting)

	press(ctx, glfw.KeyE)
	s.Process(16)
	assert.True(t, interaction.Interacting)
	assert.Equal(t, int64(interactionCooldown*1000), interaction.CooldownTimer)

	// The interaction lasts a single update
	s.Process(16)
	assert.False(t, interaction.Interacting)

	// Pressing again during the cooldown does nothing
	release(ctx, glfw.KeyE)
	press(ctx, glfw.KeyE)
	s.Process(16)
	assert.False(t, interaction.Interacting)

	// Once it runs out the player can interact again
	release(ctx, glfw.KeyE)
	s.Process(int64(interactionCooldown * 1000))
	press(ctx, glfw.KeyE)
	s.Process(16)
	assert.True(t, interaction.Interacting)
}

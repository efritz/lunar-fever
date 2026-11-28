package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/input"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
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
	ctx := NewGameContext(engineCtx, tileMap, maps.ConstructBase(tileMap))

	createPlayer(ctx)
	players := ctx.PlayerCollection.Entities()
	require.Len(t, players, 1)

	return ctx, players[0]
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

type deathRecorder struct{ deaths []entity.Entity }

func (r *deathRecorder) OnEntityDeath(e EntityDeathEvent) { r.deaths = append(r.deaths, e.Entity) }

type damageRecorder struct{ damaged []entity.Entity }

func (r *damageRecorder) OnEntityDamaged(e EntityDamagedEvent) {
	r.damaged = append(r.damaged, e.Entity)
}

func TestHealthSystemDamagesPlayerOnKey(t *testing.T) {
	ctx, player := testGameContext(t)

	s := NewHealthSystem(ctx)
	s.Init()

	damage := &damageRecorder{}
	NewEntityDamagedEventManager(ctx.EventManager).AddListener(damage)
	deaths := &deathRecorder{}
	NewEntityDeathEventManager(ctx.EventManager).AddListener(deaths)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.Equal(t, float32(100), health.Health, "no damage without the key")

	press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(85), health.Health)
	assert.Equal(t, []entity.Entity{player}, damage.damaged)

	ctx.Keyboard.Update()
	s.Process(16)
	assert.Equal(t, float32(85), health.Health, "holding the key does not repeat the damage")

	// Seven hits take the player from 100 to below zero, and only the last one kills
	for i := 0; i < 6; i++ {
		release(ctx, glfw.KeyB)
		press(ctx, glfw.KeyB)
		s.Process(16)
	}
	assert.Equal(t, float32(100-7*15), health.Health)
	assert.Len(t, damage.damaged, 7)
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)

	// Hitting a dead player does not kill it again
	release(ctx, glfw.KeyB)
	press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Len(t, damage.damaged, 8)
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)
}

func TestHealthSystemOnEntityDamaged(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewHealthSystem(ctx)

	deaths := &deathRecorder{}
	NewEntityDeathEventManager(ctx.EventManager).AddListener(deaths)

	s.OnEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Empty(t, deaths.deaths, "still healthy")

	health, _ := ctx.HealthComponentManager.GetComponent(player)
	health.Health = 0
	s.OnEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)

	s.OnEntityDamaged(EntityDamagedEvent{Entity: entity.Entity{ID: 99999}})
	assert.Len(t, deaths.deaths, 1, "an entity without health does not die")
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
			body.LinearVelocity = v(tc.speed, 0)

			assert.Equal(t, tc.expected, canInteract(
				&physics.PhysicsComponent{Body: body},
				&InteractionComponent{CooldownTimer: tc.cooldown},
				&HealthComponent{Health: tc.health},
			))
		})
	}
}

func TestInteractionSystem(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewInteractionSystem(ctx)
	s.Init()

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
